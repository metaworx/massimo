- The Android app no longer revokes by a check a session whose logout,
  its own or that of a sign-in replacing it, is on its way, which the
  server then refused; one whose logout failed goes at the next check.
