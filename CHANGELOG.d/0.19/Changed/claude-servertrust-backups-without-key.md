- Upgrade: backups hold no key file without -key-in-backups, but for the
  one taken before a restore changes the key; a restore of users on
  another box then needs -identity-key.
