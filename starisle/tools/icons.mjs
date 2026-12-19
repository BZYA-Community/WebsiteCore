import { readFileSync, writeFileSync } from 'node:fs';

// Only ship the named Phosphor paths. User content never supplies SVG markup.
const names = readFileSync(new URL('./icons.txt', import.meta.url), 'utf8');
const { icons } = JSON.parse(
  readFileSync(
    new URL(import.meta.resolve('@iconify-json/ph/icons.json')),
    'utf8',
  ),
);
const paths = {};
for (const name of names.trim().split(/\s+/)) {
  if (!Object.hasOwn(icons, name)) throw Error('Unknown Phosphor icon ' + name);
  paths[name] = icons[name].body;
}
writeFileSync(
  new URL('../src/icons.json', import.meta.url),
  JSON.stringify(paths, null, 2),
);
