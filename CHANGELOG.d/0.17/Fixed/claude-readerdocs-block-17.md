- A command given an argument it does not take, as in `massimo install
  remove`, now fails with exit 1; before, it ran and left it and every
  flag after it unread. `help`, `store help`, `user help` still take one.
