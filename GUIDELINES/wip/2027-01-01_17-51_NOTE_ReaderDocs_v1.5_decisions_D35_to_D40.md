# NOTE ReaderDocs v1.5: decisions D35 to D40

## Decisions

The owner's, 2027-01-01.

- **D35-A:** the start page's "Hosts" names the server add-on
  on an Android phone as a host.
  Not taken: B, the install overview alone names it;
  C, it is taken out of the overview.
- **D36-A:** the sidebar stays hidden on the home page below 60rem.
  Not taken: B, it is shown as on other pages.
- **D37-A:** the document lists show titles only.
  Not taken: B, a one-line description per document.
- **D38-A:** the two old-address stubs `docs/ui.md` and `docs/user-manual.md`
  stay built and not listed.
  Not taken: B, they are listed;
  C, they are removed in a later release.
- **D39-B:** the two "(since 0.21)" marks are removed now.
  Not taken: A, they stay.
- **D40-A:** the link check stops counting a raw `<a id="…">` in a document
  as a link target, so that it agrees with the site,
  which shows raw HTML as text.
  Not taken: B, the converter keeps raw anchors;
  C, it is left as it is.

D33-A and D34-A are recorded in v1.6 of the plan, on `feat/apartments`.

## Deviations

- **D40-A covers more than `<a id="…">`:**
  the link check takes a document's anchors from the site's own converter,
  after the site's removal of comments,
  so that no id in any tag
  and no heading that the site does not show is a target.

## Findings left open

- **`site.py check` passes where its `--out` directory does not exist:**
  it reads no page and says that every link resolves.
