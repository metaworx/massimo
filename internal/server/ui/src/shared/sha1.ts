// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/shared/sha1.ts
 *
 * SHA-1 (FIPS 180-4) of a text's UTF-8 bytes, synchronous, for the list
 * of common passwords alone, whose entries are the form Pwned Passwords
 * gives (shared/password.tsx; AP CommonPasswords, D6-A). It protects
 * nothing and is no choice for anything that has to. The page has its
 * own because crypto.subtle is a secure context's alone, undefined over
 * plain HTTP on a LAN address, and answers later, where the password's
 * rule answers at each key. A lone surrogate is encoded as U+FFFD
 * (TextEncoder), as the server's JSON decoder makes it, so that both
 * hash the same bytes. internal/password's testdata/cases.json holds the
 * texts both are tested with.
 */

/** rotl is the 32-bit word x rotated left by n bits. */
function rotl(x: number, n: number): number {
  return (x << n) | (x >>> (32 - n));
}

/** sha1 is the SHA-1 of text's UTF-8 bytes, its 20 bytes. */
export function sha1(text: string): Uint8Array {
  const data = new TextEncoder().encode(text);
  // the message, a 1 bit, zeros, and its length in bits in the last 8 bytes of a block of 64
  const padded = new Uint8Array((((data.length + 8) >> 6) + 1) << 6);
  padded.set(data);
  padded[data.length] = 0x80;
  const view = new DataView(padded.buffer);
  view.setUint32(padded.length - 8, Math.floor(data.length / 0x20000000));
  view.setUint32(padded.length - 4, (data.length << 3) >>> 0);
  const h = [0x67452301, 0xefcdab89, 0x98badcfe, 0x10325476, 0xc3d2e1f0];
  const w = new Int32Array(80);
  for (let block = 0; block < padded.length; block += 64) {
    for (let i = 0; i < 16; i++) w[i] = view.getInt32(block + 4 * i);
    for (let i = 16; i < 80; i++) w[i] = rotl(w[i - 3] ^ w[i - 8] ^ w[i - 14] ^ w[i - 16], 1);
    let [a, b, c, d, e] = h;
    for (let i = 0; i < 80; i++) {
      const [f, k] = i < 20 ? [(b & c) | (~b & d), 0x5a827999]
        : i < 40 ? [b ^ c ^ d, 0x6ed9eba1]
        : i < 60 ? [(b & c) | (b & d) | (c & d), 0x8f1bbcdc]
        : [b ^ c ^ d, 0xca62c1d6];
      const next = (rotl(a, 5) + f + e + k + w[i]) | 0;
      e = d;
      d = c;
      c = rotl(b, 30);
      b = a;
      a = next;
    }
    [a, b, c, d, e].forEach((v, i) => {
      h[i] = (h[i] + v) | 0;
    });
  }
  const out = new Uint8Array(20);
  const sum = new DataView(out.buffer);
  h.forEach((v, i) => {
    sum.setInt32(4 * i, v | 0);
  });
  return out;
}

/** sha1Hex is sha1 in hex, lower case. MassimoParts.sha1Hex, so that the UI test gives it every text Go's SHA-1 is tested with. */
export function sha1Hex(text: string): string {
  return Array.from(sha1(text), (b) => b.toString(16).padStart(2, "0")).join("");
}
