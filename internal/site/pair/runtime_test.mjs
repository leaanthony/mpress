// Exercise the shipped module without a browser or additional npm packages.
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { pathToFileURL } from 'node:url';

const bytes = readFileSync('../../static/images/dialogs.pair');
const root = new Map([['data-theme', 'dark']]);
const image = new Map(), pinned = new Map([['mode', 'light']]);
const images = [image, pinned];
for (const node of [root, ...images]) {
  node.getAttribute = node.get;
  node.setAttribute = node.set;
  node.removeAttribute = node.delete;
}
let failed;
globalThis.document = {
  documentElement: root,
  addEventListener(type, listener, capture) {
    assert.deepEqual([type, capture], ['error', true]); // the event doesn't bubble
    failed = listener;
  },
  querySelectorAll(selector) {
    if (selector === 'pair-image:not([mode])') return images.filter(i => !i.has('mode'));
    assert.equal(selector, 'pair-image[data-mpress-theme]');
    return images.filter(i => i.has('data-mpress-theme'));
  }
};
let update;
globalThis.MutationObserver = class {
  constructor(fn) { update = fn; }
  observe(node, options) {
    assert.equal(node, root);
    assert.deepEqual(options.attributeFilter, ['data-theme']);
  }
};
const {decodePair, openPair} = await import(pathToFileURL(process.argv[2]));
assert.equal(image.get('mode'), 'dark');
assert.equal(pinned.get('mode'), 'light');
root.set('data-theme', 'light');
update();
assert.equal(image.get('mode'), 'light');
root.set('data-theme', 'system');
update();
assert(!image.has('mode'));
assert.equal(pinned.get('mode'), 'light');

// A picture that can't be shown gives its space to the description. One that was
// drawn before stays.
const space = { childNodes: ['Settings'], replaceWith(...nodes) { this.shown = nodes; } };
const picture = { localName: 'pair-image', querySelector: () => space };
failed({ target: { localName: 'img' } });
failed({ target: { ...picture, canvas: space } });
assert(!space.shown);
failed({ target: picture });
assert.deepEqual(space.shown, ['Settings']);

const original = decodePair(bytes);
assert.deepEqual(original.size('1'), [1200, 800]);
assert.notDeepEqual(original.rgba('1', 'dark'), original.rgba('1', 'light'));
for (const ranged of [true, false]) {
  let requests = 0;
  globalThis.fetch = async (url, {headers}) => {
    requests++;
    const [, from, to] = /^bytes=(\d+)-(\d+)$/.exec(headers.Range);
    const part = ranged ? bytes.subarray(+from, +to + 1) : bytes;
    return {ok: true, status: ranged ? 206 : 200, arrayBuffer: () => part};
  };
  const file = await openPair('/images/dialogs.pair');
  for (const mode of ['light', 'dark']) {
    await file.load('1', mode);
    assert.deepEqual(file.rgba('1', mode), original.rgba('1', mode));
  }
  assert(ranged ? requests > 1 : requests === 1);
}
