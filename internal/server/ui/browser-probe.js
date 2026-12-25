// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

// The Massimo web UI, the syntax probe: one small use of each syntax the
// parts' bundles hold, which tools/uibundle/main.go makes for ES2022, and
// at the end a flag that browser-check.js, loaded after this file, reads. A
// browser that does not know one of them refuses the whole file when it
// parses it, and sets nothing. Keep this file at the syntax level the parts are
// bundled for: where the bundler's target rises, the new syntax the parts
// then use goes in here. It must grow as well when a part first uses a syntax
// the ES2022 target lets through that this file lacks, such as private #x
// members or static {} blocks. Loaded in <head> by both pages; it is a file of
// its own since the page's Content-Security-Policy refuses eval, the only
// other way to ask.
"use strict";

{
  const sample = { of: null };
  let filled = sample.of?.length ?? 1_000;
  filled ??= 0;
  class Sample {
    own = filled;
    static letter = /\p{L}/u;
  }
  try {
    Sample.letter.test(String(new Sample().own));
  } catch {
    // nothing here can fail where the file was parsed
  }
  window.massimoSyntax = true;
}
