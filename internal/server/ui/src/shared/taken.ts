// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

/**
 * @file internal/server/ui/src/shared/taken.ts
 *
 * The TOTP codes the server took from this device a moment ago, in the
 * page's memory (AP AppPages v1.4, Block 17, F6, D31-D): where the server
 * refuses a code on the record with 2fa_wrong, the form says that the code
 * was used, not that it was wrong. Only the six digits of a TOTP code are
 * recorded, never a recovery code; a code counts for 90 s after the
 * taking, when no step of the server's window of three matches it any
 * more, and at most 16 are kept. It is a variable of the page, never
 * localStorage or sessionStorage, and is lost at a reload.
 */

/** How long a code counts after the server took it, in ms. */
export const TAKEN_MS = 90000;

/** The most codes kept. */
export const TAKEN_MAX = 16;

/** totpDigits is code's six digits once its white space is left out, as the server leaves it out; null for any other text, which is no TOTP code. */
export function totpDigits(code: string): string | null {
  const digits = code.replace(/\s+/g, "");
  return /^[0-9]{6}$/.test(digits) ? digits : null;
}

/** The record of one page: took notes a code the server took, wasTaken says whether it did less than TAKEN_MS ago. */
export interface Taken {
  took(code: string): void;
  wasTaken(code: string): boolean;
}

/** takenCodes makes a record on the clock now, which the page's own is (a test's moved clock moves it). */
export function takenCodes(now: () => number = () => Date.now()): Taken {
  const taken = new Map<string, number>();
  const purge = () => {
    const t = now();
    for (const [code, at] of taken) if (t - at >= TAKEN_MS) taken.delete(code);
  };
  return {
    took(code) {
      const digits = totpDigits(code);
      if (!digits) return;
      purge();
      taken.delete(digits);
      taken.set(digits, now());
      while (taken.size > TAKEN_MAX) taken.delete(taken.keys().next().value as string);
    },
    wasTaken(code) {
      const digits = totpDigits(code);
      if (!digits) return false;
      purge();
      return taken.has(digits);
    },
  };
}
