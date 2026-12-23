// PAIR decoder for browsers and Node. See ../docs/specification.md for the format.
//
//   const file = await openPair('dialogs.pair');   // fetches only the index
//   await file.load('login', 'dark');              // fetches only what it needs
//   drawPair(file, canvas, 'login', 'dark');       // on the GPU when there is one
//   const rgba = file.rgba('login', 'dark');       // or as plain pixels
//
// decodePair(bytes) does the same for a file already in memory, without load().
//
// Or, in HTML, following the visitor's light/dark setting:
//   <pair-image src="dialogs.pair" name="login"></pair-image>

const LIMIT = 255, TABLE_BITS = 16, HASH_BITS = 18, HASH_SHIFT = 32 - HASH_BITS;
const RECIP = Float64Array.from({ length: LIMIT + 1 }, (_, i) => Math.floor(131072 / (2 * i + 3)));
const KNOTS = [1, 2, 3, 6, 10, 16, 27, 45, 73, 120, 194, 310, 488, 747, 1101, 1546, 2047, 2549, 2994, 3348, 3607, 3785, 3901, 3975, 4022, 4050, 4068, 4079, 4085, 4089, 4092, 4093, 4094];

function squash(d) {
  if (d > 2047) return 4095;
  if (d < -2047) return 1;
  const w = d & 127, i = (d >> 7) + 16;
  return (KNOTS[i] * (128 - w) + KNOTS[i + 1] * w + 64) >> 7;
}

const STRETCH = new Int32Array(4096).fill(2047);
for (let x = -2047, p = 0; x <= 2047; x++) for (const v = squash(x); p <= v; p++) STRETCH[p] = x;

// A set of adaptive probabilities: 22-bit chance of a 1, and a use count.
class Probs {
  constructor(n) {
    this.p = new Uint32Array(n).fill(1 << 21);
    this.n = new Uint8Array(n);
  }
  clone() {
    const c = Object.create(Probs.prototype);
    c.p = this.p.slice();
    c.n = this.n.slice();
    return c;
  }
  learn(i, b) {
    const p = this.p[i], n = this.n[i];
    // The product can pass 32 bits, so this is a floating-point divide.
    this.p[i] = b ? p + Math.floor((4194303 - p) * RECIP[n] / 65536) : p - Math.floor(p * RECIP[n] / 65536);
    if (n < LIMIT) this.n[i] = n + 1;
  }
}

const weights = (n) => new Int32Array(n * 3).fill(26000);
const clampW = (w) => (w > 262144 ? 262144 : w < -262144 ? -262144 : w);

function hash2(a, b) {
  const h = Math.imul(a, 0x9E3779B1) ^ Math.imul(b, 0x85EBCA77);
  return Math.imul(h ^ (h >>> 15), 0x2C1B3C6D) >>> HASH_SHIFT;
}

class Coder {
  constructor(bytes) {
    this.in = bytes;
    this.pos = 0;
    this.range = 0xffffffff;
    this.code = 0;
    for (let i = 0; i < 4; i++) this.code = ((this.code << 8) | this.next()) >>> 0;
  }
  next() { return this.pos < this.in.length ? this.in[this.pos++] : 0; }
  raw(q) {
    const bound = (this.range >>> 15) * q;
    let b = 0;
    if (this.code < bound) { this.range = bound; b = 1; } else { this.code -= bound; this.range -= bound; }
    while (this.range < 16777216) {
      this.range = (this.range << 8) >>> 0;
      this.code = ((this.code << 8) | this.next()) >>> 0;
    }
    return b;
  }
  bit(t, i) {
    const b = this.raw((t.p[i] >>> 7) || 1);
    t.learn(i, b);
    return b;
  }
  mix(w, k, t, i, h, j1, j2) {
    k *= 3;
    const s0 = STRETCH[t.p[i] >>> 10], s1 = STRETCH[h.p[j1] >>> 10], s2 = STRETCH[h.p[j2] >>> 10];
    const q = squash((s0 * w[k] + s1 * w[k + 1] + s2 * w[k + 2]) >> 16);
    const b = this.raw(q << 3);
    const e = ((b << 12) - q) * 10;
    w[k] = clampW(w[k] + ((s0 * e + 32768) >> 16));
    w[k + 1] = clampW(w[k + 1] + ((s1 * e + 32768) >> 16));
    w[k + 2] = clampW(w[k + 2] + ((s2 * e + 32768) >> 16));
    t.learn(i, b);
    h.learn(j1, b);
    h.learn(j2, b);
    return b;
  }
  tree(w, wo, t, to, h, n, c1, c2) {
    let m = 1;
    for (let i = 0; i < n; i++) m = (m << 1) | this.mix(w, wo + i, t, to + m, h, hash2(c1, m), hash2(c2, m));
    return m - (1 << n);
  }
}

// Order in which RGBA channels are coded: green, red, blue, alpha.
class ColourModel {
  constructor() { this.t = new Probs(4096); this.h = new Probs(1 << HASH_BITS); this.w = weights(32); }
  code(c, pred, ctx, c1, c2) {
    const res = (ch, a, b) => c.tree(this.w, ch * 8, this.t, (ch * 4 + ctx) * 256, this.h, 8, a ^ (ch << 28), b ^ (ch << 28) ^ (1 << 31));
    const dg = res(0, c1, c2);
    const dr = res(1, c1, dg) + dg;
    const db = res(2, dg, (dr - dg) & 255) + dg;
    const da = res(3, 0, 0);
    return ((((pred & 255) + dr) & 255) | ((((pred >>> 8) + dg) & 255) << 8) | ((((pred >>> 16) + db) & 255) << 16) | ((((pred >>> 24) + da) & 255) << 24)) >>> 0;
  }
}

class TableModel {
  constructor() { this.same = new Probs(64); this.t = new Probs(2048); this.h = new Probs(1 << HASH_BITS); this.w = weights(64); }
  code(c, prev, second, lead) {
    let out = 0, last = 0, before = 0, grey = 0;
    for (let ch = 0; ch < 4; ch++) {
      const s = ch * 8, pv = (prev >>> s) & 255, k = ch | (second << 2);
      if (ch === 1 || ch === 2) {
        const pg = pv === ((prev >>> (s - 8)) & 255) ? 1 : 0;
        if (c.bit(this.same, k | (grey << 3) | (pg << 4))) {
          const v = (out >>> (s - 8)) & 255;
          grey = 1;
          out |= v << s;
          before = last;
          last = (v - pv) & 255;
          continue;
        }
        grey = 0;
      }
      const d = c.tree(this.w, k * 8, this.t, k * 256, this.h, 8, (k << 28) | (last << 8) | 1, (k << 28) | (before << 16) | (lead << 8) | 2);
      out |= ((pv + d) & 255) << s;
      before = last;
      last = d;
    }
    return out >>> 0;
  }
}

function median(w, n, nw) {
  let out = 0;
  for (let s = 0; s < 32; s += 8) {
    const a = (w >>> s) & 255, b = (n >>> s) & 255, c = (nw >>> s) & 255;
    const lo = a < b ? a : b, hi = a < b ? b : a;
    out |= (c >= hi ? lo : c <= lo ? hi : a + b - c) << s;
  }
  return out >>> 0;
}

const green = (a, b) => ((a >>> 8) & 255) - ((b >>> 8) & 255);

function learn(v, conf, i, x) {
  if (v[i] === x) { if (conf[i] < 7) conf[i]++; } else if (conf[i] > 1) conf[i] >>= 1; else { v[i] = x; conf[i] = 0; }
}

// Copies a model, so that each branch of the tree learns separately.
function cloneModel(m) {
  const c = Object.create(Object.getPrototypeOf(m));
  for (const [k, v] of Object.entries(m)) {
    c[k] = v instanceof Probs ? v.clone() : ArrayBuffer.isView(v) ? v.slice() : v instanceof ColourModel ? cloneModel(v) : v;
  }
  return c;
}

class PixelModel {
  constructor(direct, colours) {
    this.direct = direct;
    this.bits = 0;
    if (!direct) while ((1 << this.bits) < colours) this.bits++;
    this.ref = new Probs(128);
    this.wide = new Probs(64);
    this.near = new Probs(64);
    this.left = new Probs(32);
    this.up = new Probs(32);
    this.hash = new Probs(1 << HASH_BITS);
    this.w = weights(88);
    this.lit = new Probs(1 << this.bits);
    this.colour = direct ? new ColourModel() : null;
    this.wv = new Uint32Array(1 << TABLE_BITS); this.wc = new Uint8Array(1 << TABLE_BITS);
    this.nv = new Uint32Array(1 << TABLE_BITS); this.nc = new Uint8Array(1 << TABLE_BITS);
  }

  patch(c, f, rx, ry, rw, rh, inter) {
    const stride = rw + 4, { w: fw, pix } = f, { hash, w: mw, wv, wc, nv, nc } = this;
    let n2 = new Uint32Array(stride), n1 = new Uint32Array(stride), cur = new Uint32Array(stride);
    let hn = new Uint8Array(stride), hc = new Uint8Array(stride);
    const load = (dst, y, from, to) => {
      for (let i = from; i < to; i++) {
        const x = rx - 2 + i;
        dst[i] = y >= 0 && x >= 0 && x < fw ? pix[y * fw + x] : 0;
      }
    };
    load(n2, ry - 2, 0, stride);
    load(n1, ry - 1, 0, stride);
    for (let y = 0; y < rh; y++) {
      load(cur, ry + y, 0, 2);
      load(cur, ry + y, 2 + rw, stride);
      let at = (ry + y) * fw + rx;
      for (let i = 2; i < rw + 2; i++, at++) {
        const W = cur[i - 1], WW = cur[i - 2], N = n1[i], NW = n1[i - 1], NE = n1[i + 1], NN = n2[i];
        const mix3 = Math.imul(W, 0x9E3779B1) ^ Math.imul(N, 0x85EBCA77) ^ Math.imul(NE, 0x27D4EB2F);
        let hw = mix3 ^ Math.imul(NW, 0xC2B2AE3D) ^ Math.imul(WW, 0x165667B1) ^ Math.imul(NN, 0xD3A2646D);
        hw = Math.imul(hw ^ (hw >>> 15), 0x2C1B3C6D) >>> (32 - TABLE_BITS);
        const hs = Math.imul(mix3 ^ (mix3 >>> 15), 0x2C1B3C6D) >>> (32 - TABLE_BITS);
        const shape = (W === N ? 1 : 0) | (N === NW ? 2 : 0) | (N === NE ? 4 : 0);
        const around = (hc[i - 1] >> 1) | ((hn[i] >> 1) << 3) | ((hn[i + 1] >> 1) << 6);
        const flag = (g, t, k, q) => c.mix(mw, g * 8 + shape, t, k, hash, hash2((g << 28) | around, shape), hash2((g << 28) | (1 << 27) | q, W));
        const a = wv[hw], b = nv[hs];
        let R = 0, v = 0, kind = 0, tried = false;
        if (inter) {
          R = pix[at];
          const k = (hc[i - 1] & 1) | ((hn[i] & 1) << 1) | ((hn[i + 1] & 1) << 2) | ((hn[i - 1] & 1) << 3) | (R === a ? 16 : 0) | (R === W ? 32 : 0) | (R === N ? 64 : 0);
          if (c.bit(this.ref, k)) { v = R; kind = 3; }
        }
        if (!kind) {
          if (!(inter && a === R)) {
            tried = true;
            const k = (wc[hw] << 3) | (a === W ? 2 : 0) | (a === N ? 4 : 0) | (inter ? 1 : 0);
            if (shape === 7 && a === W && wc[hw] === 7 ? c.bit(this.wide, k) : flag(1, this.wide, k, a)) { v = a; kind = 4; }
          }
          const skip = (q) => (inter && q === R) || (tried && q === a);
          if (!kind && !skip(b) && flag(2, this.near, (nc[hs] << 3) | (b === W ? 2 : 0) | (b === N ? 4 : 0) | (tried ? 1 : 0), b)) { v = b; kind = 6; }
          if (!kind && !skip(W) && W !== b && flag(3, this.left, shape | (W === WW ? 8 : 0), W)) { v = W; kind = 8; }
          if (!kind && !skip(N) && N !== b && N !== W && flag(4, this.up, shape | (N === NN ? 8 : 0), N)) { v = N; kind = 10; }
          if (!kind) {
            if (this.direct) {
              const g = Math.abs(green(W, NW)) + Math.abs(green(N, NW));
              v = this.colour.code(c, median(W, N, NW), g >= 40 ? 3 : g >= 12 ? 2 : g >= 3 ? 1 : 0,
                ((green(W, NW) & 255) << 8) | (green(N, NW) & 255), ((green(N, W) & 255) << 8) | (green(NE, N) & 255));
            } else {
              v = c.tree(mw, 64, this.lit, 0, hash, this.bits, W | (5 << 28), N | (6 << 28));
            }
          }
        }
        hc[i] = kind;
        learn(wv, wc, hw, v);
        learn(nv, nc, hs, v);
        pix[at] = v;
        cur[i] = v;
      }
      [n2, n1, cur] = [n1, cur, n2];
      [hn, hc] = [hc, hn];
    }
  }
}

const CRC = new Uint32Array(256).map((_, i) => {
  for (let k = 0; k < 8; k++) i = i & 1 ? 0xEDB88320 ^ (i >>> 1) : i >>> 1;
  return i;
});

const fail = (why) => { throw new Error('PAIR: ' + why); };

function checksum(bytes) {
  let crc = 0xffffffff;
  for (let i = 0; i < bytes.length; i++) crc = CRC[(crc ^ bytes[i]) & 255] ^ (crc >>> 8);
  return ~crc >>> 0;
}

const SIDE = 65536, MAX_HEADER = 2 ** 28, MAX_BLOCK = 2 ** 30;

class Reader {
  constructor(bytes, pos, end) { Object.assign(this, { bytes, pos, end }); }
  byte() { return this.pos < this.end ? this.bytes[this.pos++] : fail('header is cut short'); }
  num(limit) {
    let v = 0;
    for (let s = 1; s < 2 ** 35; s *= 128) {
      const b = this.byte();
      v += (b & 127) * s;
      if (b < 128) return v <= limit ? v : fail('number out of range');
    }
    return fail('number out of range');
  }
  signed(limit) { const v = this.num(2 * limit); return v % 2 ? -(v + 1) / 2 : v / 2; }
  sum() { return (this.byte() | (this.byte() << 8) | (this.byte() << 16) | (this.byte() << 24)) >>> 0; }
  strings(n) {
    const text = new TextDecoder();
    return Array.from({ length: n }, () => {
      const k = this.num(4096);
      if (k > this.end - this.pos) fail('header is cut short');
      return text.decode(this.bytes.subarray(this.pos, (this.pos += k)));
    });
  }
}

// Full header length, from at least the first 10 bytes of a file.
function headerSize(bytes) {
  if (bytes.length < 10 || String.fromCharCode(...bytes.subarray(0, 4)) !== 'PAIR') fail('not a PAIR file');
  if (bytes[4] !== 1) fail('unsupported version');
  const r = new Reader(bytes, 5, 10), n = r.num(MAX_HEADER);
  return n < 8 ? fail('header is cut short') : r.pos + n;
}

const inside = (x, y, w, h, W, H) => (x >= 0 && y >= 0 && w > 0 && h > 0 && x + w <= W && y + h <= H) || fail('rectangle out of range');

function parseHeader(bytes, maxPixels) {
  const size = headerSize(bytes), end = size - 4;
  if (bytes.length < size) fail('header is cut short');
  if (checksum(bytes.subarray(0, end)) !== new Reader(bytes, end, size).sum()) fail('checksum mismatch, the file is damaged');
  const r = new Reader(bytes, 5, end);
  r.num(MAX_HEADER);
  const flags = r.byte();
  if (flags & ~1) fail('unknown flags');
  const direct = flags === 1;
  const modeCount = r.num(16) || fail('no modes'), imageCount = r.num(16384) || fail('no images');
  const modes = r.strings(modeCount), images = r.strings(imageCount);
  const colours = direct ? 0 : r.num(65536) || fail('no colours');
  let at = size;
  const block = (always) => {
    const n = r.num(MAX_BLOCK), b = { from: at, to: at + n, crc: always || n ? r.sum() : 0, bytes: null };
    at += n;
    return b;
  };
  const table = direct ? null : block(true);
  const frames = [];
  let w = 0, h = 0;
  for (let i = 0; i < (direct ? imageCount * modeCount : imageCount); i++) {
    const back = r.num(i), parent = back ? i - back : -1, ops = [];
    // Work counts every pixel touched from the root to this frame.
    let work = back ? frames[parent].work : 0;
    for (let first = true; ; first = false) {
      const code = r.byte();
      if (code === 0) break;
      if ((code === 1 || code === 3) && !back) fail('operation needs a parent');
      if (code === 4) {
        if (!first) fail('misplaced size');
        w = r.num(SIDE); h = r.num(SIDE);
      } else if (code === 3) {
        if (ops.length) fail('misplaced base');
        ops.push({ code });
      } else if (code === 1) {
        const sx = r.num(SIDE), sy = r.num(SIDE);
        const x = sx + r.signed(SIDE), y = sy + r.signed(SIDE), cw = r.num(SIDE), ch = r.num(SIDE);
        inside(sx, sy, cw, ch, frames[parent].w, frames[parent].h);
        inside(x, y, cw, ch, w, h);
        ops.push({ code, sx, sy, x, y, w: cw, h: ch });
        work += cw * ch;
      } else if (code === 2) {
        const o = { code, x: r.num(SIDE), y: r.num(SIDE), w: r.num(SIDE), h: r.num(SIDE) };
        inside(o.x, o.y, o.w, o.h, w, h);
        ops.push(o);
        work += o.w * o.h;
      } else fail('unknown operation ' + code);
      if (work > 4 * maxPixels) fail('image exceeds the pixel limit');
    }
    if (!w || !h) fail('image has no size');
    work += w * h;
    if (w * h > maxPixels || work > 4 * maxPixels) fail('image exceeds the pixel limit');
    if (direct && i % modeCount && (w !== frames[i - 1].w || h !== frames[i - 1].h)) fail('modes differ in size');
    frames.push({ w, h, parent, ops, work, data: block(false), pix: null, model: null, shared: false });
    if (back) frames[parent].shared = true;
  }
  if (r.pos !== end) fail('header is too long');
  return { modes, images, colours, table, frames };
}

const MAX_PIXELS = 2 ** 28;

/** Opens a PAIR file held in a Uint8Array. Images are decoded when first used. */
export function decodePair(bytes, maxPixels = MAX_PIXELS) {
  const file = new PairFile(parseHeader(bytes, maxPixels));
  for (const b of file.blocks()) {
    if (b.to > bytes.length) fail('file is cut short');
    file.accept(b, bytes.subarray(b.from, b.to));
  }
  return file;
}

/**
 * Opens a PAIR file by URL, fetching just the index. Call load() before using an
 * image. If the server ignores range requests, the whole file is used instead.
 */
export async function openPair(url, { maxPixels = MAX_PIXELS, firstBytes = 4096 } = {}) {
  const get = async (from, to) => {
    const r = await fetch(url, { headers: { Range: `bytes=${from}-${to - 1}` } });
    if (!r.ok) fail(`could not load ${url} (${r.status})`);
    const bytes = new Uint8Array(await r.arrayBuffer());
    return { bytes, whole: r.status !== 206 };
  };
  let { bytes, whole } = await get(0, firstBytes);
  if (whole) return decodePair(bytes, maxPixels);
  const size = headerSize(bytes);
  if (bytes.length < size) {
    const more = await get(bytes.length, size);
    if (more.whole) return decodePair(more.bytes, maxPixels);
    const all = new Uint8Array(bytes.length + more.bytes.length);
    all.set(bytes);
    all.set(more.bytes, bytes.length);
    bytes = all;
  }
  const file = new PairFile(parseHeader(bytes, maxPixels), get);
  // Small files often arrive complete with the index.
  for (const b of file.blocks()) if (b.to <= bytes.length) file.accept(b, bytes.subarray(b.from, b.to));
  return file;
}

const pick = (list, key, what) => {
  const i = typeof key === 'number' ? key : list.indexOf(key);
  return i >= 0 && i < list.length ? i : fail(`no ${what} called ${key}`);
};

export class PairFile {
  constructor(header, get) {
    Object.assign(this, header, { get, tables: null });
  }
  blocks() { return [...(this.table ? [this.table] : []), ...this.frames.map((f) => f.data)]; }
  accept(b, bytes) {
    if (bytes.length !== b.to - b.from || (bytes.length && checksum(bytes) !== b.crc)) fail('checksum mismatch, the file is damaged');
    b.bytes = bytes;
  }
  index(image, mode) {
    const i = pick(this.images, image, 'image'), m = pick(this.modes, mode, 'mode');
    return this.table ? [i, m] : [i * this.modes.length + m, m];
  }
  /** Fetches whatever an image needs that is not here yet. */
  async load(image, mode = 0) {
    const need = this.table ? [this.table] : [];
    for (let j = this.index(image, mode)[0]; j >= 0; j = this.frames[j].parent) need.push(this.frames[j].data);
    // Neighbouring blocks share a request.
    const runs = [];
    for (const b of need.filter((b) => !b.bytes && !b.wait).sort((x, y) => x.from - y.from)) {
      if (b.from === b.to) { b.bytes = new Uint8Array(0); continue; }
      const last = runs[runs.length - 1];
      if (last && last.to === b.from) { last.to = b.to; last.blocks.push(b); } else runs.push({ from: b.from, to: b.to, blocks: [b] });
    }
    for (const run of runs) {
      const job = this.get(run.from, run.to).then(({ bytes, whole }) => {
        const base = whole ? 0 : run.from;
        for (const b of run.blocks) this.accept(b, bytes.subarray(b.from - base, b.to - base));
      }).finally(() => { for (const b of run.blocks) b.wait = null; });
      for (const b of run.blocks) b.wait = job;
    }
    await Promise.all(need.map((b) => b.wait));
    return this;
  }
  /** Decodes a frame and any ancestors not decoded yet. */
  frame(i) {
    const path = [];
    for (let j = i; j >= 0 && !this.frames[j].pix; j = this.frames[j].parent) path.push(j);
    for (const j of path.reverse()) {
      const f = this.frames[j], q = this.frames[f.parent];
      if (!f.data.bytes) fail('image is not loaded yet; call load() first');
      let model = q ? q.model : new PixelModel(!this.table, this.colours);
      // A patch changes the model even when its data is empty.
      if (q && f.ops.some((o) => o.code === 2)) model = cloneModel(model);
      const c = new Coder(f.data.bytes), out = { w: f.w, h: f.h, pix: new Uint32Array(f.w * f.h) };
      let inter = false;
      for (const o of f.ops) {
        if (o.code === 2) { model.patch(c, out, o.x, o.y, o.w, o.h, inter); continue; }
        const r = o.code === 1 ? o : { sx: 0, sy: 0, x: 0, y: 0, w: Math.min(f.w, q.w), h: Math.min(f.h, q.h) };
        for (let y = 0; y < r.h; y++) {
          const s = (r.sy + y) * q.w + r.sx;
          out.pix.set(q.pix.subarray(s, s + r.w), (r.y + y) * f.w + r.x);
        }
        inter = true;
      }
      f.pix = out.pix;
      if (f.shared) f.model = model;
    }
    return this.frames[i];
  }
  colourTable(mode) {
    if (!this.table) return null;
    if (!this.tables) {
      if (!this.table.bytes) fail('image is not loaded yet; call load() first');
      let size = 1;
      while (size < this.colours) size *= 2;
      const tables = this.modes.map(() => new Uint32Array(size));
      const c = new Coder(this.table.bytes), m = new TableModel(), prev = new Uint32Array(tables.length);
      for (let i = 0; i < this.colours; i++) {
        let lead = 0;
        for (let k = 0; k < tables.length; k++) {
          const v = m.code(c, prev[k], k ? 1 : 0, lead);
          if (!k) lead = (v - prev[0]) & 255;
          tables[k][i] = prev[k] = v;
        }
      }
      this.tables = tables;
    }
    return this.tables[mode];
  }
  /** Finds an image and mode, each given by name or number. */
  find(image, mode = 0) {
    const [i, m] = this.index(image, mode);
    return { frame: this.frame(i), table: this.colourTable(m) };
  }
  /** An image's size, known without loading it. */
  size(image) { const f = this.frames[this.index(image, 0)[0]]; return [f.w, f.h]; }
  /** Forgets decoded pixels, keeping the compressed data. */
  release() { for (const f of this.frames) f.pix = f.model = null; }
  /** One image as straight-alpha RGBA bytes, built on the CPU. */
  rgba(image, mode = 0) {
    const { frame, table } = this.find(image, mode);
    const out = new Uint8ClampedArray(frame.pix.length * 4), view = new DataView(out.buffer);
    for (let i = 0; i < frame.pix.length; i++) view.setUint32(i * 4, table ? table[frame.pix[i]] : frame.pix[i], true);
    return out;
  }
}

// ---------------------------------------------------------------- GPU drawing

const VERTEX = `#version 300 es
void main() { gl_Position = vec4(vec2(gl_VertexID & 1, gl_VertexID >> 1) * 4.0 - 1.0, 0, 1); }`;
// Colour numbers arrive as RGBA bytes; the table is 256 entries wide.
const FRAGMENT = `#version 300 es
precision highp float; precision highp int; precision highp usampler2D;
uniform usampler2D pixels, colours; uniform bool direct; uniform int height;
out vec4 colour;
void main() {
  uvec4 p = texelFetch(pixels, ivec2(gl_FragCoord.x, float(height) - gl_FragCoord.y), 0);
  if (!direct) p = texelFetch(colours, ivec2(p.r, p.g), 0);
  vec4 c = vec4(p) / 255.0;
  colour = vec4(c.rgb * c.a, c.a);
}`;

/** Draws decoded images with WebGL2. One renderer can serve many canvases. */
export class PairRenderer {
  constructor(canvas = new OffscreenCanvas(1, 1)) {
    this.canvas = canvas;
    const gl = this.gl = canvas.getContext('webgl2', { antialias: false, depth: false, preserveDrawingBuffer: true });
    if (!gl) fail('WebGL2 is not available');
    const program = gl.createProgram();
    for (const [type, code] of [[gl.VERTEX_SHADER, VERTEX], [gl.FRAGMENT_SHADER, FRAGMENT]]) {
      const s = gl.createShader(type);
      gl.shaderSource(s, code);
      gl.compileShader(s);
      gl.attachShader(program, s);
    }
    gl.linkProgram(program);
    if (!gl.getProgramParameter(program, gl.LINK_STATUS)) fail('shader failed: ' + gl.getProgramInfoLog(program));
    gl.useProgram(program);
    gl.bindVertexArray(gl.createVertexArray());
    this.at = (n) => gl.getUniformLocation(program, n);
    gl.uniform1i(this.at('pixels'), 0);
    gl.uniform1i(this.at('colours'), 1);
    this.textures = new WeakMap();
  }
  texture(unit, data, w, h) {
    const gl = this.gl;
    gl.activeTexture(gl.TEXTURE0 + unit);
    let t = this.textures.get(data);
    if (t) { gl.bindTexture(gl.TEXTURE_2D, t); return; }
    this.textures.set(data, (t = gl.createTexture()));
    gl.bindTexture(gl.TEXTURE_2D, t);
    gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_MIN_FILTER, gl.NEAREST);
    gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_MAG_FILTER, gl.NEAREST);
    let bytes = new Uint8Array(data.buffer, data.byteOffset, data.byteLength);
    if (bytes.length < w * h * 4) { const b = new Uint8Array(w * h * 4); b.set(bytes); bytes = b; }
    gl.texImage2D(gl.TEXTURE_2D, 0, gl.RGBA8UI, w, h, 0, gl.RGBA_INTEGER, gl.UNSIGNED_BYTE, bytes);
  }
  /** Frees the GPU copies of a file's images. Call before file.release(). */
  release(file) {
    for (const d of [...file.frames.map((f) => f.pix), ...(file.tables || [])].filter(Boolean)) {
      this.gl.deleteTexture(this.textures.get(d) || null);
      this.textures.delete(d);
    }
  }
  draw(file, image, mode = 0) {
    const gl = this.gl, { frame, table } = file.find(image, mode);
    if (Math.max(frame.w, frame.h) > gl.getParameter(gl.MAX_TEXTURE_SIZE)) fail('image is too large for the GPU');
    if (this.canvas.width !== frame.w) this.canvas.width = frame.w;
    if (this.canvas.height !== frame.h) this.canvas.height = frame.h;
    this.texture(0, frame.pix, frame.w, frame.h);
    if (table) this.texture(1, table, 256, Math.ceil(table.length / 256));
    gl.uniform1i(this.at('direct'), table ? 0 : 1);
    gl.uniform1i(this.at('height'), frame.h);
    gl.viewport(0, 0, frame.w, frame.h);
    gl.drawArrays(gl.TRIANGLES, 0, 3);
  }
}

let shared;

/** Draws an image into a canvas, on the GPU if possible. Returns which was used. */
export function drawPair(file, canvas, image, mode = 0) {
  const [w, h] = file.size(image);
  if (canvas.width !== w) canvas.width = w;
  if (canvas.height !== h) canvas.height = h;
  // Browsers allow few WebGL contexts, so all canvases share one.
  if (shared === undefined || (shared && shared.gl.isContextLost())) {
    try { shared = new PairRenderer(); } catch { shared = null; }
  }
  const ctx = canvas.getContext('2d');
  if (shared) {
    try {
      shared.draw(file, image, mode);
      ctx.clearRect(0, 0, w, h);
      ctx.drawImage(shared.canvas, 0, 0);
      return 'gpu';
    } catch { /* fall through to the CPU */ }
  }
  ctx.putImageData(new ImageData(file.rgba(image, mode), w, h), 0, 0);
  return 'cpu';
}

if (typeof customElements !== 'undefined' && !customElements.get('pair-image')) {
  const files = new Map();
  const fetchFile = (url) => {
    if (!files.has(url)) {
      files.set(url, openPair(url));
      files.get(url).catch(() => files.delete(url));
    }
    return files.get(url);
  };
  const dark = matchMedia('(prefers-color-scheme: dark)');
  customElements.define('pair-image', class extends HTMLElement {
    static observedAttributes = ['src', 'name', 'mode'];
    connectedCallback() {
      this.update = () => this.render();
      dark.addEventListener('change', this.update);
      this.render();
    }
    disconnectedCallback() { dark.removeEventListener('change', this.update); }
    attributeChangedCallback() { if (this.isConnected) this.render(); }
    async render() {
      const src = this.getAttribute('src');
      if (!src) return;
      const turn = (this.turn = (this.turn || 0) + 1);
      try {
        const file = await fetchFile(new URL(src, document.baseURI).href);
        const wanted = this.getAttribute('mode') || (dark.matches ? 'dark' : 'light');
        const mode = file.modes.includes(wanted) ? wanted : 0, name = this.getAttribute('name') ?? 0;
        await file.load(name, mode);
        if (turn !== this.turn) return;
        const canvas = this.canvas || document.createElement('canvas');
        canvas.style.maxWidth = '100%';
        canvas.setAttribute('role', 'img');
        canvas.setAttribute('aria-label', this.getAttribute('alt') || '');
        this.dataset.drawn = drawPair(file, canvas, name, mode);
        // Whatever was inside the element was the fallback.
        if (!this.canvas) this.replaceChildren((this.canvas = canvas));
        this.dispatchEvent(new Event('load'));
      } catch (e) {
        console.error(e);
        this.dispatchEvent(new Event('error'));
      }
    }
  });
}
