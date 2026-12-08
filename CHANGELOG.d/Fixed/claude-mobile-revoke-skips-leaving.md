- The Android app no longer revokes a session while its logout is on
  its way, so the server no longer refuses that logout; one whose
  logout failed is revoked at the next check.
