- A restore of users and sign-in from a backup without opaque.key is now
  refused before anything changes; it resealed every secret on the box
  with a key that was then lost.
