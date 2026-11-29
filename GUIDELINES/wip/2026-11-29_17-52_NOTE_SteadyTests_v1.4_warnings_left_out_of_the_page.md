# NOTE SteadyTests v1.4: warnings left out of the page

Block 11 says `clear_preferences` marks every warning the server holds as seen,
so that an earlier test's leftover keeps ☰'s mark off the next page.
Since AP OpenAlerts (merged with #521 on 2026-11-29),
a seen alert stays open and keeps ☰'s count and mark until something settles it,
so the mark alone no longer keeps an earlier test's warning off the page.
The rule is now:

- `clear_preferences` still marks every warning seen (`log.seen`),
  and returns the newest alert's id the server held, 0 for none.
- The page fixture routes its page's reads of the alerts through
  `helpers.alerts_after(page, floor, server)`:
  the server's answer, the alerts up to that id left out,
  its level the worst of the rest.
  An alert newer than the page's start comes through as the server gives it;
  a settle, an answer other than 200 and another server's reads go on unchanged.
- A test's own route of the alerts (`AlertsStub`, a file's own route)
  comes later and answers first.
- `docs/ui-testing.md` section 1, "The warnings seen",
  `docs/testing.md` (the `clear_preferences` row)
  and `tools/ui-test/README.md` say so.

Without it, a header test failed by 4 px:
☰'s count of an earlier test's warning widened the header.
