# Phone rig

`rig.sh` is the rig for checking the Android app on a real phone (AP MobileApp,
D196-A): up to four servers built from this tree on the loopback of this host,
each with a store of its own that stays between runs, a fake Cube for the first,
the audit that shows what each step did,
and the watcher that keeps `adb reverse` in place,
so that the phone reaches the servers as `https://127.0.0.1:<port>/`.
The emulator suite (`tools/app-emulator/`) is the automatic check;
this rig is for what only a phone shows:
the fingerprint, the lock screen, the phone's sleep and its network.

It needs Linux or WSL with `bash`, `setsid`, Go, `sqlite3` and `adb`
(`$ANDROID_HOME/platform-tools/adb`, else the one on the `PATH`);
the Android SDK and JDK 17 only for `apk`.
It writes nothing that git keeps:
`build` leaves the web UI's bundled parts, which git ignores, in the tree,
and `apk` Gradle's `app/android/app/build/`.

## The rig's directory

The directory is `-dir <path>`, or the environment's `MASSIMO_PHONE_RIG`:

```bash
export MASSIMO_PHONE_RIG=$HOME/phone-rig
tools/app-phone/rig.sh build
```

Keep it outside any git worktree.
A worktree is cleaned away when its work is done,
and the phone pins each server's certificate:
a server that starts with a new certificate is a new server to it.
The directory holds the build (`massimo`),
each server's directory (`a/` to `d/`) with its store,
its CA's and its own certificate and its node key,
and the logs and pid files (`a.log`, `a.pid`, `cube.log`, `adb.log`).
Every massimo process of the rig, the servers and the fake Cube,
starts with `env -i` and `MASSIMO_ENV_FILE=/dev/null`,
never with the checkout's `.env`, which points at real hardware.
The watcher is a shell script that runs adb in the caller's environment.

## The servers

| Server | Port | Cube | Used for |
|--------|------|------|----------|
| a | 9443 | a fake Cube with the UI suite's greeting (serial `KEQ0000100`), started with it | the main server |
| b | 9444 | none | a second server, a store of its own |
| c | 9445 | none | the same, and the one that can run an older build |
| d | 9446 | none | a fresh store, a server without an owner |

`MASSIMO_PHONE_BASE_PORT` (default 9443) moves the four ports together:
a is the base, b to d the three after it.
`MASSIMO_PHONE_CUBE_PORT` (62719) and `MASSIMO_PHONE_DISC_PORT` (23719)
move the fake Cube's ports.
The tests run the rig on other ports so.
The first `start` keeps the three ports in the rig's directory (`ports`),
so that a later `status` or `adb` without the variables finds the same ones.
A variable that is set and names another port is an error;
to change the ports, stop the rig and remove the file.
Each port is checked as a number from 1024 up.

Each server is a `massimo serve` over HTTPS with the certificate it makes,
`-proxy off`,
no search for Cubes but at the fake one (or at a port nothing answers),
and its update status read from a file that need not exist.
The stores stay between runs: a restart keeps the store,
the certificate and so the fingerprint the phone pinned, and the users,
keys and sessions the phone made.
To start over, stop the server and remove its directory.

Every start of a deletes every row of `auth_failures`, the address lockout,
the lockouts of its users too:
a page whose session died goes on asking,
each refused request counts as a failed sign-in,
and the lockout would hold the phone out of a restarted server.

## The commands

```bash
tools/app-phone/rig.sh build
tools/app-phone/rig.sh start a b
tools/app-phone/rig.sh status
tools/app-phone/rig.sh stop
```

| Command | What it does |
|---------|--------------|
| `build` | builds massimo from this tree into the rig, the web UI's parts first, as `make ui` bundles them, then the Makefile's own `go build` with its version and flavour (`LDFLAGS`), so that the app shows the server's true version |
| `start [a\|b\|c\|d ...]` | starts the servers named, all four where none is, each detached with its pid in `<s>.pid` and its log in `<s>.log`; it waits until the server says it listens; `start c -binary <path>` runs c from an older build |
| `stop [a\|b\|c\|d\|cube\|adb ...]` | stops the programs named by their pid files (SIGTERM, a frozen one too), everything where none is; the fake Cube outlives a restart of a, and `stop cube` ends it |
| `status` | says which servers run, on which port, and which are frozen |
| `freeze <s>`, `thaw <s>` | SIGSTOP and SIGCONT |
| `on <s> <action> <delay-s> [stop\|freeze]` | notes the server's highest audit id, waits until the audit shows `<action>` with the result ok after it, waits the delay, then stops the server (SIGTERM, the default) or freezes it; it prints no token |
| `audit <s> [from-id]` | prints the audit's rows after an id: id, time, users, token id, address, action, Cube, target, result, and the start of the request's detail, which the server wrote with its secrets removed |
| `adb <phone-address>` | starts the watcher, detached; `stop adb` ends it |
| `apk` | builds the FOSS debug app and prints where it is |

The servers start detached (`setsid`, no standard input),
so that they are no child of the shell that started them:
a program a harness started as a background task is reaped when it is frozen.

### Freeze and stop

Two ways to take a server away from the phone,
and the app meets them differently.
`stop` ends the server:
its connections close, and a request is refused at once.
`freeze` holds it still:
the connections stay open and nothing answers,
as at a server that hangs.
That is the case for the app's timeouts and its waiting screens.
`thaw` lets the server go on where it was.

`on` takes either at the moment the audit shows a step done,
such as `login` (a password sign-in),
`login.key` (a fingerprint sign-in) or `token.add` (a key added),
so that a step of the phone is cut at a point a hand cannot hit:

```bash
tools/app-phone/rig.sh audit a            # the last id is the mark
tools/app-phone/rig.sh on a login.key 2 freeze
```

The audit shows each step after it:
`rig.sh audit a <id>` is how a round checks what the phone did.

### The adb watcher

`rig.sh adb <phone-address>` follows the phone's wireless-debugging port at the address,
which changes when the phone sleeps, reconnects where it is gone,
and keeps `adb reverse tcp:<p> tcp:<p>` in place for the port of each running server.
Connect the phone once first,
with `adb connect <phone-address>:<port>` (the phone's wireless-debugging screen
shows the port); the address is a host name or an IP address,
such as `192.0.2.10`, without a port.
The watcher logs to `adb.log`.
The phone's address is only ever an argument.

`adb reverse` can stall on one port:
on one test the phone's connections to port 8443 never reached WSL,
while 9443 to the same server worked.
A port that stalls is left for another, on both sides:
`MASSIMO_PHONE_BASE_PORT` for the rig, and the URL on the phone.

### The app

`rig.sh apk` runs `./gradlew :app:assembleFossDebug` in `app/android` (JDK 17;
where another is the default, `JAVA_HOME=/usr/lib/jvm/java-17-openjdk-amd64`),
copies the APK into the rig's directory and prints its path.
Install it with `adb install -r <apk>`.
`app/README.md` says how the phone is paired for adb.

## On the phone

Type the whole URL, with `https://`:
the app probes one connection with it;
`host:port` makes it probe two, by HTTPS and by HTTP (`docs/app.md`).
Adding a server asks for a user's name and password on the phone,
which confirm it.
A server without users, as each of a fresh rig is, has no password to check:
touch "I sign in another way" and give a fingerprint;
the server's log (`<s>.log`) names the one of the certificate it made.
