# Icons from Tab Stash

The web UI's sprite (`internal/server/ui/index.html`) and the connect
page's (`internal/server/ui/connect.html`) draw five of their icons from
the basket of Tab Stash (<https://github.com/josh-berry/tab-stash>, Mozilla
Public License 2.0, see `LICENSE`, byte for byte the file of the
repository's tag `v3.5.1`, SHA-256
`1f256ecad192880510e84ad60474eab7589218784b9a50bc7ceee34c2b91f1d5`),
copied as paths into symbols of the pages, for the bar under the front
message of the messages at the page's foot (AP UiCleanup, Block 10, and
Block 11 after it):

- `icon-basket-pile`: `icons/stash.svg` (SHA-256
  `b265aee22dfd7eab58e5dfee20799ba24b6ee785c7c0c391e8ba65efb483d1cd`),
  the basket with its three bars and the chevron over it, as the file
  draws it: the bar's button that closes the open pile;
- `icon-basket-open`: the same with the chevron's path turned over (a
  reflection about its middle, `transform="matrix(1 0 0 -1 0 42)"`): the
  bar's button that opens the closed pile;
- `icon-basket-one`: `icons/stash-one.svg` (SHA-256
  `8bb4b6223ed622b3367da2617d3035652d9e512ccbd6d665cef4c4e7a9c0350d`),
  the basket with its one bar, its chevron replaced by an arrow up and an
  arrow down, two strokes of Massimo's own: "send the front message to the
  back";
- `icon-basket-clear`: the basket's body of `icons/stash-one.svg` with a
  cross of Massimo's own over it, two strokes: "Clear all";
- `icon-previews-hide`: the chevron of `icons/stash.svg` twice, one under the
  other, without the basket: the button above the previews that puts them
  into the pile.

The paths are those of the files, unchanged; what Massimo adds is the two
arrows and the cross (strokes of 7 units in the file's 96-unit box), the
chevron's second copy and its turn (`icon-previews-hide`,
`icon-basket-open`), and the page's colour, `currentColor`,
in place of the files' gray.

The rest of the sprite is Massimo's own, or Tabler Icons' (`../tabler-icons/`).

System info's credits (`make credits`, `tools/credits/README.md`) take the
package and its version from this table:

| Directory | Package | Version | Licence |
|-----------|---------|---------|---------|
| `.` | `tab-stash-icons` | 3.5.1 | MPL-2.0, `LICENSE` |
