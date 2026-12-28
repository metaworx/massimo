- A command line with extra arguments, such as `massimo install remove`
  or `massimo backup <file>`, now fails with exit 1; before, it ran and
  left the arguments and every flag after them unread.
