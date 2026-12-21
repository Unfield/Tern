// Writes src/runtime/builtin.ts, the browser's copy of Tern's English
// texts, from internal/i18n/builtin.json. Run it with
// `node scripts/builtin.mjs` in packages/tern after changing that file;
// TestBuiltinMatchesTypeScript in internal/i18n checks the two match.
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const here = path.dirname(fileURLToPath(import.meta.url));
const texts = JSON.parse(fs.readFileSync(path.join(here, '../../../internal/i18n/builtin.json'), 'utf8'));
const header = `// Tern's own texts, in English: Tern UI's and the validation messages.
// An app translates them in src/locales like its own messages. Generated
// from internal/i18n/builtin.json; a Go test keeps the two the same.
`;
fs.writeFileSync(path.join(here, '../src/runtime/builtin.ts'), `${header}export const builtin: Record<string, string> = ${JSON.stringify(texts, null, '\t')};\n`);

// Tern Native's own texts (tern.native.*) in every language Tern ships,
// for the menus the host shows: an app without src/locales still gets
// them in the phone's language. TestNativeTextsMatchJSON checks them.
const dir = path.join(here, '../../../internal/i18n');
const native = {};
for (const f of fs.readdirSync(dir).sort()) {
	const m = /^builtin(?:\.(.+))?\.json$/.exec(f);
	if (!m) continue;
	const all = JSON.parse(fs.readFileSync(path.join(dir, f), 'utf8'));
	native[m[1] ?? 'en'] = Object.fromEntries(Object.entries(all).filter(([k]) => k.startsWith('tern.native.')));
}
fs.writeFileSync(
	path.join(here, '../src/native/texts.ts'),
	`// Tern Native's own texts in every language Tern ships, by language.\n// Generated from internal/i18n/builtin*.json by scripts/builtin.mjs.\nexport const nativeTexts: Record<string, Record<string, string>> = ${JSON.stringify(native, null, '\t')};\n`,
);
