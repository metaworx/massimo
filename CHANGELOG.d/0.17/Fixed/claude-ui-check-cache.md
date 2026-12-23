- `make ui-check` keeps TypeScript and Biome in the checkout it runs in,
  a worktree's own, not in the main checkout's `GUIDELINES/temp/`;
  `make distclean` removes them (`tools/ui-check/README.md`).
