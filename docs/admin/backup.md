# Backups, the key file and a new box

What a server backup needs to be restored,
and what to do when a box is replaced or its key is in other hands.

## The key file

The key file, `identity.key` in the data directory, is the one file that opens
the users' passwords and the sealed secrets of the store,
and the box's CA key derives from it.
The server's backups hold it only with `-key-in-backups` (or
`MASSIMO_KEY_IN_BACKUPS=on` in the settings file;
`massimo service install -key-in-backups` sets it),
a switch that takes the same values as `MASSIMO_REBOOT` does.
[Restart, reboot and reload](server.md#restart-reboot-and-reload) lists them.
With it they hold the key of the server's own certificate too
(`-tls self-signed`);
without it a restore issues a new certificate.
One backup holds it without the switch: the one taken before a restore that
changes the key, which stays on the box.
Without the switch a backup restores users and sign-in only where the key file is named
again (`massimo server restore -identity-key <file>`), and the server warns,
as a log line and an alert that a holder of `backup.server` settles,
until a copy is kept elsewhere or the option is on (`docs/store.md`,
"The key file").

## Moving to a new box

A new box takes over from an old one by a server backup of the old box
(`massimo server backup`, or Maintenance → Server backups) and its key.
Install Massimo on the new box and open its page before anyone is made there
and before a Cube is added:
the sign-in card that asks for the first owner offers **Start from a backup…**
while the new box holds no Cube, room or integration,
since it takes no backup of itself first.
Choose the backup's file, or the target that holds it (WebDAV,
Nextcloud, SMB, S3 or a directory of the new box;
for SFTP download the file first),
paste its key or read it from its file, and **Open with the key**:
the card says what the backup holds and what it replaces.
A backup without an enabled owner is refused.
**Start from this backup** takes every part of it, its users and sign-in,
settings and targets, integrations, Cubes and history,
then the server restarts and the old box's users sign in as before.
The key is used for that start alone and stored nowhere.
The old box's identity is taken only where ticked, best once the old box is off,
and its settings file and certificate files likewise where the new box may write them.
This is open only while the new box has no user,
to anyone on the local network who has the backup and its key,
as making the first owner is (docs/api-v1.md, "A new box from a backup").
On the box itself, `massimo server restore <file> -scope all -key key.txt` does the same,
through the running service, or on the store with the service stopped:
a new box, without a regular user or a key, takes no backup of itself first,
and the command says so.

## A stolen key

Where the key file, `identity.key`, or a copy of the box's data may be in other
hands, stop the service and give the box a new key:

    sudo systemctl stop massimo
    sudo -u _massimo massimo store new-key
    sudo systemctl start massimo

It seals the sealed secrets again, removes every password and ends every
sign-in, and makes a new CA certificate and push key; API keys stay.
Then set the owner's password
(`sudo -u _massimo massimo user passwd <name>`),
and in every browser that installed the old CA certificate remove it and
install the new one
(`sudo -u _massimo massimo tls ca > massimo-ca.crt`).
The app follows by itself on the LAN,
and a browser with notifications subscribes again when the page is next opened.
**A copy of the old key file still opens the secrets of every backup and copy
of the store made before:**
change those secrets where they are issued,
and where the copy came with a backup or the data directory,
reissue the public certificate and change the settings file's secrets too.
What else to do: [docs/server.md](../server.md), "A stolen key".

## See also

- [docs/store.md](../store.md#server-backups), "Server backups":
  what a backup holds and how it is made and restored.
- [The command line](cli.md#the-server-massimo-server):
  the `massimo server` commands.
