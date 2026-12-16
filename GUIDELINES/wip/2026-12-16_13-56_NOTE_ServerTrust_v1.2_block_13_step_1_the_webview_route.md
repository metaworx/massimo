# NOTE ServerTrust v1.2: block 13 step 1, the WebView's route

The result of Block 13's first step, tried on 2026-12-16 by a sub-agent on
emulators, and the decision it leaves (D42).

## What was tried

The box was stood in by a small relay on the ClientHello's server name,
the reverse proxy by a second host,
the publicly trusted certificate by a test CA in a throwaway app's network
security config, under the placeholder `box.example.invalid`.
Not Massimo's server or app.

The throwaway code and the logs are gone:
they were in the sub-agent's worktree, which was removed with them.
What follows is the sub-agent's report, not checked against its logs.

## Routes (android-34 image, WebView 113)

| Route | Result | What was seen |
|---|---|---|
| 1. `https://<LAN address>:<port>/` | fails | no SNI for an address; the certificate check fails |
| 2. `ProxyController` to a `CONNECT` proxy on the box | works | SNI, check, origin and `Host` are the public name's; needs plain `CONNECT` from the LAN, against D8-B |
| 2b. The same proxy inside the app, on 127.0.0.1 | works | as 2; the box gets only the TLS bytes |
| 3. Split-horizon DNS, no app change | works, with limits | needs the box on the URL's port (443); Private DNS set to a named provider bypasses it |
| 4. `shouldInterceptRequest` | fails | a POST arrives with no body; server-sent events stall |

The app's own requests work: a socket to the LAN address with the public name
as SNI and the default hostname check.

## Route 2b

- The URL keeps the public port; the in-app proxy dials the box's LAN port.
  The public name needs no DNS answer.
- The box needs the relay of the plan and no `CONNECT` text.
- The override takes all of the app's WebView traffic.
  A reverse bypass list limits it to one host where the feature exists.
- Another app on the phone can reach the loopback port.
  Bound: one allowed `name:port` with a fixed dial target,
  and a per-process password asked through `onReceivedHttpAuthRequest`
  (tried on WebView 83, 113 and 145).
- The app reloads after switching the override on or off.
- `PROXY_OVERRIDE` and the reverse bypass were present on WebView 113 and 145;
  83 lacks the bypass and lacks what the app requires today;
  84 to 112 were not tried, so the app checks both features at run time.

## For the relay

WebView 145 sends a ClientHello of about 1.8 KB in two or three reads;
the relay must put it together before it reads the name.

## Seen besides

A build targeting API 37 without `ACCESS_LOCAL_NETWORK` could not connect to an
on-link LAN address; one targeting 36 could.
The app targets 36 (`app/android/app/build.gradle.kts`).
This is not Block 13's alone.

## Not tried

A phone, a vendor's WebView, a real certificate, Massimo's own server, app,
signed answer and `PinningTrustManager`, a real reverse proxy, a network change,
the app in the background, IPv6, HTTP/3, a second app against the port.

## Waiting for the owner: D42, Block 13's route

- **A (recommended).**
  Block 13 stays, with route 2b in the app,
  and route 3 documented as an option on the same relay.
- **B.**
  Block 13 stays, with route 2b alone.
- **C.**
  Block 13 is dropped; the release ships with D40-A's limit.

A or B changes the block's app side, so a revision (`PLAN+`) comes before the
build.
