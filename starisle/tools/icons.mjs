import { readFileSync, writeFileSync } from 'node:fs';
import { NodeTypes, parse } from '@vue/compiler-dom';

// Only ship the named Phosphor paths. User content never supplies SVG markup.
const names = readFileSync(new URL('./icons.txt', import.meta.url), 'utf8');
const { icons } = JSON.parse(
  readFileSync(
    new URL(import.meta.resolve('@iconify-json/ph/icons.json')),
    'utf8',
  ),
);
// Store path data only. Fail the build if upstream adds shapes or styles
// that would change appearance when flattened into the shared SVG root.
function readPaths(nodes, name) {
  const unsupported = () => new Error('Unsupported icon shape in ' + name);
  return nodes.flatMap((node) => {
    if (node.type !== NodeTypes.ELEMENT || !['path', 'g'].includes(node.tag))
      throw unsupported();
    let d;
    for (const attr of node.props) {
      if (attr.type !== NodeTypes.ATTRIBUTE) throw unsupported();
      if (attr.name === 'fill' && attr.value?.content === 'currentColor')
        continue;
      if (attr.name !== 'd' || node.tag !== 'path') throw unsupported();
      d = attr.value?.content;
    }
    if (node.tag === 'g') return readPaths(node.children, name);
    if (!d || node.children.length) throw unsupported();
    return [d];
  });
}

const paths = {};
for (const name of names.trim().split(/\s+/)) {
  if (!Object.hasOwn(icons, name)) throw Error('Unknown Phosphor icon ' + name);
  paths[name] = readPaths(parse(icons[name].body).children, name);
  if (!paths[name].length) throw Error('Empty Phosphor icon ' + name);
}
writeFileSync(
  new URL('../src/icons.json', import.meta.url),
  JSON.stringify(paths, null, 2),
);
