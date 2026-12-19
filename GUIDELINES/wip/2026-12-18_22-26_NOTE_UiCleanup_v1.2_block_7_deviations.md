# NOTE UiCleanup v1.2: block 7 deviations

What Block 7 does that the plan does not say, or says otherwise,
what it found and leaves open,
what Block 5 did with two lines it left,
and what the merge of main, with Blocks 5 and 6, changed in it.

## Where the work went differently

- The plan says each hand-drawn state or hint becomes a `Result`.
  Some of them could not, as `Result` was,
  without a change in their look:
  - `Result` always puts `ok` or `bad` into its class,
    and a state or a hint is neither
    ("Restarting…", the pairing's countdown, a field's limit, the rule under a password):
    `.cubes-msg.ok` and `.pw-rule-line.ok` are rules of the style sheet,
    so such a line would turn green.
  - Some were a list's `<li>` (the keys and the identities that could not be read)
    or a `<span>` in a line of text or a row (a field's limit, a password's problem),
    which as a `<p>` change the list's structure, its margins and the row's flex.
- So `Result` takes two properties more, both optional,
  and its `cls` is optional too,
  so that a line that stood with no class attribute (the Software page's version line)
  has none:
  - `plain` leaves `ok` and `bad` out of the class;
  - `as` is the line's element, `p` (the default), `li` or `span`.
- `StateLine` in `badge.tsx` is the `Result` of a state:
  no × and no time, as the plan says,
  `ok` gives it green or red, left out it is `plain`.
  It stands beside `ResultLine`, which draws an outcome with its × and its time.
  Both are in `docs/ui.md`.
- `Result` draws its element with `h`, not JSX:
  the tag is one of three, and a ref to an `HTMLElement` fits none of the three tags' own types
  without a cast that says it is a paragraph.
- Every converted line says its `role` on its text, `.result-text`, as every result line does,
  not on the element that held it.
  A screen reader is told as before.
  The test helper that reads a password rule line (`_RULE_LINE`) reads it there,
  and `test_error_texts.py` counts the elements of a line's text in the text span,
  as `refused_line` does.
- The line under a password field holds its sign (an `Icon`) as a child after the text,
  and the effect that keeps the text node finds it through `.pw-rule-line > .result-text`.
- A field's limit has no text in the page while the value is in its range,
  where the hidden span kept the last text.
  That is the way of every result line.
  The field's `aria-describedby` names the limit only while the value is over it,
  so nothing reads the empty line.
- One test is new, in `test_result_line.py`:
  a state is the shared line in its own element
  (a list's item with no ×, a paragraph with its button beside the text,
  a fact that is neither green nor red, a line that had no class and has none,
  a span in a field's row).
  Three mutations each fail it: ignoring `plain`, ignoring `as`,
  and writing an empty class attribute where there is no class.

## Block 5 took the app's two lines

The app's own `#found-state` and `#core-status`
(`connect.html`, written by `connect.js` through `textContent`)
are in the plan's table as Block 7's,
but a plain script can draw a `Result` only through `MassimoParts.result`,
which Block 5 hands over.
This branch left them as they were,
and Block 5 converted them,
with a neutral `plain` mode on `resultIn`, named as `Result`'s own:
the branch has them from the merge of main.
The two meet only in the name:
`Result`'s `plain` is a property of the part,
`resultIn`'s a parameter of the plain script's call.

## Found and left open

`#update-backup` (`Software.tsx`) is a hand-drawn paragraph
that the plan's table does not name,
and stays as it is:
`test_error_texts.py` reads it as a plain paragraph, the other two Software lines as result lines.

## What was compared, and what was not

- The screenshots of `make ui-screenshots` are the same, byte for byte, 59 of 59,
  and so are nine failed-load scenes in the four cases, light and dark.
- A recorder in the browser took the computed style, the box and the markup
  of each converted line as the tests reached them,
  on `main` and on this branch:
  no difference in the style or the box of any.
- The related test files pass in the four cases (390 and 1100 pixels, English and German).
- Not tried, as no phone or other browser was at hand:
  a real phone, a WebView, Firefox and Safari.
- Not tried with a real screen reader:
  the role is now on the inner span of each line,
  and a limit that is not in the page while it is in its range
  changes how a live region is told of its next text.
  The tests read the attributes, not an announcement.
- The instrumented Android tests are compiled, not run.
  They read none of the converted lines.

## The merge of main

Blocks 5 and 6 are on main, and main is merged into this branch.
`Result` there is built on Block 5's `useLife` and `useTime`
(and `Said` and `Cross`, with the line closing as `</p>`),
and Block 6's `from` of an outcome may be a function that finds the control.
The merge re-applies `as`, `plain`, the optional `cls`
and the drawing with `h` on that structure,
so that a line of Block 7 closes, takes its time and gives the focus back
as every result line does.
Its conflicts were five:
two hunks of `result.tsx`,
`badge.tsx`, where `StateLine` and Block 6's `useError` both follow `ResultLine`,
the import line of `Restore.tsx`,
the `Result` row of `docs/ui.md`,
and `test_result_line.py`, where each adds its tests at the same place
(all stay, and the import of the kit is the union of the names they use).
