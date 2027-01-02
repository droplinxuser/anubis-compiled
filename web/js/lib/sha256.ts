// Self-contained SHA-256 (FIPS 180-4) for the proof-of-work worker.  It
// replaces the @aws-crypto/sha256-js dependency, so this fork builds without
// npm, and WebCrypto: one awaited digest call per try costs more than the hash.
const K = new Int32Array([
  0x428a2f98, 0x71374491, 0xb5c0fbcf, 0xe9b5dba5, 0x3956c25b, 0x59f111f1, 0x923f82a4, 0xab1c5ed5,
  0xd807aa98, 0x12835b01, 0x243185be, 0x550c7dc3, 0x72be5d74, 0x80deb1fe, 0x9bdc06a7, 0xc19bf174,
  0xe49b69c1, 0xefbe4786, 0x0fc19dc6, 0x240ca1cc, 0x2de92c6f, 0x4a7484aa, 0x5cb0a9dc, 0x76f988da,
  0x983e5152, 0xa831c66d, 0xb00327c8, 0xbf597fc7, 0xc6e00bf3, 0xd5a79147, 0x06ca6351, 0x14292967,
  0x27b70a85, 0x2e1b2138, 0x4d2c6dfc, 0x53380d13, 0x650a7354, 0x766a0abb, 0x81c2c92e, 0x92722c85,
  0xa2bfe8a1, 0xa81a664b, 0xc24b8b70, 0xc76c51a3, 0xd192e819, 0xd6990624, 0xf40e3585, 0x106aa070,
  0x19a4c116, 0x1e376c08, 0x2748774c, 0x34b0bcb5, 0x391c0cb3, 0x4ed8aa4a, 0x5b9cca4f, 0x682e6ff3,
  0x748f82ee, 0x78a5636f, 0x84c87814, 0x8cc70208, 0x90befffa, 0xa4506ceb, 0xbef9a3f7, 0xc67178f2,
]);
const INIT = [
  0x6a09e667, 0xbb67ae85, 0x3c6ef372, 0xa54ff53a, 0x510e527f, 0x9b05688c, 0x1f83d9ab, 0x5be0cd19,
];
const W = new Int32Array(64);

// One 64-byte block: the 16 words of m from offset at, on top of state.
function compress(state: Int32Array, m: Int32Array, at: number, out: Int32Array) {
  for (let i = 0; i < 16; i++) W[i] = m[at + i];
  for (let i = 16; i < 64; i++) {
    const a = W[i - 15], b = W[i - 2];
    const s0 = ((a >>> 7) | (a << 25)) ^ ((a >>> 18) | (a << 14)) ^ (a >>> 3);
    const s1 = ((b >>> 17) | (b << 15)) ^ ((b >>> 19) | (b << 13)) ^ (b >>> 10);
    W[i] = (W[i - 16] + s0 + W[i - 7] + s1) | 0;
  }
  let a = state[0], b = state[1], c = state[2], d = state[3];
  let e = state[4], f = state[5], g = state[6], h = state[7];
  for (let i = 0; i < 64; i++) {
    const S1 = ((e >>> 6) | (e << 26)) ^ ((e >>> 11) | (e << 21)) ^ ((e >>> 25) | (e << 7));
    const t1 = (h + S1 + ((e & f) ^ (~e & g)) + K[i] + W[i]) | 0;
    const S0 = ((a >>> 2) | (a << 30)) ^ ((a >>> 13) | (a << 19)) ^ ((a >>> 22) | (a << 10));
    const t2 = (S0 + ((a & b) ^ (a & c) ^ (b & c))) | 0;
    h = g; g = f; f = e; e = (d + t1) | 0; d = c; c = b; b = a; a = (t1 + t2) | 0;
  }
  out[0] = state[0] + a; out[1] = state[1] + b; out[2] = state[2] + c; out[3] = state[3] + d;
  out[4] = state[4] + e; out[5] = state[5] + f; out[6] = state[6] + g; out[7] = state[7] + h;
}

const putByte = (words: Int32Array, at: number, value: number) => {
  words[at >> 2] |= value << (24 - 8 * (at & 3));
};

// nonceHasher hashes prefix + the decimal digits of a nonce.  The blocks the
// prefix fills are hashed once; a try then costs the last block alone (the
// challenge is 128 characters: one block instead of three).  The result is
// the eight words of the digest, overwritten by the next call.
export function nonceHasher(prefix: Uint8Array): (nonce: number) => Int32Array {
  const state = new Int32Array(INIT);
  const whole = prefix.length >> 6;
  const block = new Int32Array(16);
  for (let n = 0; n < whole; n++) {
    block.fill(0);
    for (let i = 0; i < 64; i++) putByte(block, i, prefix[n * 64 + i]);
    compress(state, block, 0, state);
  }
  const rest = prefix.length - whole * 64;
  const start = new Int32Array(32);
  for (let i = 0; i < rest; i++) putByte(start, i, prefix[whole * 64 + i]);

  const tail = new Int32Array(32);
  const out = new Int32Array(8);
  return (nonce: number) => {
    const digits = String(nonce);
    tail.set(start);
    let at = rest;
    for (let i = 0; i < digits.length; i++) putByte(tail, at++, digits.charCodeAt(i));
    putByte(tail, at, 0x80);
    const bits = (prefix.length + digits.length) * 8;
    if (at < 56) {
      tail[15] = bits;
      compress(state, tail, 0, out);
    } else {
      tail[31] = bits;
      compress(state, tail, 0, out);
      compress(out, tail, 16, out);
    }
    return out;
  };
}

// The digest starts with this many zero hex digits.
export function hasLeadingZeros(digest: Int32Array, digits: number): boolean {
  const words = digits >> 3;
  for (let i = 0; i < words; i++) if (digest[i] !== 0) return false;
  const left = digits & 7;
  return left === 0 || digest[words] >>> (32 - 4 * left) === 0;
}

export const toHex = (digest: Int32Array): string =>
  Array.from(digest, (word) => (word >>> 0).toString(16).padStart(8, "0")).join("");
