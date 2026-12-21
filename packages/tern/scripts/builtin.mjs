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
