// Package qrcheck holds the Go side of Tern UI's QR encoder check: its
// test writes packages/tern/src/ui/testdata/qr-fixtures.json, matrices
// that rsc.io/qr (the encoder of the accounts package's two-step codes)
// draws for a set of texts, levels and masks. packages/tern/src/ui's
// qr.test.ts encodes the same texts with the TypeScript encoder and
// compares them module by module. Run go test ./internal/qrcheck -update
// after changing the cases.
package qrcheck
