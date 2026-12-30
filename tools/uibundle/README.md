# uibundle

`make ui` bundles the web UI's parts, TypeScript and TSX,
into two classic scripts that the server embeds
(`docs/ui-internals.md`, "How the page is built"):

| Bundle, in `internal/server/ui/` | Entry point, in `src/` | Loaded by |
|---|---|---|
| `parts.js` | `index.ts` | the web page, after its plain scripts |
| `connect-parts.js` | `connect.tsx` | the apps' connect page, in the server and in the app (`docs/app.md`) |

git keeps neither;
every Makefile target that compiles Go makes them first,
and the app's Gradle build runs the bundler itself before it copies the second
(`app/README.md`), so that building the app needs Go too.

The program is a few lines over esbuild's Go API (`github.com/evanw/esbuild/pkg/api`),
pinned by this directory's `go.mod`, a module of its own,
so that esbuild stays out of massimo's `go.mod`.
The target runs it from the repository root,
the same on Linux, macOS and Windows:

```sh
go -C tools/uibundle run .
```

It finds the repository's top as the nearest directory above it
that holds the web page's entry point.
What it makes:

- an IIFE, minified, for ES2022, as a classic script;
- TSX with the automatic runtime of `preact/jsx-runtime`;
- `preact`, `preact/hooks`, `preact/jsx-runtime`, `@preact/signals` and
  `@preact/signals-core` from `third_party/preact/` (its `README.md`),
  each with a licence comment naming its package's `LICENSE`,
  which esbuild keeps at the bundle's end;
  any other package is an error, and nothing comes from a `node_modules`;
- Massimo's licence line and where the file comes from, as its banner.

The same sources give the same bytes,
and a bundle that would not change is left as it is.
An error or a warning of esbuild's is printed with its file and line,
both bundles left as they were, and the exit status is 1.

## The guard

The apps' connect page is not the web page: it loads `i18n.js` and
`components.js` of the web page's scripts and no other.
A shared part that reads a global of another script
(`state`, `api`, `helpOpen`, ...) breaks there,
at load where it writes one, else when it is drawn or called.
So that none gets into `connect-parts.js`, its build is guarded
(`guard.go`, AP AppPages D16-A):

1. it reads the `<script src>` list of `internal/server/ui/connect.html`;
2. it collects the names that `internal/server/ui/src/plain/*.d.ts` declare
   (`const`, `let`, `var`, `function` and `class`, not types),
   minus those of the `.d.ts` of the scripts the page loads;
3. it passes each to esbuild's `Define` as a marker, an identifier no source
   has, which replaces the free uses of the global only,
   not a local of that name;
4. a marker left in the output refuses the build: the exit status is 1,
   both bundles are left as they were, and the message names each global with
   the files of the build's metafile that mention it and have a part in the output.

Nobody keeps a list:
a script the page comes to load, or a new global declared in `plain/`,
changes it by itself.
Both `make ui` and the app's Gradle build (`MakeUi`) run it,
so no app goes out with a broken page.
The fix is in the shared part: move what it needs into shared TS
(`shared/clock.ts`, `fmtShortTime` of `shared/time.ts`), or take it through a
host the web page registers (`helpHost` of `shared/help.tsx`).
Only the connect target is guarded; `parts.js` has every global.
The guard's own test is `guard_test.go`.

Dependabot proposes a new release of esbuild (`.github/dependabot.yml`);
by hand, in this directory:

```sh
go get github.com/evanw/esbuild@vX.Y.Z
go mod tidy
```

then `make ui`, `make ui-check` and `make ui-test`.
