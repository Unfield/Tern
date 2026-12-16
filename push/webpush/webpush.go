// Package webpush encrypts and decrypts Web Push messages (RFC 8291,
// with the aes128gcm content coding of RFC 8188), the encryption every
// browser's push service and UnifiedPush expect:
//
//	priv, auth, err := webpush.GenerateKeys()          // the receiver's keys
//	body, err := webpush.Encrypt(p256dh, auth, msg, nil) // the sender
//	msg, err := webpush.Decrypt(priv, auth, body)       // the receiver
//
// Package push sends with it; Tern Native's Android host receives with it
// (package mobile). It uses only the standard library, so that it builds
// for phones.
package webpush

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/ecdh"
	"crypto/hkdf"
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
)

// RecordSize is the record size Encrypt writes: one record of up to
// 4096 bytes, as push services accept.
const RecordSize = 4096

// MaxPlaintext is the most Encrypt takes: what fits one 4096-byte record
// with the header's 86 bytes, the delimiter and the 16-byte tag (RFC 8291,
// section 4).
const MaxPlaintext = RecordSize - 86 - 16 - 1

const (
	saltLen   = 16
	authLen   = 16
	keyLen    = 65 // an uncompressed P-256 point
	headerLen = saltLen + 4 + 1 + keyLen
)

// ErrDecrypt is returned, wrapped, for a message that doesn't decrypt:
// wrong keys, or a corrupted or forged body.
var ErrDecrypt = errors.New("webpush: message doesn't decrypt")

// GenerateKeys returns a receiver's keys: a P-256 key pair, whose public
// key is a subscription's p256dh, and a 16-byte authentication secret,
// its auth.
func GenerateKeys() (*ecdh.PrivateKey, []byte, error) {
	priv, err := ecdh.P256().GenerateKey(rand.Reader)
	if err != nil {
		return nil, nil, err
	}
	auth := make([]byte, authLen)
	if _, err := rand.Read(auth); err != nil {
		return nil, nil, err
	}
	return priv, auth, nil
}

// Encrypt encrypts plaintext for the receiver whose public key is p256dh
// (65 bytes, uncompressed) and whose authentication secret is auth, and
// returns the body to post to its endpoint with Content-Encoding:
// aes128gcm. random supplies the salt and the sender's one-time key; nil
// is crypto/rand.
func Encrypt(p256dh, auth, plaintext []byte, random io.Reader) ([]byte, error) {
	if random == nil {
		random = rand.Reader
	}
	salt := make([]byte, saltLen)
	if _, err := io.ReadFull(random, salt); err != nil {
		return nil, err
	}
	sender, err := ecdh.P256().GenerateKey(random)
	if err != nil {
		return nil, err
	}
	return encrypt(p256dh, auth, plaintext, salt, sender)
}

// encrypt is Encrypt with a given salt and sender key, for the RFC's test
// vectors.
func encrypt(p256dh, auth, plaintext, salt []byte, sender *ecdh.PrivateKey) ([]byte, error) {
	if len(plaintext) > MaxPlaintext {
		return nil, fmt.Errorf("webpush: a message is at most %d bytes, this one is %d", MaxPlaintext, len(plaintext))
	}
	if len(auth) != authLen {
		return nil, fmt.Errorf("webpush: auth must be %d bytes, not %d", authLen, len(auth))
	}
	receiver, err := ecdh.P256().NewPublicKey(p256dh)
	if err != nil {
		return nil, fmt.Errorf("webpush: p256dh: %w", err)
	}
	gcm, nonce, err := keys(sender, receiver, receiver.Bytes(), sender.PublicKey().Bytes(), auth, salt)
	if err != nil {
		return nil, err
	}
	out := make([]byte, headerLen, headerLen+len(plaintext)+1+gcm.Overhead())
	copy(out, salt)
	binary.BigEndian.PutUint32(out[saltLen:], RecordSize)
	out[saltLen+4] = keyLen
	copy(out[saltLen+5:], sender.PublicKey().Bytes())
	record := append(append(make([]byte, 0, len(plaintext)+1), plaintext...), 2) // the last record's delimiter
	return gcm.Seal(out, nonce, record, nil), nil
}

// Decrypt decrypts a message's body (Content-Encoding: aes128gcm) with the
// receiver's private key and authentication secret.
func Decrypt(priv *ecdh.PrivateKey, auth, body []byte) ([]byte, error) {
	if priv == nil || len(auth) != authLen {
		return nil, fmt.Errorf("%w: need the private key and a %d-byte auth secret", ErrDecrypt, authLen)
	}
	if len(body) < headerLen {
		return nil, fmt.Errorf("%w: too short", ErrDecrypt)
	}
	salt := body[:saltLen]
	rs := binary.BigEndian.Uint32(body[saltLen:])
	if body[saltLen+4] != keyLen {
		return nil, fmt.Errorf("%w: the key id isn't a P-256 key", ErrDecrypt)
	}
	senderBytes := body[saltLen+5 : headerLen]
	sender, err := ecdh.P256().NewPublicKey(senderBytes)
	if err != nil {
		return nil, fmt.Errorf("%w: sender key: %w", ErrDecrypt, err)
	}
	gcm, nonce, err := keys(priv, sender, priv.PublicKey().Bytes(), senderBytes, auth, salt)
	if err != nil {
		return nil, err
	}
	if rs < 18 {
		return nil, fmt.Errorf("%w: record size %d", ErrDecrypt, rs)
	}
	data := body[headerLen:]
	var out []byte
	for seq := uint64(0); len(data) > 0; seq++ {
		n := min(int(rs), len(data))
		last := n == len(data)
		iv := make([]byte, len(nonce))
		copy(iv, nonce)
		for i := range 8 {
			iv[len(iv)-1-i] ^= byte(seq >> (8 * i))
		}
		plain, err := gcm.Open(nil, iv, data[:n], nil)
		if err != nil {
			return nil, fmt.Errorf("%w: %w", ErrDecrypt, err)
		}
		data = data[n:]
		// Strip the padding: zeros after a delimiter, 2 in the last
		// record and 1 in the others.
		i := len(plain) - 1
		for i >= 0 && plain[i] == 0 {
			i--
		}
		if i < 0 || (last && plain[i] != 2) || (!last && plain[i] != 1) {
			return nil, fmt.Errorf("%w: bad padding", ErrDecrypt)
		}
		out = append(out, plain[:i]...)
	}
	return out, nil
}

// keys derives the content encryption key and the nonce (RFC 8291,
// section 3.4, then RFC 8188, section 2.2).
func keys(priv *ecdh.PrivateKey, peer *ecdh.PublicKey, uaPublic, asPublic, auth, salt []byte) (cipher.AEAD, []byte, error) {
	secret, err := priv.ECDH(peer)
	if err != nil {
		return nil, nil, fmt.Errorf("webpush: %w", err)
	}
	info := append(append([]byte("WebPush: info\x00"), uaPublic...), asPublic...)
	ikm, err := hkdf.Key(sha256.New, secret, auth, string(info), 32)
	if err != nil {
		return nil, nil, err
	}
	prk, err := hkdf.Extract(sha256.New, ikm, salt)
	if err != nil {
		return nil, nil, err
	}
	cek, err := hkdf.Expand(sha256.New, prk, "Content-Encoding: aes128gcm\x00", 16)
	if err != nil {
		return nil, nil, err
	}
	nonce, err := hkdf.Expand(sha256.New, prk, "Content-Encoding: nonce\x00", 12)
	if err != nil {
		return nil, nil, err
	}
	block, err := aes.NewCipher(cek)
	if err != nil {
		return nil, nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, nil, err
	}
	return gcm, nonce, nil
}
