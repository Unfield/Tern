# Emoji data

`emoji-en.ts` and `emoji-de.ts` are generated from [emojibase-data](https://github.com/milesj/emojibase) **18.0.0** by `scripts/emoji-data.mjs`. Don't edit them.

- `emoji-en.ts`: every emoji but the components (skin tone and hair swatches), in Unicode order, with its group, Emoji version, English name, tags, shortcodes (emojibase and GitHub), the five skin tone variants and emoticons.
- `emoji-de.ts`: the German names and tags, in the same order.

emojibase-data is MIT licensed; its license is in `LICENSE` here. Tern doesn't depend on the package (52 MB, every locale and format). To regenerate, fetch exactly that version and run the script on it:

```sh
npm pack emojibase-data@18.0.0
mkdir pkg && tar -xzf emojibase-data-18.0.0.tgz -C pkg
node scripts/emoji-data.mjs pkg/package
```
