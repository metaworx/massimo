# NOTE ServerTrust v1.4: D52-A, the handover moves the session, and announced LAN addresses

The owner's answers of 2026-12-16 to v1.4, for the next revision to fold in.

## D52-A

Block 14 does not ship with the release by necessity.

## The session is moved, not copied (the owner's requirement)

"Session at home signs out the session in the public browser."

This changes Block 14 as v1.4 has it,
where the home session lives only while the original lives:

- The exchange ends the original session in the same transaction
  that makes the new one.
- The new session is an ordinary session of the same user,
  with the original's stored second-factor mark and no password or code mark.
  It needs no `handed_from` link,
  and its end is that of any session.
  Were a token relayed by another host, the user would be signed out
  on the public page and see it.
- It gets no handover token of its own.
- "End the others" and revocation treat it as any session.

The rest of Block 14 stands:
who may get a token, its four hours, the home address alone,
"Continue as <name>?", and the audit entry.

## Announced LAN addresses (the owner's suggestion)

A setting in the settings file, not in the store,
names the box's LAN address or addresses,
and the LAN address of the reverse proxy.
The box tells them to signed-in users
with what `GET /api/v1/app-link` lists,
for the app, the browser's link and Block 14's `Host` check.
It helps where the box sees the wrong address, as in a container,
and where it listens on loopback behind a proxy.
The settings file rather than the store,
so that no account can point a handover token at another host.
Today the list is the public URL, the public certificate's names,
the listen addresses and `massimo-<id>.local`.

## Open: D53

With the reverse proxy's LAN address known,
the app's proxy can dial it directly under the public name:
the certificate is the public one and the system checks it,
for a learned-key server as for any.
Block 13's relay on the box would then not be needed.
Asked of the owner; until answered the relay is not built
and the learned-key path waits.
