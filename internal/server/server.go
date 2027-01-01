// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

// Package server keeps every configured Cube connected, runs a command
// queue per Cube and exposes state and commands over a JSON HTTP API.
//
// Routes (all JSON unless noted):
//
//	GET  /healthz
//	GET  /ca.crt                                     the box's CA certificate, to install in a browser (ca_api.go)
//	GET  /api/v1/cubes                               every Cube with connection and budget, and the ones found but not configured
//	POST /api/v1/cubes                               serve a Cube from now on, {"serial":"KEQ0000000"} (cubes_api.go)
//	POST /api/v1/cubes/discover                      look for Cubes on the LAN now
//	GET  /api/v1/demand                              the rooms that call for heat, over every Cube (demand.go)
//	GET  /api/v1/units, /api/v1/units/{id}           the heating units the caller sees (units_api.go)
//	GET  /api/v1/unit-source-keys                    the keys of a source's own units, by its own key
//	PUT  /api/v1/units/{source_key}                  a unit's description, by its source integration's own key
//	PATCH /api/v1/units/{source_key}/state           its state, by the same key
//	GET  /api/v1/units/events                        the units' stream (unit_events.go)
//	POST /api/v1/units/events/ticket                 a single-use ticket that opens it
//	POST /api/v1/units/{id}/set, /actions/{key}      a command to a unit (units_commands.go)
//	POST /api/v1/units/{id}/commands/{cmd}           its source's confirmation
//	GET  /api/v1/cubes/{sn}                          hello, budget, rooms, configuration
//	PUT  /api/v1/cubes/{sn}                          name, address, proxy and hidden list, in the store
//	DELETE /api/v1/cubes/{sn}                        stop serving the Cube; its row stays
//	GET  /api/v1/settings                            the server's settings (settings_api.go)
//	PUT  /api/v1/settings                            change them, {"stale_after":"36h"}
//	GET  /api/v1/cubes/{sn}/rooms                    rooms with their devices and states
//	GET  /api/v1/cubes/{sn}/devices                  all devices
//	GET  /api/v1/cubes/{sn}/devices/{rf}             one device: configuration and state
//	PUT  /api/v1/cubes/{sn}/devices/{rf}/setpoint    {"mode":"manual","temp":21.5} | {"mode":"auto"} |
//	                                                 {"mode":"vacation","temp":17,"until":"2026-11-10 12:00"}
//	PUT  /api/v1/cubes/{sn}/rooms/{id}/setpoint      same body, addressed to the whole room
//	GET  /api/v1/cubes/{sn}/backup?format=yaml|json  a backup file
//	GET  /api/v1/cubes/{sn}/backups                  the stored backups (backups_api.go)
//	POST /api/v1/cubes/{sn}/backups                  take one now
//	GET  /api/v1/cubes/{sn}/backups/{id}             a stored backup's file
//	DELETE /api/v1/cubes/{sn}/backups/{id}           remove one
//	GET  /api/v1/cubes/{sn}/backups/{id}/diff        what would turn another into it
//	GET  /api/v1/backups/unserved                    the Cubes not served that keep backups
//	POST /api/v1/cubes/{sn}/restore/plan             what restoring the backup in the body (or backup=<id>) would send
//	POST /api/v1/cubes/{sn}/restore?plan=<hash>      run it; progress as restore_step events; ?retry=<id> sends what is not done
//	GET  /api/v1/cubes/{sn}/restore                  how the restore goes or went
//	DELETE /api/v1/cubes/{sn}/restore                abort it
//	GET  /api/v1/cubes/{sn}/events                   server-sent events: connection and state changes
//	POST /api/v1/cubes/{sn}/events/ticket            a single-use ticket that opens the event stream
//	GET  /api/v1/apartments/{id}/events              the apartment's rooms' events of every Cube, merged
//	POST /api/v1/apartments/{id}/events/ticket       a single-use ticket that opens the apartment's stream
//	GET  /api/v1/events, POST /api/v1/events/ticket  one stream of all Cubes, and its ticket
//	POST /api/v1/cubes/{sn}/pairing                  start pairing (inclusion mode), {"seconds":60}
//	GET  /api/v1/cubes/{sn}/pairing                  pairing state and the devices that joined
//	DELETE /api/v1/cubes/{sn}/pairing                stop pairing
//	POST /api/v1/cubes/{sn}/reboot                   restart the Cube with a UDP R (cube_reboot.go)
//	POST /api/v1/cubes/{sn}/clock                    set the Cube's clock and its devices' to the server's (cube_clock.go)
//	GET  /api/v1/system                              how the server is installed, the computer, the caller's address (system_api.go)
//	GET  /api/v1/app-link                            the link that adds the server to the Android app, and its QR code (app_link_api.go)
//	GET  /api/v1/update                              newest signed release on the update channel
//	POST /api/v1/update                              ask the update helper to install it (needs a token), a backup of the server first (update_backup.go)
//	PUT  /api/v1/update/answer                       answer the question of the automatic update: now, tonight or skip (update_answer.go)
//	POST /api/v1/update/backup                       the backup of the server an update takes first, alone, for massimo update by hand (update_backup.go)
//	GET  /api/v1/restart                             whether the server can be restarted from here (restart_api.go)
//	POST /api/v1/restart                             restart it through its service manager
//	POST /api/v1/reload                              read the settings file again at once, as SIGHUP does
//	GET  /api/v1/reboot                              whether the server can reboot its computer from here (reboot_api.go)
//	POST /api/v1/reboot                              reboot it after a delay, through its root helper
//	DELETE /api/v1/reboot                            take back a reboot that waits
//	GET  /api/v1/store                               the store's file, schema and rows, as store info shows (serverinfo_api.go)
//	GET  /api/v1/config                              the settings in effect, as massimo server settings shows, secrets as set
//	POST /api/v1/login                               a session for a name and a password (login_api.go)
//	POST /api/v1/login/start, /login/finish          a session by OPAQUE, no password sent (opaque_api.go)
//	POST /api/v1/login/second                        the second factor's code after a password (second_api.go)
//	POST /api/v1/login/second/ask                    ask who may reset the factor, by mail (second_ask.go)
//	POST /api/v1/login/code                          a one-time code in place of a password (setupcode_password.go)
//	GET|POST /api/v1/password-reset                  the password reset by mail (mail_reset.go)
//	POST /api/v1/mail-links/open|register|redeem     a mailed link (mail_links.go)
//	POST /api/v1/login/key                           a session from the API key that calls, the apps' login by fingerprint
//	POST /api/v1/login/handover                      at the home address, a session for a handover token, ending its own (handover_api.go)
//	POST /api/v1/login/handover/check                at the home address, whether the exchange would take a handover token, which stays (handover_api.go)
//	POST /api/v1/login/handover/discard              at the home address, a handover token ended unexchanged (handover_api.go)
//	POST /api/v1/me/handover                         a handover token for the session of a sign-in (handover_api.go)
//	POST /api/v1/logout                              end the session
//	DELETE /api/v1/me/token                          revoke the token that calls, a session or a key with its sessions
//	DELETE /api/v1/me/password-mark                  the session forgets its password entered: its next change asks (asks.go)
//	GET  /api/v1/me                                  who the caller is and what the caller may do
//	GET  /api/v1/me/stays                            the caller's own stays, of any date
//	POST /api/v1/maintenance/on  an owner switches the maintenance mode on (maintenance.go)
//	POST /api/v1/maintenance/enter, /maintenance/off  the maintenance mode's two doors (maintenance.go)
//	GET  /api/v1/auth/invalidation, POST /auth/end-sessions, /auth/remove-passwords, /auth/confirm-addresses  an owner's buttons for all users (invalidate_api.go)
//	GET|POST /api/v1/users, /users/{name}, /users/{name}/tokens    the users and their tokens (users_api.go)
//	POST /api/v1/users/{name}/tokens/{id}/rekey      a new secret for an API key, shown once, its id and label kept
//	POST /api/v1/users/{name}/register               a registration by OPAQUE, its first step (opaque_api.go)
//	GET|POST|PUT|DELETE /api/v1/users/{name}/second-factor, POST …/recovery, …/code    the second factor (second_api.go)
//	GET|POST /api/v1/roles, /roles/{key}, /roles/{key}/disabled    the roles and their sets (roles_api.go)
//	GET|PUT /api/v1/capabilities, /capabilities/{key}, /capabilities/{key}/second-factor    the capabilities, disabled or not, and needing a second factor
//	GET  /api/v1/audit                               every request that changed something (audit.go)
//	GET  /api/v1/commands/{id}                       a write request with its steps on the queue (commands.go)
//
// Every route is registered with the capability it needs (auth.go): with users in
// the store, every /api request carries "Authorization: Bearer <token>", a session or
// an API key that names a user whose role grants the capabilities; without a store
// the one token of Options.Token is checked as before. The event stream also opens
// with ?ticket=<ticket> from POST …/events/ticket and, deprecated, ?token=<token>.
// Repeated failed checks lock the client's address out for a while. Every request
// that changes something is an audit row and a command row (audit.go, commands.go).
// A web UI for all of this is served at / (see ui.go).
//
// With Options.TLS set the server terminates TLS itself (the certificate
// from internal/certs, the listener wrapped by internal/serve), /healthz
// reports the certificate, and every response carries
// Strict-Transport-Security.
//
// With proxy listeners configured, the server also answers as a Cube on
// the LAN (TCP 62910 and UDP discovery), see internal/proxy.
package server

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"net"
	"net/http"
	"net/netip"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"go.metaworx.ch/massimo/internal/announce"
	"go.metaworx.ch/massimo/internal/applink"
	"go.metaworx.ch/massimo/internal/backup"
	"go.metaworx.ch/massimo/internal/battery"
	"go.metaworx.ch/massimo/internal/certs"
	"go.metaworx.ch/massimo/internal/cubeio"
	"go.metaworx.ch/massimo/internal/cubelan"
	"go.metaworx.ch/massimo/internal/devclock"
	"go.metaworx.ch/massimo/internal/engine"
	"go.metaworx.ch/massimo/internal/notify"
	"go.metaworx.ch/massimo/internal/password"
	"go.metaworx.ch/massimo/internal/protocol/cube"
	"go.metaworx.ch/massimo/internal/proxy"
	"go.metaworx.ch/massimo/internal/push"
	"go.metaworx.ch/massimo/internal/serverbackup"
	"go.metaworx.ch/massimo/internal/slogx"
	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/view"
)

// CubeConfig names one Cube to serve.
type CubeConfig struct {
	Serial string // for the URL and the logs; "" takes the one the Cube reports
	Addr   string // host[:port]
	Name   string // a user-friendly name shown next to the serial, optional
	// Hidden hides devices (and the rooms that hold only them) from every
	// view and keeps every write away from them, in addition to those of
	// cube.HiddenRoom; see view.Hidden. From the store's cubes.hidden,
	// seeded from MASSIMO_CUBE_<SN>_IGNORE.
	Hidden []cube.RFAddress
	// FollowDiscovery moves the connection to the address the Cube
	// answers discovery from, also when Addr is set; a Cube without Addr
	// always follows discovery.
	FollowDiscovery bool
	// Source is where the configuration came from, as the store's
	// cubes.source ("env", "ui", "flag"); "" without a store.
	Source string
	// ProxyAddress and ProxySerial are the store's proxy values, shown in
	// the API; the listeners themselves are Options.Proxy.
	ProxyAddress string
	ProxySerial  string
	// ProxyOff is the Cube's own proxy switch turned off (the store's
	// cubes.proxy_enabled; proxy_switch.go); the zero value, on, is that of
	// a Cube with no row.
	ProxyOff bool
	// SeedFromFile adds the Cube to the store, as seeded from the
	// settings file, once it reports its serial: the plain
	// MASSIMO_CUBE_ADDRESS without a serial.
	SeedFromFile bool
	// StoreID is the id of the Cube's row in the store, 0 without one:
	// the log of a Cube with a row is kept in the store (log.go).
	StoreID int64
}

// RestartOptions say who starts the server again after a restart from
// the API, and how it stops for one; cmd/massimo finds them.
type RestartOptions struct {
	// By names who starts the server again: "systemd", "launchd",
	// "windows" (the service manager), "exit" (whatever runs it, told by
	// the exit status); "" when nobody would, and Blocked says why.
	By string
	// Blocked is the cause, one of the restart's sentinels:
	// ErrRestartSwitchedOff, ErrRestartNoServiceManager or
	// ErrRestartJobObject, each refused with its code; another error is
	// refused with restart_unavailable and its own text, and nil with
	// restart_unavailable's.
	Blocked error
	// Restart stops the server for the restart, or asks the service
	// manager to; it is called once the answer to the request is written.
	Restart func() error
}

// Options configure a Server.
type Options struct {
	Cubes []CubeConfig
	Token string // API token; empty disables authentication
	// AuthFailures failed token checks from one address within
	// AuthWindow lock it out for AuthLockout (answered 429); zero values
	// take DefaultAuthFailures, DefaultAuthWindow and DefaultAuthLockout.
	AuthFailures int
	AuthWindow   time.Duration
	AuthLockout  time.Duration
	// PollInterval is how often each Cube is asked for its device list:
	// 0 is DefaultPollInterval, a negative value never (serve -poll 0).
	PollInterval time.Duration
	// SettingsFixedBy names, by a setting's key, the flag that decides
	// its value for this run instead of the store (serve -poll for
	// poll_interval), for GET /api/v1/settings' fixed_by.
	SettingsFixedBy map[string]string
	// CubeHold is how long a Cube's lost connection is held open, so that
	// it resumes when the network is back (cubelan.Options.Hold): 0 is
	// cubelan.DefaultHold, a negative value holds nothing.
	CubeHold time.Duration
	// cubeOptions, set by a test, changes the options of each Cube's
	// client before it is made: a short reply timeout, a quick dialer.
	cubeOptions func(*cubelan.Options)
	// RefreshInterval is how often each Cube's snapshot is refreshed in
	// full by reconnecting, so that a write the Cube acknowledged but did
	// not apply does not leave it wrong until the next restart; 0 never.
	RefreshInterval time.Duration
	// FollowUpDelays are the pauses between the re-reads of a device's
	// C line after a configuration write, FollowUpReconnectGap the least
	// time between two reconnects for the budget after writes (only with
	// RefreshInterval set); see followup.go. Zero values take the
	// defaults.
	FollowUpDelays       []time.Duration
	FollowUpReconnectGap time.Duration
	// StructureChecks are the times after a removal, placement or move
	// at which the Cube's free slots are read back (structure.go), the
	// last with a reconnect where none was read; nil takes
	// DefaultStructureChecks.
	StructureChecks []time.Duration
	// ResetSettle is how long after a repair's resets the device list is
	// read for the flags they cleared (repair_api.go); 0 takes
	// DefaultResetSettle.
	ResetSettle time.Duration
	Logger      *slog.Logger
	Version     string
	Queue       engine.Options
	// driftClock is the room checks' clock (drift.go), for the tests;
	// nil is time.Now. driftEvery is how often they run: 0 every
	// minute, a negative value never (the tests run them).
	driftClock func() time.Time
	driftEvery time.Duration
	// Proxy lists the LAN listeners on which the server itself answers
	// as a Cube (see internal/proxy), one per Cube.
	// One that cannot listen is tried again until it does.
	Proxy []ProxyListener
	// ShowHidden shows the hidden devices (those of cube.HiddenRoom and
	// of the Hidden lists) everywhere instead of hiding them.
	ShowHidden bool
	// Update configures the update endpoints (update_api.go).
	Update UpdateOptions
	// Restart configures the restart from the API.
	Restart RestartOptions
	// Reboot configures the reboot of the computer (reboot_api.go).
	Reboot RebootOptions
	// Install says how the server was installed, for GET /api/v1/system
	// (system_api.go): the package manager that owns the binary ("apt",
	// "brew"), else what runs it (InstallWindowsService, InstallSystemd,
	// InstallLaunchd); empty is InstallOther.
	Install string
	// ServerName is the server's name, which a new password set through
	// the users' API must not contain, beside the first label of the
	// request's host (AP PasswordRules, D50-A; password.Check), given as
	// a name: each run of letters in it is a word. Empty, as massimo
	// serve leaves it, takes the first label of the host's name
	// (password.HostWord of os.Hostname).
	ServerName string
	// DiscoverInterval is how often the server looks for Cubes on the LAN
	// (discovery.go), with a first run at the start; 0 runs it only on
	// request, and while a Cube configured by serial has no address or a
	// Cube following discovery is lost. Above 0, a lost Cube with a fixed
	// address is searched for too (searchLost).
	DiscoverInterval time.Duration
	// AddressRetry is how often discovery runs while a Cube needs it
	// (needSearch); 0 is a minute. The tests shorten it.
	AddressRetry time.Duration
	// BackupMinute is the unit of backups.auto_min and backups.auto_max
	// and how often a Cube's configuration is looked at for its
	// automatic backup (backups.go); 0 is a minute. The tests shorten it.
	BackupMinute time.Duration
	// DiscoveryWait is how long a run waits for answers (default
	// DefaultDiscoveryWait). DiscoveryAddr, the local address of the
	// discovery socket (default ":23272"), and DiscoveryTargets, where
	// requests go as host:port (default the broadcast addresses), exist
	// for tests.
	DiscoveryWait time.Duration
	// Announce is this run's announcement on the LAN, for the setting
	// announce in GET /api/v1/settings.
	Announce AnnounceState
	// FindIntegrations asks the LAN for the installations of integrations
	// (integrations_found.go), at the start and every 30 minutes; nil
	// looks for none.
	FindIntegrations func(ctx context.Context) ([]FoundIntegration, error)
	// BrowseServers asks the LAN for the massimo servers announced there,
	// beside each discovery run and for as long, so that a found Massimo
	// proxy, and a Cube one serves, names the server it runs on; by
	// multicast, or to the unicast addresses given (Options.DiscoveryTargets').
	// announce.Browse is one; nil looks for none.
	BrowseServers func(ctx context.Context, wait time.Duration, unicast ...net.IP) ([]announce.Found, error)
	// MailResolver looks up whether a domain takes mail, where the
	// setting auth.user_names asks it; nil asks the box's DNS. The tests
	// give a fake one.
	MailResolver     store.MailResolver
	DiscoveryAddr    string
	DiscoveryTargets []string
	// LookupMAC gives the MAC of an address that answered discovery
	// (default cubelan.LookupMAC, the ARP cache), for tests: the loopback
	// has no ARP entries.
	LookupMAC func(net.IP) string
	// CubePort is the TCP port of a Cube whose address comes from
	// discovery (default 62910), for tests.
	CubePort int
	// Store is the persistent store (internal/store): the found Cubes are
	// kept there, and /healthz names its node. nil keeps everything in
	// memory, as before the store.
	Store *store.Store
	// FileCubes is what the settings file says about each Cube, by
	// serial in upper case: a line that differs from the store is shown
	// on the Cube in GET /api/v1/cubes (store.Differences).
	FileCubes map[string]store.FileCube
	// SettingsFile names the settings file, for the log.
	SettingsFile string
	// SettingsNotes are the notes on the settings file the start read,
	// their texts (cmd/massimo, env.LoadFile): the start writes them as
	// a settings_read warning after its server_started (logStarted).
	SettingsNotes []string
	// ProxyFixed says the proxy listeners came from the command line
	// (-proxy): a proxy address changed through the API is stored, and
	// takes effect at the next start without -proxy.
	ProxyFixed bool
	// StaleAfter and StaleAfterWall are the stale thresholds of the
	// device views, of radiator and of wall thermostats (0:
	// view.StaleAfter, view.StaleAfterWall); SetStaleAfter and
	// SetStaleAfterWall change them while the server runs.
	StaleAfter, StaleAfterWall time.Duration
	// NoMaintenanceSwitch says that the maintenance mode cannot be
	// switched on from the page: the server an app carries on a phone,
	// which has no command line, and whose app switches the mode on and
	// off with the store (POST /api/v1/maintenance/on is
	// maintenance_not_here; AP IncidentTools v1.2, Block 12, D27-A).
	NoMaintenanceSwitch bool
	// maintenanceEvery is how often the running server reads the
	// maintenance mode to close or open its proxies and end its event
	// streams, for the tests; 0 takes maintenanceTick.
	maintenanceEvery time.Duration
	// notifyClock is the notification rules' clock, for the tests; nil
	// is the real one.
	notifyClock notify.Clock
	// clock is the time of the pump's events, the automatic resets
	// (autoreset.go) and the error watch's timers (errorwatch.go), for
	// the tests; nil is the real one.
	clock notify.Clock
	// selfCheckTick is the tick of the server's own release check
	// (updateLoop), for the tests; 0 is a minute.
	selfCheckTick time.Duration
	// checkClock is the clock of the radio health checks, such as the
	// readings of the Cubes' free slots (slots.go), for the tests; nil is
	// the real one.
	checkClock func() time.Time
	// cubeClock is the server's clock the Cubes' clocks are checked
	// against at their greetings and set to (cube_clock.go), for the
	// tests; nil is the real one. noClockCheck leaves the check out, for
	// the tests, whose recorded greeting's clock is weeks behind theirs;
	// clockReadBack is how long after a Cube took its time it is read
	// back: 0 for clockReadBackAfter, negative never.
	cubeClock     func() time.Time
	noClockCheck  bool
	clockReadBack time.Duration
	// systemZone, where set, names the system's zone for the setting
	// server.time_zone to start from, in the tests alone (timezone.go).
	systemZone func() string
	// systemOffset, where set, is the system's current offset from UTC in
	// seconds, which the setting takes where no name of its zone is found.
	systemOffset func() int
	// keyOnlyChecked, for the tests, is called with the user's name once
	// Key only's rule has passed on the user as the request read it and
	// before anything is written (users_api.go): what it changes is what
	// another request changed meanwhile; nil for none.
	keyOnlyChecked func(name string)
	// ownPasswordStored, for the tests, is called with the user's name once
	// a user's own new password is stored and before the other sessions and
	// keys are ended (users_endothers.go): what it changes is what happens
	// between the two; nil for none.
	ownPasswordStored func(name string)
	// Deliverers take a user's notifications beside Web Push: an app
	// embedding the server shows them itself (push.Local).
	Deliverers []push.Deliverer
	// pushClient and pushRetry are Web Push's client and waits, for the
	// tests; nil for push.Sender's defaults.
	pushClient *http.Client
	pushRetry  []time.Duration
	// proxyRetry is the first and the longest wait between a proxy
	// listener's tries, for the tests; zero for 1 s and 30 s.
	proxyRetry [2]time.Duration
	// proxyAfter times the windows of the proxy's and its clients'
	// commands' counted lines (proxycount.go), for the tests; nil for the real time.
	proxyAfter afterFunc
	// ProxyListen opens a proxy listener in place of net.Listen: for a
	// test that holds the proxy's port (testkit.Ports), so that no
	// other program takes it before the proxy listens; nil is
	// net.Listen.
	ProxyListen func(addr string) (net.Listener, error)
	// hostNets returns this host's networks in place of its interfaces',
	// for the tests of other_network (hostnets.go).
	hostNets func() []*net.IPNet
	// confirmWithin is how long a write's devices have to show it, for
	// the tests; zero for defaultConfirmWithin (confirm.go).
	confirmWithin time.Duration
	// holdGate, where set, is called as each hold of a Cube's queue
	// begins, after the hold's event, and the hold waits until it
	// returns: for the tests, whose rig holds it until the test lets it
	// go, so that a test acts within a hold for as long as it needs; nil
	// holds nothing.
	holdGate func(engine.Hold)
	// noStopBackups leaves out the backups a stop takes (backupsAtStop),
	// for the tests of a stop that is not clean, as a crash or a kill.
	noStopBackups bool
	// discoveryLate is how long, from an answer, a discovery run waits
	// for its N and c answers where DiscoveryWait ends sooner
	// (cubelan.SearchOptions.LateWait), for the tests, whose proxies never
	// send them; zero for the search's second.
	discoveryLate time.Duration
	// rebootStuck is how long the server still runs after its reboot was
	// taken before it counts the reboot as failed, for the tests; zero
	// for defaultRebootStuck (reboot_api.go).
	rebootStuck time.Duration
	// TLS, when set, is the certificate source of a server that
	// terminates TLS itself (internal/serve, its listener). Its port
	// answers plain HTTP to this computer, the trusted proxies and the
	// callers PlainHTTP names (plain.go). On a connection that showed the
	// public certificate (certs.ShownFrom) every response carries
	// Strict-Transport-Security for HSTSDays days, max-age=0 with zero,
	// which clears what a browser remembered; behind a reverse proxy the
	// proxy terminates TLS and sets it. /healthz and GET /api/v1/system
	// report the certificate their connection showed as "tls".
	TLS      certs.Source
	HSTSDays int
	// PlainHTTP names the callers answered in plain HTTP beside this
	// computer and the trusted proxies (ParsePlainHTTP).
	PlainHTTP PlainHTTP
	// TrustedProxies are the reverse proxies whose X-Forwarded-For and
	// X-Real-IP name the client (clientIP); empty, the headers are
	// ignored.
	TrustedProxies []netip.Prefix
	// PublicURL is MASSIMO_PUBLIC_URL, whose origin the signed answer
	// vouches for (proof.go).
	PublicURL string
	// ProxyCerts are the certificate files of the reverse proxies
	// (MASSIMO_PROXY_CERTS), which the signed answer names through a
	// trusted one; none, it names the origin.
	ProxyCerts []string
	// proxyCertsEvery is how often those files are read beside the
	// requests; zero, proxyCertsRead. A test's.
	proxyCertsEvery time.Duration
	// AllowedHosts are the names, in lower case, an open server answers
	// to besides its own (openHostAllowed): MASSIMO_ALLOWED_HOSTS
	// (ParseAllowedHosts) and the host of MASSIMO_PUBLIC_URL.
	AllowedHosts []string
	// LAN and ProxyLAN are the box's and the reverse proxy's addresses in
	// the home network, as the settings name them (applink.ParseHosts).
	LAN, ProxyLAN []applink.Host
	// KeyInBackups is whether this start puts the key file, identity.key,
	// into the server's backups (serve -key-in-backups,
	// MASSIMO_KEY_IN_BACKUPS; keyfile.go): the option of the start, never
	// a setting of the store.
	KeyInBackups bool
	// AppContractMin overrides AppContractMin, the app_contract.min of
	// /healthz, for a test server (serve's hidden -app-contract-min); 0
	// keeps the constant.
	AppContractMin int
	// BackupTLSFiles are the TLS files a server backup carries beside
	// the store and the settings file (SettingsFile), with their roles,
	// read at each backup: what serve was started with (internal/serve,
	// BackupTLSFiles); nil for none (serverbackups.go).
	BackupTLSFiles func() []serverbackup.TLSFile
	// RestoreTLSPlace is where a restore of a server backup puts its TLS
	// files on this box (internal/serve, RestoreTLSPlace); nil restores
	// none (serverrestore.go).
	RestoreTLSPlace func() serverbackup.TLSPlace
	// CheckBoxCert has the server's own certificate checked, and made
	// again where the box's CA did not sign it, at once (internal/serve,
	// certs.ByName.CheckBox): after a restore of TLS files that no restart
	// follows (serverrestore.go); nil checks none.
	CheckBoxCert func()
	// ServerBackupNoCatchUp leaves a scheduled server backup missed while
	// the server was down to the next daily time, instead of making it
	// five minutes after the start (serve -backup-catch-up=false): for a
	// test server, whose fresh store has missed every run, and whose
	// tests a backup made meanwhile would disturb.
	ServerBackupNoCatchUp bool
	// serverBackupClock and serverBackupZone are the schedule's clock
	// and the box's time zone, for the tests; nil for the real time and
	// time.Local.
	serverBackupClock notify.Clock
	serverBackupZone  *time.Location
	// mailClock is the outbox's clock (mail_outbox.go), for the tests;
	// mailCrash, where it says so, ends a send before it is written as
	// sent, as a server that stops then does.
	mailClock notify.Clock
	// noticeQueuing runs in the goroutine that queues a security notice,
	// before it does (a test's).
	noticeQueuing func(ctx context.Context, kind string)
	// askQueuing runs in the goroutine of a request to a manager, after the
	// day's one is taken and before anything is queued (a test's).
	askQueuing func(ctx context.Context)
	// resetLooking runs in the goroutine of a password reset's request,
	// before anybody is looked up (a test's).
	resetLooking func(ctx context.Context)
	// resetPause says how long a reset's lookup waits; nil: resetPause.
	resetPause func() time.Duration
	// resetLocked runs in a reset's redeem once it holds factorMu, and
	// resetWriting after the code is judged, before the password is
	// written: the tests' changes in between.
	resetLocked, resetWriting func(ctx context.Context)
	mailCrash                 func() bool
	// mailKinds are further kinds of mail, for the tests (mailKinds).
	mailKinds map[string]mailKind
	// linkKinds are kinds of link in place of linkKinds' own, for the tests.
	linkKinds map[string]linkKind
	// asksOff keeps the password's asks off (asks.go; AP KeyLife, D40-A):
	// for the tests that predate the asks alone, which storeOptions
	// builds. Nothing outside the package sets it: no flag, setting or
	// variable reaches it, and every server serve builds asks.
	asksOff bool
	// proxyAlertEvery is how often the shared-LAN alert's condition is
	// read again (proxy_alert.go), in the tests alone; 0 is a minute.
	proxyAlertEvery time.Duration
	// scopeRead replaces the store's read of a user's scope (scope.go), for
	// the tests: one that fails shows that a scope that cannot be read
	// refuses, and one that notes its time, that it is read at the call's.
	scopeRead func(context.Context, store.User, time.Time) (*store.Scope, error)
	// unitIntegrationRead replaces the store's read of an integration by
	// the units' visibility (units_api.go), for the tests: one that counts
	// bounds the reads of a list.
	unitIntegrationRead func(context.Context, int64) (store.Integration, bool, error)
	// askClock is the clock of the password's marks and of the proofs the
	// asks redeem (asks.go), and of the second factor's pending steps and
	// codes (second_api.go), for the tests; nil is the real one.
	askClock func() time.Time
	// proofClock is the clock of the phone's signatures: the windows taken,
	// the phone's time judged and the refusals' minute (keyproof.go), for
	// the tests; nil is the real one.
	proofClock func() time.Time
	// passwordChecked and signInChecked, for the tests, are called with
	// the user's name between what was checked against its password and
	// what that check lets happen: the write of a new password
	// (passwordChecked), and the session of a password sign-in
	// (signInChecked). nil in production.
	passwordChecked func(name string)
	// mailBlockedRead, where not nil, is run each time the server reads
	// whether it can send a link (mailBlocked): a test's count.
	mailBlockedRead func()
	signInChecked   func(name string)
	// writeJudged, for the tests, is called between what a change of a user,
	// a role, an integration or a key was judged on and its write, a clear of a
	// user's flags among them. nil in
	// production.
	writeJudged func()
	// unitCommandSent, for the tests, is called once a heating unit's command
	// waits for its source and before its request is answered, with the
	// command's id. nil in production.
	unitCommandSent func(string)
	// unitCommandChecked, for the tests, is called where a heating unit's
	// command passed its checks, the cap among them, and its row is not yet
	// the unit's. nil in production.
	unitCommandChecked func()
	// unitCommandEnded, for the tests, is called where a heating unit's
	// command ran out of time, between its end and its line.
	unitCommandEnded func(string)
	// run are the settings run's waits and limits, for the tests; the zero
	// value takes the defaults (runTimes).
	run runTimes
}

// ProxyListener describes one Cube-protocol listener of the server.
type ProxyListener struct {
	Serial string // which Cube; empty with a single configured Cube, or with CubeAddr
	// CubeAddr names the Cube by its configured address (CubeConfig.Addr)
	// where Serial is empty: a Cube whose serial was not known at the
	// start, such as the plain MASSIMO_CUBE_ADDRESS's, served beside
	// others. The server keys such a Cube by that address (register),
	// and keeps that key beside the serial once it reports one (pump).
	CubeAddr string
	Addr     string // host:port to listen on, usually ":62910"
	// Discovery answers UDP discovery requests for this Cube; only
	// meaningful for a listener on the Cube's port 62910.
	Discovery bool
	// DiscoverySerial replaces the serial in discovery replies (the
	// original software keeps one answer per serial).
	DiscoverySerial string
}

// Server is the HTTP API over a set of Cubes.
type Server struct {
	mail    mailGate // the lookups of a new name's domain (usernames.go)
	opts    Options
	log     *slog.Logger
	stopWhy atomic.Value // string: why the server will stop (noteStop)
	started time.Time    // when the server was created, for /healthz
	// ring is the lock and the ids of the runtimes' rings, the log of a
	// Cube without a row in the store (log.go).
	ring logRing
	// unitBound bounds the log's lines that the heating units' sources
	// cause (unit_limit.go).
	unitBound unitBound
	// unitCmds holds the heating units' commands that wait, and the
	// sources' streams (units_commands.go).
	unitCmds unitDispatch
	// cubesLoadedUnread notes that page.cubes_loaded could not be read, so
	// that the log says it once (cubesLoaded).
	cubesLoadedUnread atomic.Bool
	// notify runs the notification rules (push_api.go), nil without a
	// store; vapidMu makes the VAPID key once; webPush delivers what the
	// rules decide, and pushSlots bound the deliveries under way.
	notify    *notify.Sink
	vapidMu   sync.Mutex
	webPush   *push.WebPush
	pushSlots chan struct{}
	mu        sync.RWMutex
	cubes     map[string]*runtime // by serial, lower case
	order     []string
	mux       *http.ServeMux
	// routeTable is what register recorded of each /api route: its method,
	// pattern, capability and scope mode (route_modes.go), which the tests
	// read in place of the source.
	routeTable []routeInfo
	// modesOff turns the scope modes off for one server, in the tests alone
	// (route_modes.go): the twin tests compare a twin with the original a
	// scoped caller would find 404. No non-test file sets it
	// (TestModesOffIsTestOnly).
	modesOff atomic.Bool
	handler  http.Handler // the mux, behind the HSTS header with TLS

	limiter     failureLimiter
	authLockout time.Duration // the lockout in effect, for the log
	signIns     signIns       // the addresses with a login running
	// integrationRequests bounds the registration requests per address
	// (integrations_api.go).
	integrationRequests requestLimit
	// mailTests bounds the test mails, of every caller together
	mailDeadline time.Duration // of a whole test mail
	// mailSendContext bounds a test mail by mailDeadline
	// (context.WithTimeout); a test ends it at a moment of its own.
	mailSendContext func(context.Context, time.Duration) (context.Context, context.CancelFunc)
	mailTests       requestLimit
	testMailMu      sync.Mutex // one admission of a test mail at a time
	// linkByAddress, linkRegisters and linkAll bound the mail link routes
	// (mail_links.go).
	linkByAddress requestLimit
	linkRegisters requestLimit
	linkAll       requestLimit
	// resetByAddress and resetByAccount bound the requests for a password
	// reset, and resetSlots those looked up at once (mail_reset.go).
	resetByAddress requestLimit
	resetByAccount requestLimit
	resetSlots     chan struct{}
	// verifyHour and verifyDay bound the verification mails of one account,
	// an address set and a mail sent again together (users_email.go).
	verifyHour requestLimit
	verifyDay  requestLimit
	outbox     mailState         // the outbox's worker (mail_outbox.go)
	notices    sync.WaitGroup    // the security notices being queued (mail_notices.go)
	integFound foundIntegrations // integrations_found.go
	logins     opaqueLogins      // the sign-ins started or waiting for a second factor, and the proofs given
	factorMu   sync.Mutex        // one code of a second factor judged at a time (second_api.go)
	// invalidateMu holds one of an owner's steps of the invalidation at a
	// time, so that one entry of the password runs one (invalidate_api.go)
	invalidateMu sync.Mutex
	// untold holds one queueing of an invalidation's notices at a time;
	// under it, untoldFailed says that the last one failed and untoldNext
	// when the next may be tried (tellInvalidated).
	untold       sync.Mutex
	untoldFailed bool
	untoldNext   time.Time
	// enrolments are the new secrets waiting for their first code, by
	// user; under factorMu.
	enrolments map[int64]pendingEnrolment
	marks      passwordMarks // when a password was last entered on each session (asks.go)
	// codeMarks are when a code of the second factor was last entered on a
	// session, kept as marks keeps the password's (second_fresh.go).
	codeMarks passwordMarks
	oidc      oidcFlows // the sign-ins through a provider started, and their codes (oidc.go)
	tickets   *ticketStore
	refusals  *refusalAudit // nil without a store
	// keyProofs and keyRefusals are the phone's signatures checked per
	// key and the throttle of the refusals written to a key's row
	// (keyproof.go).
	keyProofs   keyProofs
	keyRefusals keyRefusals
	// plainRefusals keeps when a refused plain request was last logged
	// (plain.go).
	plainRefusals plainRefusals
	// handoverRefusals keeps when a refused handover was last logged at warn,
	// for each address and reason (handover_api.go).
	handoverRefusals plainRefusals
	// codeRefusals are the revokes by code that matched no token, or were
	// refused: one row per address and minute of their own, apart from
	// the other refused requests (quietAudit); nil without a store.
	codeRefusals *refusalAudit
	// linkRefusals are the refused redeems of mailed links, counted as
	// codeRefusals and apart from them: a row names one route, so that one
	// route's refusals are not hidden in the other's count.
	linkRefusals *refusalAudit
	// steps writes the queues' step rows in order (commands.go).
	steps   serialWorker
	updates updateCheck
	// updateNext is when the server's own release check is due
	// (updateTick), zero before the first, and auto the night's
	// automatic update (update_auto.go); the update loop's alone.
	updateNext time.Time
	auto       autoState
	// yieldUntil is until when, in Unix nanoseconds, no settings run
	// begins a room, so that an update gets its turn (config_run_resume.go).
	yieldUntil atomic.Int64
	// turn is the settings runs' turn on the air (config_run_turn.go).
	turn runTurn
	// updateMu holds one update request at a time (startUpdate).
	updateMu sync.Mutex
	// historyMu holds the last updates' row while it is read and written
	// again (editHistory).
	historyMu sync.Mutex
	// restartGate lets one restart through (restart_api.go), pending
	// lists what applies only at the next one, and refused what the
	// next start refuses (SetRefused).
	restartGate restartGate
	// sb is the state of the server's backups (serverbackups.go).
	sb serverBackups
	// newBox is the backup a new box was handed to start from (newbox.go).
	newBox newBoxState
	// reboot is the reboot that waits (reboot_api.go).
	reboot    rebootPlan
	pendingMu sync.Mutex
	pending   []string
	refused   []Refusal
	// the settings file, when it was last read, and what reads it again
	// (restart_api.go, SetReloader)
	settingsFile string
	settingsRead time.Time
	reloader     func(context.Context) (ReloadResult, error)
	configView   func() ConfigView // serverinfo_api.go, SetConfigView
	// token is the one token without a store (auth.go, legacyToken).
	tokenMu sync.RWMutex
	token   string
	// streamKeepAlive is the event streams' keep-alive in nanoseconds,
	// at which each also asks whether its caller is still let in.
	streamKeepAlive atomic.Int64
	// streamNudge has every event stream ask that at once, as at its
	// keep-alive: for the tests, which ask it themselves (the rig's
	// keepAlive, docs/testing.md), rather than wait for keep-alives
	// that a loaded runner spaces out.
	streamNudge nudge
	// unitStream is the heating units' stream, of the whole server
	// (unit_events.go).
	unitStream unitStream
	// cubesChanged ends the streams of all Cubes (merged_stream.go) when a
	// Cube is added or removed, or one's serial is learned.
	cubesChanged nudge
	// copyMu guards copies, the number of the newest event every Cube's
	// runtime got a copy of (publishCopies).
	copyMu sync.Mutex
	copies uint64

	// apiAddr is where the API listens (SetAPIAddr), under mu, for GET
	// /api/v1/system; proxyCheck the proxy's certificate (proxied.go).
	apiAddr    net.Addr
	proxyCheck proxyCheck
	// The signed answer (proof.go): proofs bounds them per address,
	// proofRefusals is when an address's refusal was last logged, and
	// proxyCerts the proxy's certificate files, nil for none.
	proofs        requestLimit
	proofRefusals plainRefusals
	proxyCerts    *certs.ProxyCerts
	proxiedURL    proxiedURL // the announcement's url (proxied.go)

	// Discovery, see discovery.go.
	responder *proxy.Responder // the proxies' discovery socket, when serving
	discMu    sync.Mutex
	discRun   *discoveryRun   // the run going on, if any
	discNext  *discoveryRun   // the run to start when discRun ends, if any
	ctx       context.Context // Run's, for work that outlives a request
	cubesCtx  context.Context // the runtimes', which outlives Run's by the stop's backups
	foundMu   sync.Mutex
	found     map[string]*foundCube // by serial, upper case
	servers   []announce.Found      // the servers announced at the latest run, under foundMu
	nets      hostNets              // this host's networks, for other_network (hostnets.go)

	// The runtimes' and the proxies' goroutines, see runtimes.go.
	wg       sync.WaitGroup
	cubeMu   sync.Mutex // serialises adding, changing and removing Cubes (cubes_api.go)
	settleMu sync.Mutex // serialises the settles of the log's alerts (logalerts.go)
	// backfillWake has backfillAlerts run again (settler.go).
	backfillWake chan struct{}
	// beforeBackfill runs before each run of it, nil but in the tests.
	beforeBackfill func()
	discWake       chan struct{} // wakeDiscovery
	proxyMu        sync.Mutex
	proxies        []*proxyRun
	// proxyPlans are the listeners each Cube is meant to have, running or
	// stopped by a switch, under proxyMu; proxySwitchMu serialises what
	// starts and stops them; proxyDisabled is the setting proxy.enabled
	// turned off (proxy_switch.go).
	proxyPlans    []proxyPlan
	proxySwitchMu sync.Mutex
	proxyDisabled atomic.Bool
	// proxiesShut says, under proxyMu, that the maintenance mode holds
	// the proxy listeners closed (maintenance_follow.go).
	proxiesShut bool
	// shutUnread says, under proxyMu, that they are held because the
	// mode could not be read at the start, for the log.
	shutUnread bool
	// staleAfter and staleAfterWall are the stale thresholds in effect,
	// in nanoseconds.
	staleAfter, staleAfterWall atomic.Int64
	// windowWarn and windowAlert are how long a window may stay open
	// before it counts as open too long, in nanoseconds (SetWindowLimits).
	windowWarn, windowAlert atomic.Int64
	// clockWarn and clockError are how far off a device's clock may be
	// before it counts as a warning, then an error, in nanoseconds
	// (SetClockLimits, device_clock.go).
	clockWarn, clockError atomic.Int64

	// fileCubes is Options.FileCubes, by serial in upper case; "" is the
	// plain MASSIMO_CUBE_ADDRESS Cube until it reports its serial.
	fileMu    sync.Mutex
	fileCubes map[string]store.FileCube
	// diffs are the file's differing lines per serial (noteRow).
	diffs map[string][]fileDifference
}

type runtime struct {
	// logRef is what the log compares the Cube's lines with; only the
	// pump touches it (logdiff.go).
	logRef logRef

	cfgMu sync.RWMutex
	cfg   CubeConfig // through config and setConfig: the API changes it
	// storeID is the Cube's row in the store, from CubeConfig.StoreID or
	// learned at its first connection; 0 keeps the log in the ring.
	storeID atomic.Int64
	// store is the server's store, for the log; nil without one.
	store *store.Store
	// proxyLines counts the repeated lines of the proxy's clients
	// (proxycount.go).
	proxyLines *proxyCounter
	// commandLines counts the repeated failures of the commands these
	// clients pass on (proxycount.go).
	commandLines *proxyCounter
	// reset is the Cube's factory reset and its window for the proxy's
	// clients (reset_window.go).
	reset resetGate
	// proxyLimits are what the proxy's client addresses have asked of the
	// Cube (AP ProxyLimits, Block 2).
	proxyLimits *proxy.Limits
	// runMu guards cancel and done, which stop the runtime's goroutines
	// (runtimes.go).
	runMu      sync.Mutex
	cancel     context.CancelFunc
	done       chan struct{}
	life       <-chan struct{} // closed as its context ends (stopped)
	client     *cubelan.Client
	queue      *engine.Queue
	serialMu   sync.Mutex
	serial     string // through cubeSerial and learnSerial: the pump learns it
	showHidden bool
	follow     *followUp // re-reads after writes, see followup.go
	// confirms are the writes the devices have not shown yet
	// (confirm.go).
	confirms confirmations
	// removed is set, under the server's proxyMu, once removeCube has
	// begun: no listener starts for the runtime from then on
	// (startProxyOn).
	removed bool

	// last is each device's state as the last state event had it, for
	// the changes of the next one; only the pump uses it.
	last map[cube.RFAddress]*view.State
	// battery keeps the devices' battery levels (battery.go).
	battery *battery.Tracker
	// devClocks estimates the devices' clocks, and devClockLog keeps
	// whether it was rebuilt and the levels the log has (device_clock.go).
	devClocks   *devclock.Tracker
	devClockLog deviceClocks
	// walls is each wall thermostat's last mode, for wall_reset; only the
	// pump uses it (wallreset.go).
	walls map[cube.RFAddress]*wallMemo
	// resets are the devices' automatic resets of their communication
	// error (autoreset.go).
	resets autoResets
	// errWatch follows the devices' flags: a communication error back
	// after its reset, a flag that lasts a day (errorwatch.go).
	errWatch errorWatch
	// vwt is the rooms' uids and settings, and each room's virtual wall
	// thermostat as its last event had it (vwt.go).
	vwt vwtState
	// devices is each device's life and room, by radio address, from the
	// store (SyncDevices), for the log's room_id and device_id; the pump
	// and the answers to a device's life write it, under devicesMu
	// (devices.go). livesMu makes a write of the store's device lives and
	// the cache's reload one step, the pump's sync and the routes' answers
	// one after the other (devicelife_api.go), taken before devicesMu.
	livesMu sync.Mutex
	// failedMoves is, by the id of a device life, the move answered "new"
	// that went through and did not start its new life for the reason
	// store (finishLifeOnMove): the room the life left and the room it
	// went into. In memory only, under livesMu: a restart forgets it
	// (AP Apartments v1.4, Block 3, S2, D49-A).
	failedMoves map[int64]failedMove
	devicesMu   sync.Mutex
	devices     map[string]store.Device
	// programs holds the week programmes written and not yet confirmed
	// by the devices' configurations (etag.go).
	programs pendingPrograms
	// drift is the room checks' state: disagreeing members, programme
	// drift, the re-sends and Massimo's last setpoint per room
	// (drift.go).
	drift driftState
	// proxyVirtual is the Cube's option proxy_virtual: its proxy shows
	// clients the virtual wall thermostats (proxy_virtual.go).
	proxyVirtual atomic.Bool

	subs   map[chan event]*subscriber // the stream subscribers (resume.go)
	subsMu sync.Mutex
	// eventRing numbers the stream's events and keeps the last of them
	// for a reconnecting client, under subsMu (resume.go).
	eventRing[published]
	// ring is the server's (Server.ring), under whose lock events is
	// changed and read; events is the last logSize events, for GET …/log
	// of a Cube without a row in the store, each with its id.
	ring   *logRing
	events []event

	// bk is the Cube's configuration against its newest backup, for the
	// automatic backup (backups.go).
	bk backupWatch

	runs configRuns // the settings run or restore (config_run.go)

	// structure is the lock of a change of rooms, devices and their
	// metadata, see lockStructure.
	structure chan struct{}
	configs   chan struct{} // one configuration write at a time (lockConfig)

	// evlog takes the events' lines (eventline.go): the server's root
	// logger, each line saying its own source.
	evlog *slog.Logger
	// sentTo names, per device, the command last sent to it, for the
	// device's next state line (proxylog.go).
	sentTo stateCommands
	// asked is who asked for what of each device, for the source of its
	// setpoint changes (asked.go).
	asked askedRecord
	// known is each RT's and WT's last known mode, setpoint and holiday
	// end (setby.go), filled from the store once (knownRead, tried last
	// at knownTried); lost says that the Cube is not watched since
	// lostAt, and blind when the connection that ended a long such time
	// was seen. The pump's alone.
	known      map[cube.RFAddress]*lastKnown
	knownRead  bool
	knownTried time.Time
	lost       bool
	lostAt     time.Time
	blind      time.Time
	// rebooted says that the Cube was told to restart, which ends the
	// watching with no disconnect: the next greeting begins a gap.
	rebooted atomic.Bool
	// slots is the readings of the Cube's free slots, for the warning
	// of slots that stay full (slots.go).
	slots slotWatch
	// clockCheck is the Cube's clock as its greetings showed it, for the
	// warning of a clock that is off (cube_clock.go).
	clockCheck clockWatch
	// cong is the findings of the Cube's C lines against its metadata
	// (congruence.go).
	cong congruence
	// judge runs the checks of congruence.go, for the code that has the
	// runtime alone (watchStructure).
	judge func()
	// clock is the server's clock of the radio health checks
	// (Server.checkNow).
	clock func() time.Time
	// pumped is the Seq of the last client event the pump has handled,
	// stored once its handling is over: for tests alone (pumpSync), it
	// changes nothing.
	pumped atomic.Uint64
}

// lockStructure takes the Cube's structure lock, so that one change of
// rooms and devices at a time reads the metadata, sends its radiograms
// and writes the metadata: two built from the same reading would lose
// one of them, the more so as the queue lets a metadata write supersede
// one still waiting. It waits as long as ctx lets it and returns the
// function that releases the lock.
func (rt *runtime) lockStructure(ctx context.Context) (func(), error) {
	select {
	case rt.structure <- struct{}{}:
		return func() { <-rt.structure }, nil
	case <-ctx.Done():
		return nil, refuse(http.StatusServiceUnavailable, codeStructureBusy)
	}
}

// lockConfig takes the Cube's lock of the configuration writes, the week
// programmes, the copies of a room's settings, the re-sent
// configurations and a predecessor's restored settings among them, so that
// one at a time is merged into the devices' configurations, sent and
// recorded as on its way (writtenConfig): two merged into the same
// configuration would each put the other's change back, since a 0x11 or
// a 0x12 carries every value of its kind (AP ConfigWrites v1.0). It
// waits as long as ctx lets it and returns the function that releases
// the lock.
func (rt *runtime) lockConfig(ctx context.Context) (func(), error) {
	select {
	case rt.configs <- struct{}{}:
		return func() { <-rt.configs }, nil
	case <-ctx.Done():
		return nil, refuseSaying(http.StatusBadGateway, ctx.Err().Error(), codeCommandTimedOut)
	}
}

type event struct {
	Kind   string `json:"kind"`
	Device string `json:"device,omitempty"`
	// Serial is the S/N of the device the event concerns, also when the
	// device has no state yet or is gone; for the Cube's own
	// configuration, the Cube's.
	Serial string `json:"serial,omitempty"`
	// Source says whose the event is: "device" for a device's, "cube"
	// for the Cube's own (its configuration, connection, rooms,
	// pairing), "system" for the server's own jobs, "config" for a change
	// of the configuration (settle gives each kind its own).
	Source string `json:"source,omitempty"`
	// Level is how much the event matters: debug, info, warn or error,
	// as the server's text log names them.
	Level string `json:"level,omitempty"`
	// Error is what failed, in the server's English words; Code and
	// Params its code and params where it has them (failed, AP
	// ErrorCodes), which the page says in its language. An event kept
	// before it had a code keeps its text alone.
	Error  string         `json:"error,omitempty"`
	Code   string         `json:"code,omitempty"`
	Params map[string]any `json:"params,omitempty"`
	State  interface{}    `json:"state,omitempty"`
	// Changes says, for a "state" event, which values differ from the
	// device's previous state event and how; absent on the first one.
	// For a "config" event, which values of the configuration differ
	// from the one held before (logdiff.go).
	Changes map[string]view.Change `json:"changes,omitempty"`
	// ListChanges says, for a "metadata" event, what differs in the room
	// and device list.
	ListChanges []listChange `json:"list_changes,omitempty"`
	// Summary is what a line holds, in short, where it says no
	// differences: a hello's budget, a list's rooms and devices, a
	// configuration's main values, a connection's devices, rooms,
	// firmware, budget, cause and down_for_s.
	Summary map[string]any `json:"summary,omitempty"`
	// Missed marks the differences a greeting found: what changed while
	// the Cube was disconnected, or the server down.
	Missed bool `json:"while_disconnected,omitempty"`
	// Paired is the device that joined, for a "paired" event.
	Paired *cube.NewDevice `json:"paired,omitempty"`
	// Cube is the Cube discovery found, for a "cube_found" event.
	Cube *foundCube `json:"cube,omitempty"`
	// Restore is the progress of a restore, for the "restore_step" and
	// "restore_done" events.
	Restore *restoreProgress `json:"restore,omitempty"`
	// Notification is what a user is told, for a "notification" event,
	// which only that user's streams get (push_api.go).
	Notification *notify.Notification `json:"notification,omitempty"`
	Time         time.Time            `json:"time"`
	// ID is the event's place in the log, for GET …/log's paging: its
	// row in the store, or its number in the ring (logRing); the
	// stream's events have none.
	ID int64 `json:"id,omitempty"`
	// By is who started what the event says, as the users table names
	// them now; absent for the Cube, the server's own jobs and a server
	// without users (the bootstrap token is a key of the first owner).
	By *eventUser `json:"by,omitempty"`
	// UserLost marks a line whose user a restore removed while the line
	// waited to be written: it was started by a user who is not named
	// (store.insertEvents; AP Apartments v1.5, D68-B).
	UserLost bool `json:"user_lost,omitempty"`
	// EffectiveUser is the user whose rights it was started with, and
	// RealUser who started it: the same user but for a call through an
	// integration for its user linked to a Massimo user, which the
	// effective user then is. Each carries its integration and its
	// chain (display); RealUser's says ", as <the effective user>" where
	// the two differ (names.go).
	EffectiveUser *eventUser `json:"effective_user,omitempty"`
	RealUser      *eventUser `json:"real_user,omitempty"`
	// Changed says, for a "config" event of a thermostat or a virtual
	// wall thermostat, what of its configuration changed: program, temps
	// (the presets, boost and valve settings) or settings (a virtual
	// wall thermostat's own); Etag is the programme's new tag where it
	// changed (etag.go).
	Changed []string `json:"changed,omitempty"`
	Etag    string   `json:"etag,omitempty"`
	// Command is the command the event belongs to (its attempt, a
	// discard and a retry, its outcome), GET /api/v1/commands/{id}; 0
	// for none, and once the command is pruned.
	Command int64 `json:"command,omitempty"`
	// SetBy says who or what changed a setpoint, on the event of a setpoint
	// change (setby.go): "user", "proxy" or "server" for a request,
	// "end", "window", "program", "linked", "device" or "unseen" for what nobody
	// sent; absent for any other. It names nobody: By does.
	SetBy string `json:"set_by,omitempty"`
	// CubeSerial is the S/N of the Cube whose event it is, in a page of
	// every Cube's log (GET /api/v1/log) and on the stream of all Cubes
	// (GET /api/v1/events); absent elsewhere, for the server's own events
	// and, on that stream, for notifications.
	CubeSerial string `json:"cube_serial,omitempty"`
	// userID is By's row in the store, kept in log.effective_user_id;
	// realUserID who started it where that is another user, the
	// integration's user of a call through it (log.real_user_id).
	userID     int64
	realUserID int64
	// moved marks a row read by another room than its own: one written during
	// a device's move, which a scoped reader reads by the room the device left
	// (S3), so that what it says of the room the device went to is left out
	// (nameRule.row).
	moved bool
	// cubeRow and roomRow are the rows (cubes.id, rooms.id) of the Cube and
	// the room the line is of, 0 where it has none or nothing set them: a
	// scoped reader's linked line is held against them (partnerInRoom).
	cubeRow, roomRow int64
	// audit marks an event only a user with audit sees (the log's
	// visibility audit). A heating unit's line is stored as such, and read
	// by who sees the unit instead (unit_log.go).
	audit bool
	// unitID is the row (units.id) of the heating unit a line is of, 0 for
	// no unit's and for one whose unit's row is gone.
	unitID int64
	// room is the Cube's room number of a room's own event (a room
	// setpoint, configuration, programme, rename or repair), set where
	// the event is emitted; 0 for the Cube's own. A device's event, and
	// its change line, may carry the room it is or was in. The log's
	// room_id is set from it (remember, eventRoom)
	// (AP Apartments v1.1, Block 1).
	room uint8
	// deletion marks the change line of a room's deletion (ofDeletion).
	deletion bool
	// roomUID is the uid of the room a line of the ring is of, as the
	// runtime knew it when the line was kept (remember), for ?room=; ""
	// for none. The store's rows have room_id instead.
	roomUID string
	// needs are the capabilities a stream's caller must hold to get the
	// event: for a notification notifications, and the kind's own where
	// only its holders get it (notifyCaps); none for any other event.
	needs []string
	// server marks the server's own event (logServer), no Cube's, which
	// every Cube's ring keeps without a store.
	server bool
	// virtual marks an event of a virtual wall thermostat, wallRoom one
	// whose room has a real wall thermostat, and realWall an event of a
	// real wall thermostat in a room: the stream's view (?devices=) says
	// which of them a subscriber gets (vwt.go).
	virtual, wallRoom, realWall bool
	// inRoom is the room the event resolves to (markRoom), which an
	// apartment's stream shows it by; 0 for none, the Cube's own events.
	inRoom uint8
	// ofCube is a Cube-level notification (a Cube offline or back) of the
	// Cube whose runtime marked it, which an apartment's stream shows to
	// that Cube's subscriber where it holds a room (AP Apartments v1.5,
	// Block 11, D63-B).
	ofCube bool
	// ref is filled with the line's id once it has one, like is the line
	// this one counts more of (proxycount.go).
	ref, like *store.LogRef
	// seq is the event's number on the Cube's stream, its id there
	// (resume.go); 0 for an event the stream did not publish.
	seq uint64
	// copy is the one number of an event every Cube's runtime publishes a
	// copy of (publishCopies), 0 for a Cube's own; part names the Cube of
	// the event as a merged stream is handed it (subscriber.stamp).
	copy uint64
	part string
}

// eventUser names the user an event says started it: By with its names
// alone, EffectiveUser and RealUser with its integration and its chain
// as well (names.go).
type eventUser struct {
	Name        string `json:"name"`
	DisplayName string `json:"display_name,omitempty"`
	Integration string `json:"integration,omitempty"`
	Display     string `json:"display,omitempty"`
}

// settle gives an event the source and the level its kind has where it
// says none: the Cube's for the driver's events of no device and for
// cube_found, the system's for a restore's; warn for a lost connection,
// debug for the H line, which only a greeting brings; info for the rest.
func (ev *event) settle() {
	if ev.Source == "" {
		switch {
		case strings.HasPrefix(ev.Kind, "restore_"):
			ev.Source = "system"
		case ev.Device != "":
			ev.Source = "device"
		default:
			ev.Source = "cube"
		}
	}
	if ev.Level == "" {
		switch ev.Kind {
		case "disconnected":
			ev.Level = "warn"
		case "hello":
			ev.Level = "debug"
		default:
			ev.Level = "info"
		}
	}
}

// logSize is how many events the ring keeps for GET …/log, the log of a
// Cube without a row in the store (log.go).
const logSize = 500

// remember keeps an event for the log: in the store for a Cube with a
// row there, else in the runtime's ring, with the ring's next id. It
// never waits for the store.
func (rt *runtime) remember(ev event) {
	if id := rt.storeID.Load(); id != 0 && rt.store != nil {
		se := storedEvent(id, ev)
		// The room as the log has it (eventRoom), and a device's life, from
		// the cache the pump keeps (devices.go), whose room holds where it
		// says one.
		room := rt.eventRoom(ev)
		se.RoomID = rt.roomRowID(room, rt.ofDeletion(ev, room))
		if ev.Device != "" {
			if d, ok := rt.deviceOf(ev.Device); ok {
				se.DeviceID = d.ID
				if d.RoomID != 0 {
					se.RoomID = d.RoomID
				}
			}
		}
		rt.store.AddEvent(se)
		return
	}
	room := rt.eventRoom(ev)
	ev.roomUID = rt.roomUID(room, rt.ofDeletion(ev, room))
	rt.ring.mu.Lock()
	defer rt.ring.mu.Unlock()
	rt.keepLocked(ev)
}

// keepLocked puts an event into the runtime's ring with the ring's next
// id, the oldest leaving it past logSize; under rt.ring.mu, the id and
// the append together (logRing).
func (rt *runtime) keepLocked(ev event) {
	ev.ID = rt.ring.take()
	if ev.ref != nil {
		ev.ref.Set(ev.ID)
	}
	if id := ev.like.ID(); id != 0 {
		ev.Summary = maps.Clone(ev.Summary)
		ev.Summary["like"] = id
	}
	rt.events = append(rt.events, ev)
	if len(rt.events) > logSize {
		rt.events = rt.events[len(rt.events)-logSize:]
	}
}

// emit sends an event to the Cube's stream subscribers and remembers it
// for the log, settled, after the counted proxy lines it settles or is
// settled by, and the counted commands it settles.
func (rt *runtime) emit(ev event) {
	ev.settle()
	rt.proxyLines.before(ev.Kind)
	if canSettle(settleRules["command"], &ev) {
		rt.commandLines.ended(ev)
	}
	rt.write(ev)
}

// write is emit's writing alone, for a settled event.
func (rt *runtime) write(ev event) {
	rt.line(ev)
	rt.remember(ev)
	rt.send(ev)
}

// send hands an event to the Cube's stream subscribers.
func (rt *runtime) send(ev event) {
	rt.publish(ev, 0)
}

// sendUser hands an event to the Cube's stream subscribers that are the
// user's: a notification is for its user alone.
func (rt *runtime) sendUser(userID int64, ev event) {
	rt.publish(ev, userID)
}

// logServer keeps an event of the server's, no Cube's: once in the
// store, with no Cube (cube_id NULL), which every Cube's log shows, and
// on every Cube's stream; a Cube without a row in the store keeps it in
// its ring, its log being the ring's, with an id of each ring's own,
// taken under one hold of the lock.
func (s *Server) logServer(ev event) { s.keepServer(ev, true) }

// publishServer is logServer without the store's row, for a line the store
// already has, written in the transaction of what it tells
// (invalidate_api.go).
func (s *Server) publishServer(ev event) { s.keepServer(ev, false) }

// keepServer is logServer's work, the store's row where store says so.
func (s *Server) keepServer(ev event, keep bool) {
	ev.settle()
	ev.server = true
	s.nameUser(context.Background(), &ev)
	eventLine(s.opts.Logger, "", ev)
	if st := s.opts.Store; st != nil && keep {
		st.AddEvent(storedEvent(0, ev))
	}
	rts := s.runtimes()
	s.ring.mu.Lock()
	for _, rt := range rts {
		if rt.storeID.Load() == 0 || rt.store == nil {
			rt.keepLocked(ev)
		}
	}
	s.ring.mu.Unlock()
	s.publishCopies(rts, ev, 0)
}

// nameUser sets an event's By, EffectiveUser and RealUser from its
// users, as the store names them now; a removed user keeps the names it
// had.
func (s *Server) nameUser(ctx context.Context, ev *event) {
	if ev.userID == 0 || s.opts.Store == nil {
		return
	}
	nameUsers(ctx, s.opts.Store.Namer(), ev)
}

// nameUsers names an event's users with n.
func nameUsers(ctx context.Context, n *store.Namer, ev *event) {
	ev.EffectiveUser, ev.RealUser = rowUsers(ctx, n, ev.userID, ev.realUserID)
	if e := ev.EffectiveUser; e != nil {
		ev.By = &eventUser{Name: e.Name, DisplayName: e.DisplayName}
	}
}

// partLog is the logger of a part the server starts: its source, and,
// where it serves the Cube of rt, that Cube's serial, read on each line,
// so that a Cube whose serial is learned after the part started, one
// given by its address alone (the plain MASSIMO_CUBE_ADDRESS's, -addr's
// without -sn), has it on every line from then on.
func (s *Server) partLog(source string, rt *runtime) *slog.Logger {
	l := s.opts.Logger.With("source", source)
	if rt == nil {
		return l
	}
	return slogx.WithFunc(l, "cube", rt.cubeSerial)
}

// New creates a server; Run starts the Cube connections.
func New(opts Options) *Server {
	if opts.resetPause == nil {
		opts.resetPause = resetPause
	}
	if opts.Logger == nil {
		opts.Logger = slog.Default()
	}
	if opts.PollInterval == 0 {
		opts.PollInterval = DefaultPollInterval
	}
	// The server's own lines are source server; the parts it starts get
	// the logger with their own (cube, queue, proxy, push).
	s := &Server{opts: opts, log: opts.Logger.With("source", "server"), started: time.Now(), cubes: map[string]*runtime{}, token: opts.Token,
		limiter: newLimiter(opts, opts.Logger.With("source", "server")), authLockout: opts.AuthLockout, tickets: newTicketStore(nil),
		found: map[string]*foundCube{}, discWake: make(chan struct{}, 1), backfillWake: make(chan struct{}, 1),
		proofs: requestLimit{burst: proofBurst, window: proofWindow}, handoverRefusals: plainRefusals{every: handoverLogEvery},
		mailDeadline: mailTestDeadline, mailSendContext: context.WithTimeout, mailTests: requestLimit{burst: mailTestBurst, window: mailTestWindow},
		outbox:         mailState{wake: make(chan struct{}, 1)},
		linkByAddress:  requestLimit{burst: linkPerAddress, window: linkWindow},
		linkRegisters:  requestLimit{burst: linkRegisterPerAddress, window: linkWindow},
		linkAll:        requestLimit{burst: linkOverall, window: linkWindow},
		resetByAddress: requestLimit{burst: resetsPerHour, window: time.Hour},
		resetByAccount: requestLimit{burst: resetsPerHour, window: time.Hour},
		resetSlots:     make(chan struct{}, resetJobs),
		verifyHour:     requestLimit{burst: verifyPerHour, window: time.Hour},
		verifyDay:      requestLimit{burst: verifyPerDay, window: 24 * time.Hour}}
	s.unitCmds.started = s.clock().Now() // no source is connected from now (units_commands.go)
	if opts.Store != nil {
		s.setAlertSettler(opts.Store)
	}
	s.proxyCerts = certs.NewProxyCerts(opts.ProxyCerts, opts.Logger.With("source", "server"))
	s.ring.next = ringSeed(s.started)
	if s.authLockout <= 0 {
		s.authLockout = DefaultAuthLockout
	}
	s.streamKeepAlive.Store(int64(30 * time.Second))
	s.pushSlots = make(chan struct{}, maxDeliveries)
	s.sb = newServerBackups()
	s.reboot.allowed = opts.Reboot.Allowed
	s.SetStaleAfter(opts.StaleAfter)
	s.SetStaleAfterWall(opts.StaleAfterWall)
	s.SetWindowLimits(0, 0)
	s.SetClockLimits(0, 0)
	if opts.Store != nil {
		s.loadWindowLimits(context.Background())
		s.loadClockLimits(context.Background())
		if !opts.Store.ReadOnly() {
			removeNewBoxLeft(opts.Store.Dir(), s.log) // a new box's window ended with the server before (newbox.go)
		}
	}
	s.loadFound()
	if opts.Store != nil {
		s.notify = s.newNotify()
		s.webPush = s.newWebPush()
		s.refusals = newRefusalAudit(s.writeRefusal)
		s.codeRefusals = newRefusalAudit(s.writeRefusal)
		s.linkRefusals = newRefusalAudit(s.writeRefusal)
		// MASSIMO_API_TOKEN becomes the owner's key, or follows the file (docs/store.md section 6);
		// an owner made from it is told what the open server left (AP AccessEnds, D14).
		if res, err := opts.Store.Bootstrap(context.Background(), opts.Token); err != nil {
			s.log.Error("store: bootstrap failed", "error", err)
		} else if res.OwnerCreated {
			s.tellOpenSetup(context.Background(), store.BootstrapUser, store.RoleOwner)
		}
		// A store that already has a way in is latched at the start, so a
		// password removed later does not make the next one free (AP KeyLife, D36-A).
		if _, err := opts.Store.WayInEver(context.Background()); err != nil {
			s.log.Error("store: way in not read", "error", err)
		}
		s.DropKeepOpen(context.Background())
		s.warnIntegrationUsersOnly(context.Background())
		s.endUnitCommandsOfTheStop(context.Background())
		if n, err := opts.Store.DropUnfinished(context.Background(), codeServerRestarted.format, codeServerRestarted.name); err != nil {
			s.log.Error("store: unfinished commands not dropped", "error", err)
		} else if n > 0 {
			s.log.Info("unfinished commands dropped", "count", n)
		}
	}
	for _, c := range opts.Cubes {
		if err := s.register(s.newRuntime(c, c.Addr)); err != nil {
			s.log.Error("cube not served", "serial", c.Serial, "addr", c.Addr, "error", err)
		}
	}
	s.routes()
	return s
}

// Run connects every Cube and blocks until ctx ends. Cubes added
// through the API while it runs are started the same way (runtimes.go).
// Their runtimes run on a context of their own, which ends after ctx:
// the stop first takes the automatic backup of each Cube whose change
// is pending, within a few seconds (backupsAtStop).
func (s *Server) Run(ctx context.Context) error {
	cubesCtx, stopCubes := context.WithCancel(context.WithoutCancel(ctx))
	defer stopCubes()
	s.mu.Lock()
	s.ctx, s.cubesCtx = ctx, cubesCtx
	s.mu.Unlock()
	// The log's writer (log.go), before the Cubes connect, on a context
	// of its own: it ends once the server's goroutines have, so that what
	// they emit as they stop is written, and Run waits for it. It is
	// registered when StartEvents returns, so that a read of the log
	// (storedLog) waits for it from here on; and what was queued before
	// Run, by a seed or by New, is written before the listeners and the
	// Cubes start, so that a watch that reads the log once, at a Cube's
	// first greeting, or reads the store without a flush, finds it there.
	var writerDone <-chan struct{}
	stopWriter := func() {}
	if st := s.opts.Store; st != nil {
		wctx, cancel := context.WithCancel(context.WithoutCancel(ctx))
		stopWriter = cancel
		writerDone = st.StartEvents(wctx)
		s.wg.Add(1)
		go func() { defer s.wg.Done(); s.pruneBackupsDaily(ctx, st) }()
		s.wg.Add(1)
		go func() { defer s.wg.Done(); s.backfillAlerts(ctx, st) }()
		if err := st.FlushEvents(ctx); err != nil && ctx.Err() == nil {
			s.log.Warn("the log's events queued before the start not written", "error", err)
		}
	} else {
		none := make(chan struct{})
		close(none)
		writerDone = none
	}
	s.logStarted(ctx)
	// The listeners before the Cubes' connections: a runtime that has not
	// connected is removed by nothing but the API, so the pump finds the
	// listeners of a runtime it removes among s.proxies and stops them,
	// where a listener started after the removal would fail its lookup.
	s.loadProxySwitch(ctx)
	// Before a listener starts: one started while the mode is on would
	// let a client in.
	seen := s.startMaintenance(ctx)
	for _, pl := range s.opts.Proxy {
		if pl.Discovery && (s.opts.ProxyFixed || !s.proxyDisabled.Load()) {
			s.ensureResponder()
			break
		}
	}
	for _, pl := range s.opts.Proxy {
		s.startProxy(pl)
	}
	s.proxyAlert(ctx, proxyAlertStart) // the shared-LAN alert, if not told before (proxy_alert.go)
	for _, rt := range s.runtimes() {
		s.startRuntime(rt)
	}
	s.wg.Add(1)
	go func() { defer s.wg.Done(); s.discoveryLoop(ctx) }()
	if s.proxyCerts != nil {
		s.wg.Add(1)
		go func() { defer s.wg.Done(); s.proxyCerts.Watch(ctx, cmp.Or(s.opts.proxyCertsEvery, proxyCertsRead)) }()
	}
	if s.opts.FindIntegrations != nil {
		s.wg.Add(1)
		go func() { defer s.wg.Done(); s.integrationsLoop(ctx) }()
	}
	if s.notify != nil {
		s.wg.Add(1)
		go func() { defer s.wg.Done(); s.notify.Run(ctx) }()
	}
	if s.opts.Store != nil {
		s.wg.Add(1)
		go func() { defer s.wg.Done(); s.maintenanceLoop(ctx, seen) }()
		s.wg.Add(1)
		go func() { defer s.wg.Done(); s.updateLoop(ctx) }()
		s.wg.Add(1)
		go func() { defer s.wg.Done(); s.proxyAlertLoop(ctx) }()
		s.wg.Add(1)
		go func() { defer s.wg.Done(); s.serverBackupLoop(ctx) }()
		if !s.opts.Store.ReadOnly() {
			s.wg.Add(1)
			go func() { defer s.wg.Done(); s.sendLastPush(ctx) }()
			s.wg.Add(1)
			go func() { defer s.wg.Done(); s.mailOutboxLoop(ctx) }()
		}
	}
	<-ctx.Done()
	s.logStopping() // before the writer stops, which writes it
	// The Cubes are still connected: a change pending gets its backup
	// before they close, and before serve closes the store.
	if !s.opts.noStopBackups {
		s.backupsAtStop(cubesCtx)
	}
	stopCubes()
	s.unitCmds.close()
	s.unitBound.close()
	// Once ctx is done nothing new is tracked (track); taking the lock
	// waits for a track that saw ctx alive, so Wait cannot race an Add.
	s.mu.Lock()
	s.mu.Unlock()
	s.wg.Wait()
	// The proxy's pending counts, those of the lines that came by now. The
	// clients' connections are not waited for: the line of one closed by
	// this stop may come later, is then not counted, and is written only
	// while the store's writer still runs.
	for _, rt := range s.runtimes() {
		rt.proxyLines.close()
	}
	s.steps.flush(5 * time.Second) // the drained commands' steps, before the store closes
	for _, rt := range s.runtimes() {
		rt.commandLines.close() // after the drained steps, which it counts
	}
	s.refusals.close()
	s.codeRefusals.close()
	s.linkRefusals.close()
	stopWriter()
	<-writerDone
	return ctx.Err()
}

// refresh reconnects to the Cube every RefreshInterval, through the
// queue at low priority so that no command is cut off and user commands
// go first. The new greeting replaces the snapshot.
func (s *Server) refresh(ctx context.Context, rt *runtime) {
	t := time.NewTicker(s.opts.RefreshInterval)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
		res := rt.queue.Enqueue(engine.Command{Key: "refresh", Priority: engine.PriorityLow, Reconnect: true}).Wait(ctx)
		if res.Err != nil && ctx.Err() == nil {
			s.log.Warn("periodic refresh failed", "cube", rt.cubeSerial(), "error", res.Err)
			continue
		}
		s.log.Info("snapshot refreshed", "cube", rt.cubeSerial())
	}
}

// cubeSerial is the Cube's serial, "" while a Cube served by its
// address has not reported it.
func (rt *runtime) cubeSerial() string {
	rt.serialMu.Lock()
	defer rt.serialMu.Unlock()
	return rt.serial
}

// learnSerial sets the serial the Cube reported, and reports whether
// the runtime did not know it yet.
func (rt *runtime) learnSerial(sn string) bool {
	rt.serialMu.Lock()
	defer rt.serialMu.Unlock()
	if rt.serial != "" || sn == "" {
		return false
	}
	rt.serial = sn
	return true
}

// writer sends commands to the runtime's Cube and keeps its snapshot in
// step.
func (rt *runtime) writer() cubeio.Writer { return cubeio.Writer{Client: rt.client, Queue: rt.queue} }

// hidden is the set of devices left out of every view: the configured
// hidden list plus the devices the Cube places in room 255.
func (rt *runtime) hidden() view.Hidden {
	return view.NewHidden(rt.config().Hidden, rt.client.Snapshot().Metadata(), rt.showHidden)
}

// proxyRuntime picks the Cube a proxy listener serves: by its serial,
// by its address (CubeAddr), or the single Cube. The listener keeps the
// runtime, and serves it under the serial it reports from then on.
func (s *Server) proxyRuntime(pl ProxyListener) (*runtime, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if pl.Serial == "" && pl.CubeAddr != "" {
		if rt, ok := s.cubes[strings.ToLower(pl.CubeAddr)]; ok {
			return rt, nil
		}
		return nil, fmt.Errorf("no cube at %s configured", pl.CubeAddr)
	}
	if pl.Serial == "" {
		if len(s.order) != 1 {
			return nil, fmt.Errorf("several cubes configured, name one as <serial>=%s", pl.Addr)
		}
		return s.cubes[s.order[0]], nil
	}
	if rt, ok := s.cubes[strings.ToLower(pl.Serial)]; ok {
		return rt, nil
	}
	return nil, fmt.Errorf("no cube %s configured", pl.Serial)
}

// pump forwards client events to the SSE subscribers and learns the
// serial once the Cube is connected.
func (s *Server) pump(ctx context.Context, rt *runtime) {
	defer rt.errWatch.stop()
	s.rebuildBattery(ctx, rt) // before the first state, so that the replay comes first
	// seq is the event in hand's Seq, stored in rt.pumped at the end of
	// each turn, once its handling is over: a hidden device's continue
	// included.
	var seq uint64
	// greeting says the states that come are a greeting's, from its hello
	// or a loss to its connected event: a change in them may be older
	// than their time (device_clock.go).
	greeting := true
	for ; ; rt.pumped.Store(seq) {
		select {
		case <-ctx.Done():
			return
		case e := <-rt.client.Events():
			seq = e.Seq()
			if e.Kind == cubelan.EventHello && e.Greeting || e.Kind == cubelan.EventDisconnected {
				greeting = true
			}
			if e.Kind == cubelan.EventHello && e.Greeting && rt.rebooted.Swap(false) {
				rt.unwatched(s.now()) // the restart a user asked for (setby.go)
			}
			if e.Kind == cubelan.EventConnected {
				if h := rt.client.Snapshot().Hello(); h != nil && rt.learnSerial(h.Serial) {
					s.cubesChanged.nudge()
					key := strings.ToLower(h.Serial)
					s.mu.Lock()
					other, taken := s.cubes[key]
					if !taken {
						s.cubes[key] = rt
					}
					s.mu.Unlock()
					if taken && other != rt {
						// Another runtime serves the serial, one of the
						// store's or one added by serial meanwhile: two
						// clients would compete for a one-client Cube, so
						// this one stops, as register refuses a second
						// runtime for a serial. The plain lines are the
						// other's Cube's from now on.
						if rt.config().SeedFromFile {
							s.log.Warn(PlainServedNote, "serial", h.Serial, "addr", rt.client.Address(), "row_addr", other.config().Addr)
							go s.plainServedAlready(rt)
							return
						}
						s.log.Error("cube served twice: its serial is served already, the connection by address stops", "serial", h.Serial, "addr", rt.client.Address())
						go s.removeCube(rt)
						return
					}
					s.seedLearned(ctx, rt)
				}
				_ = s.learnStoreID(ctx, rt)        // tried again at the next connection, and before a room is made (roomsInStep)
				_, _ = s.loadRun(rt)               // a run a start before this one left live
				s.seedErrorWatch(ctx, rt, s.now()) // where the greeting's states could not
			}
			switch e.Kind {
			case cubelan.EventConnected, cubelan.EventMetadata, cubelan.EventConfig, cubelan.EventPaired, cubelan.EventForgotten:
				rt.bk.touch() // the configuration may have changed (backups.go)
			}
			switch e.Kind {
			case cubelan.EventDisconnected:
				rt.unwatched(s.now()) // what changes until the next state is not seen (setby.go)
			case cubelan.EventConnected:
				rt.knownTried = time.Time{} // a failed read is tried again
				s.readKnown(ctx, rt)
				rt.watched(s.now())
			}
			if e.Kind == cubelan.EventDisconnected && s.searchLost(rt) {
				s.wakeDiscovery() // it may have taken another address (discovery.go)
			}
			if e.Kind == cubelan.EventConnected || e.Kind == cubelan.EventMetadata {
				s.syncRooms(ctx, rt)   // the rooms' uids (vwt.go)
				s.syncDevices(ctx, rt) // the devices' lives (devices.go)
			}
			if e.Device != 0 && rt.hidden()[e.Device] {
				rt.unwatchedDevice(e.Device)
				continue
			}
			ev := event{Kind: e.Kind.String(), Time: s.now()}
			var batteryChanges []battery.Change
			switch e.Kind {
			case cubelan.EventDisconnected:
				// Time the server does not see the Cube does not count
				// for the battery levels, a held connection's included
				// (AP BatteryReplay v1.0, Block 3).
				batteryChanges = rt.battery.Pause(ev.Time)
			case cubelan.EventConnected:
				rt.battery.Resume(ev.Time)
			}
			var wallBack, clockBack *event
			clocked := false      // the state gave an offset of the device's clock (device_clock.go)
			var confirmed []event // writes the state shows after their deadline (confirm.go)
			if e.Device != 0 {
				ev.Device = e.Device.String()
				snap := rt.client.Snapshot()
				ev.Source, ev.Serial = "device", snap.Serial(e.Device)
				ev.realWall = realWall(snap, e.Device)
				if c := snap.Config(e.Device); c != nil && c.Type == cube.DeviceCube {
					ev.Source = "cube"
					if sn := rt.cubeSerial(); sn != "" {
						ev.Serial = sn
					}
				}
				if g := e.Gone; g != nil {
					// The snapshot has dropped the device: its view is what
					// the snapshot knew of it.
					ev.Serial = g.Serial
					ev.State = view.Device{RFAddress: ev.Device, Type: g.Type, Name: g.Name, RoomID: g.RoomID, Serial: g.Serial}
					ev.room = g.RoomID
				}
				if e.Kind == cubelan.EventConfig {
					confirmed = s.checkConfig(rt, e.Device, false).events // confirm_config.go
					rt.seenLate(e.Device)                                 // followup.go
				}
				if _, ok := rt.client.Snapshot().State(e.Device); ok {
					dv := view.DeviceOf(rt.client.Snapshot(), e.Device, s.staleness())
					rt.setUID(&dv)
					dv.SetWindow(s.windowLimits())
					if r, ok := batteryReport(dv); ok && e.Kind == cubelan.EventState {
						batteryChanges = rt.battery.Report(ev.Device, ev.Time, r)
					}
					if e.Kind == cubelan.EventState {
						wallBack = rt.wallReset(dv, ev.Time)
						confirmed = s.confirmState(rt, e.Device)
						clocked = s.clockState(rt, dv, ev.Time, greeting)
					}
					rt.setBattery(&dv)
					s.setClock(rt, &dv)
					rt.setConfirmation(&dv)
					rt.setMismatches(&dv)
					ev.State = dv
					if clocked {
						clockBack = s.clockEvent(rt, dv, ev.Time)
					}
					if e.Kind == cubelan.EventState {
						if prev, had := rt.last[e.Device]; had {
							ev.Changes = view.Changes(prev, dv.State)
						}
						rt.last[e.Device] = dv.State
						ev.Command = rt.sentTo.take(e.Device)
						s.autoReset(ctx, rt, e.Device, dv, ev.Changes)
						s.watchErrors(ctx, rt, e.Device, e.Entry)
					}
				}
			}
			if e.Err != nil {
				ev.setFailure(e.Err)
			}
			if e.Kind == cubelan.EventForgotten {
				delete(rt.last, e.Device)
				delete(rt.walls, e.Device)
				delete(rt.known, e.Device)
				rt.battery.Forget(e.Device.String())
				rt.forgetClock(e.Device.String())
				rt.follow.forget(e.Device)
				rt.confirms.forget(e.Device)
				rt.errWatch.forget(e.Device)
				rt.asked.forget(e.Device)
			}
			if e.Kind == cubelan.EventPaired {
				// The metadata does not change by pairing; the device's C
				// line puts it into the device list, as unlisted.
				ev.Paired = e.New
				go rt.writer().Reread(ctx, e.Device)
			}
			if e.Kind == cubelan.EventConfig && e.Device != 0 {
				ev.Changed, ev.Etag = rt.configChanged(e.Device)
			}
			after := s.detail(ctx, rt, e, &ev)
			ev.settle()
			// Who changed the setpoint, around the event's line: its command
			// goes on the line, the names and the proxy's address stay out of
			// the server's log. It makes the changes of a row after a time
			// without a state those from the last known one, so it comes after
			// what reads the changes of the report itself (autoReset).
			source, explained := s.setpointSource(ctx, rt, e, &ev)
			if explained {
				ev.Command = source.commandID
			}
			rt.proxyLines.before(ev.Kind)
			rt.line(ev)
			if explained {
				s.setBy(ctx, source, &ev)
			}
			rt.remember(ev)
			s.notifyEvent(rt, ev)
			rt.subsMu.Lock()
			rt.publishLocked(ev, 0)
			rt.subsMu.Unlock()
			for _, a := range after {
				rt.emit(a)
			}
			s.emitBattery(rt, batteryChanges)
			if wallBack != nil {
				rt.emit(*wallBack)
			}
			if clockBack != nil {
				rt.emit(*clockBack)
			}
			for _, c := range confirmed {
				rt.emit(c)
			}
			switch e.Kind {
			case cubelan.EventState, cubelan.EventMetadata, cubelan.EventConnected, cubelan.EventConfig, cubelan.EventForgotten:
				s.publishVWTs(rt, ev.Command)
			}
			if e.Kind == cubelan.EventConfig && len(ev.Changed) > 0 {
				s.publishVirtualConfig(rt, e.Device, ev.Changed, ev.Etag)
			}
			if e.Kind == cubelan.EventConnected {
				s.slotsGreeting(ctx, rt) // the greeting's free slots (slots.go)
				s.clockGreeting(ctx, rt) // the greeting's clock (cube_clock.go)
				s.noteCubeZone(ctx, rt)  // the greeting's time-zone rules (timezone.go)
				s.rebuildClocks(ctx, rt) // the devices' clocks, once (device_clock.go)
				greeting = false
			}
			_, reported := ev.Changes["reported"] // the Cube gained or lost the device's state
			switch {
			case e.Kind == cubelan.EventConnected,
				!e.Greeting && (e.Kind == cubelan.EventConfig || e.Kind == cubelan.EventMetadata || e.Kind == cubelan.EventForgotten),
				!e.Greeting && e.Kind == cubelan.EventState && reported: // a member judged again, or no longer (congruence.go)
				s.checkMismatches(ctx, rt) // the C lines against the metadata (congruence.go)
			}
		}
	}
}

// detail says what a hello, metadata, config or connected event holds
// (logdiff.go). A greeting's own lines go to the log at debug with their
// summaries, and what they found changed against the reference is held
// until the connected line, which returns it, to follow at info. Outside
// a greeting, a line with differences says them at info, one without is
// at debug, and a device's first configuration says its summary.
func (s *Server) detail(ctx context.Context, rt *runtime, e cubelan.Event, ev *event) []event {
	snap := rt.client.Snapshot()
	hidden := rt.hidden()
	switch e.Kind {
	case cubelan.EventHello:
		ev.Summary = helloSummary(snap.Hello())
		if e.Greeting {
			ev.Level = "debug"
		}
	case cubelan.EventMetadata:
		ref := s.logReference(ctx, rt)
		md := snap.Metadata()
		changes := listChanges(ref.meta, md, hidden)
		if md != nil {
			ref.meta = md
		}
		var one listChange
		if len(changes) > 0 && sameDevice(changes) {
			one = changes[0]
		}
		switch {
		case e.Greeting:
			ev.Level, ev.Summary = "debug", listSummary(md, hidden)
			if len(changes) > 0 {
				ref.held = append(ref.held, event{Kind: "metadata", Source: "cube", Device: one.Device, Serial: one.Serial,
					ListChanges: changes, Missed: true, Time: ev.Time, room: metadataRoom(changes)})
			}
		case len(changes) > 0:
			ev.ListChanges, ev.Device, ev.Serial = changes, one.Device, one.Serial
			ev.room = metadataRoom(changes)
		default:
			ev.Level, ev.Summary = "debug", listSummary(md, hidden)
		}
	case cubelan.EventConfig:
		ref := s.logReference(ctx, rt)
		cfg := snap.Config(e.Device)
		prev := ref.configs[e.Device]
		if cfg != nil {
			ref.configs[e.Device] = cfg
		}
		changes := configChanges(prev, cfg)
		switch {
		case e.Greeting:
			ev.Level, ev.Summary = "debug", configSummary(cfg)
			if len(changes) > 0 {
				ref.held = append(ref.held, event{Kind: "config", Source: ev.Source, Device: ev.Device, Serial: ev.Serial, Changes: changes, Missed: true, Time: ev.Time})
			}
		case prev == nil:
			ev.Summary = configSummary(cfg)
		case len(changes) > 0:
			ev.Changes = changes
		default:
			ev.Level, ev.Summary = "debug", configSummary(cfg)
		}
	case cubelan.EventDisconnected:
		if !e.HeldUntil.IsZero() {
			// The connection is held open (cubelan, hold.go).
			ev.Summary = map[string]any{"held_until": e.HeldUntil.Format(time.RFC3339)}
		}
	case cubelan.EventConnected:
		ref := s.logReference(ctx, rt)
		ev.Summary = connectedSummary(snap, hidden, e)
		if e.Cause == cubelan.CauseReconnect {
			ev.Level = "debug"
		}
		held := ref.held
		ref.held = nil
		return held
	}
	return nil
}

// sameDevice reports whether every change of a list concerns one device.
func sameDevice(changes []listChange) bool {
	for _, c := range changes {
		if c.Device == "" || c.Device != changes[0].Device {
			return false
		}
	}
	return true
}

// metadataRoom is the room of a metadata change that concerns one room
// alone (a room added, renamed or deleted), for the log's room_id of a
// room's own event (AP Apartments v1.1, Block 1); 0 for a device's or
// for several rooms'.
func metadataRoom(changes []listChange) uint8 {
	if len(changes) != 1 || changes[0].Device != "" {
		return 0
	}
	return changes[0].Room
}

// changedNames lists the names of the changed values, sorted.
func changedNames(c map[string]view.Change) string {
	names := make([]string, 0, len(c))
	for k := range c {
		names = append(names, k)
	}
	sort.Strings(names)
	return strings.Join(names, ",")
}

// stateAttrs builds the log attributes of a device state change: the
// device, then whatever the device reported.
func stateAttrs(serial string, d view.Device) []any {
	attrs := []any{"cube", serial, "device", d.RFAddress, "name", d.Name}
	if d.State == nil {
		return append(attrs, "reported", false)
	}
	st := d.State
	if d.Type.IsThermostat() {
		attrs = append(attrs, "mode", st.Mode.String())
	}
	if st.Setpoint != nil {
		attrs = append(attrs, "setpoint", *st.Setpoint)
	}
	if st.ActualTemp != nil {
		attrs = append(attrs, "actual", *st.ActualTemp)
	}
	if st.ValvePct != nil {
		attrs = append(attrs, "valve_pct", *st.ValvePct)
	}
	if st.WindowOpen != nil {
		attrs = append(attrs, "window_open", *st.WindowOpen)
	}
	if st.Until != nil {
		attrs = append(attrs, "until", st.Until.String())
	}
	if st.BatteryLow {
		attrs = append(attrs, "battery_low", true)
	}
	if st.Error {
		attrs = append(attrs, "error", true)
	}
	if st.FailedRadiogram != nil {
		attrs = append(attrs, "failed_radiogram", st.FailedRadiogram.String())
	}
	if st.LinkError {
		attrs = append(attrs, "link_error", true)
	}
	if st.PanelLocked {
		attrs = append(attrs, "locked", true)
	}
	return attrs
}

// SetStaleAfter sets the stale threshold of radiator thermostats in the
// device views; 0 or less goes back to view.StaleAfter.
func (s *Server) SetStaleAfter(d time.Duration) {
	if d <= 0 {
		d = view.StaleAfter
	}
	s.staleAfter.Store(int64(d))
}

// StaleAfter returns the radiator thermostats' stale threshold in effect.
func (s *Server) StaleAfter() time.Duration { return time.Duration(s.staleAfter.Load()) }

// SetStaleAfterWall sets the stale threshold of wall thermostats in the
// device views; 0 or less goes back to view.StaleAfterWall.
func (s *Server) SetStaleAfterWall(d time.Duration) {
	if d <= 0 {
		d = view.StaleAfterWall
	}
	s.staleAfterWall.Store(int64(d))
}

// StaleAfterWall returns the wall thermostats' stale threshold in effect.
func (s *Server) StaleAfterWall() time.Duration { return time.Duration(s.staleAfterWall.Load()) }

// staleness is the stale thresholds in effect, for the device views.
func (s *Server) staleness() view.Staleness {
	return view.Staleness{Radiator: s.StaleAfter(), Wall: s.StaleAfterWall()}
}

// SetWindowLimits sets how long a window may stay open before it counts
// as open too long, a warning, then an alert; 0 or less goes back to
// view.WindowWarnAfter and view.WindowAlertAfter.
func (s *Server) SetWindowLimits(warn, alert time.Duration) {
	if warn <= 0 {
		warn = view.WindowWarnAfter
	}
	if alert <= 0 {
		alert = view.WindowAlertAfter
	}
	s.windowWarn.Store(int64(warn))
	s.windowAlert.Store(int64(alert))
}

// windowLimits are the two limits in effect.
func (s *Server) windowLimits() (warn, alert time.Duration) {
	return time.Duration(s.windowWarn.Load()), time.Duration(s.windowAlert.Load())
}

// loadWindowLimits takes the two limits from the store's settings.
func (s *Server) loadWindowLimits(ctx context.Context) {
	var lim [2]time.Duration
	for i, key := range []string{store.WindowWarnKey, store.WindowAlertKey} {
		v, ok, err := s.opts.Store.SettingDuration(ctx, key)
		if err != nil {
			s.log.Warn("setting ignored", "key", key, "error", err)
		} else if ok {
			lim[i] = v
		}
	}
	s.SetWindowLimits(lim[0], lim[1])
}

// withWindow gives each device of a list its window's times (view.Device
// SetWindow), by the limits in effect.
func (s *Server) withWindow(devs []view.Device) []view.Device {
	warn, alert := s.windowLimits()
	for i := range devs {
		devs[i].SetWindow(warn, alert)
	}
	return devs
}

// firstOwnerPattern is the route that, on an open server, makes the first
// owner and nothing else.
const firstOwnerPattern = "POST /api/v1/users"

// Handler returns the HTTP handler.
func (s *Server) Handler() http.Handler { return s.handler }

func (s *Server) routes() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		h := map[string]any{"ok": true, "version": s.opts.Version, "started_at": s.started, "features": s.featuresOf(), "password_reveal": true,
			// how many Cubes a page loads at once, all or one (store.CubesLoadedKey)
			"cubes_loaded": s.cubesLoaded(r.Context()),
			// whether the list of common passwords is on, which the page's check follows
			"common_passwords": password.CommonOn(),
			// the lowest app contract version the page works with (appcontract.go); it only shows a message
			"app_contract": map[string]int{"min": s.appContractMin()}}
		if s.opts.Store != nil {
			h["node_id"] = s.opts.Store.NodeID()
			// the web UI's sign-in learns it here, before anyone signs in (store.PasswordRevealKey)
			h["password_reveal"] = s.opts.Store.PasswordReveal(r.Context())
			s.healthMaintenance(r, h)
		}
		// not through a reverse proxy: the certificate shown there is the hop's
		// from the proxy to the box, and its names are the box's (D36-B)
		if st, ok := s.shownTLS(r); ok && !s.behindProxy(r) {
			h["tls"] = st
		}
		writeJSON(w, http.StatusOK, h)
	})
	mux.HandleFunc("GET /ca.crt", s.getCACertificate)
	// register is what api and apiApt register a route with, with the
	// capability it needs (auth.go): the wrapper authenticates, checks the
	// capability, resolves an apartment's route (apt), and maps the
	// handler's error to a status.
	var table []routeInfo
	register := func(pattern, capability string, mode routeMode, apt aptResolver, h func(http.ResponseWriter, *http.Request) error) {
		if capability != capNone && capability != capAny && capability != capOwner && !validCapability(capability) {
			panic(fmt.Sprintf("route %s: unknown capability %q", pattern, capability))
		}
		// public is derived, never a registrar's: the routes with no
		// principal are the ones of capability none, and no other is
		// (AP Apartments v1.5, Block 10, part 10e).
		if (capability == capNone) != (mode == routePublic) {
			panic(fmt.Sprintf("route %s: mode %s with capability %q", pattern, mode, capability))
		}
		if (apt != nil) != (mode == routeApartment) {
			panic(fmt.Sprintf("route %s: mode %s with a resolver %v", pattern, mode, apt != nil))
		}
		method, path, _ := strings.Cut(pattern, " ")
		table = append(table, routeInfo{Method: method, Path: path, Pattern: pattern, Capability: capability, Mode: mode})
		action, audited := actions[pattern]
		twin := profileTwin(pattern)
		if strings.HasPrefix(pattern, "GET ") {
			audited = false
		}
		mux.HandleFunc(pattern, func(w http.ResponseWriter, r *http.Request) {
			// Authorized first (audit.go): a request refused before
			// anyone is known is counted per address and minute, its body
			// unread; any other is a row of its own.
			var sw *statusWriter
			if audited && action != "" && s.opts.Store != nil {
				sw = &statusWriter{ResponseWriter: w}
				w = sw
			}
			r = r.WithContext(context.WithValue(r.Context(), arrivedKey{}, s.proofNow()))
			p, ok := s.admit(w, r, pattern, capability, mode)
			if sw != nil && p == nil {
				s.refusals.note(r, pattern, action, s.clientIP(r), sw.status)
				return
			}
			// A twin of the own account's routes (profile_twins.go) takes
			// the name of the principal's user, before the audit row, which
			// names the user, and before the handler; one that is no user's,
			// or comes through an integration, is refused as selfOf refuses.
			if ok && twin {
				ok = profileName(w, r, p)
			}
			// An apartment's route is resolved to the Cube route it stands
			// for before the audit row and the command row, which name the
			// room or the device and its Cube (apartment_view.go).
			var res *aptResolved
			var resErr error
			// resolve is that resolution for p, false where the request was
			// answered; it runs again where the principal is asked again, from
			// the apartment the path named, which bind wrote over
			ref := r.PathValue("id")
			resolve := func(p *principal) bool {
				// a scoped principal lacks apartments (D4-A): the resolver
				// decides, by its scope (apartmentScoped); any other needs it
				if !p.scoped() && !s.allowed(p, "apartments", r) {
					s.refuseApartments(w, p)
					return false
				}
				r.SetPathValue("id", ref)
				if res, resErr = apt(r, p); res != nil {
					res.bind(r)
					if res.apt != nil {
						r = r.WithContext(context.WithValue(r.Context(), apartmentKey, res.apt))
					}
				}
				return true
			}
			if apt != nil && ok {
				ok = resolve(p)
			}
			var au *auditInfo
			if sw != nil {
				au, r = s.beginAudit(sw, r, pattern, action, ok)
				au.p = p
				defer func() { s.endAudit(r.Context(), au, s.clientIP(r)) }()
			}
			if !ok {
				return
			}
			// A body may come long after the admission, so a caller that
			// has one is asked again once it has been read, before anything
			// is done with it: it may be revoked, disabled or demoted by
			// now, or the server no longer open. A GET's body nobody reads.
			// The first owner's request keeps what it was let in with: the
			// store counts the users again as it writes the owner.
			if capability != capNone && r.ContentLength != 0 && !strings.HasPrefix(pattern, "GET ") &&
				!(p.mode == modeOpen && pattern == firstOwnerPattern) {
				// beginAudit has read an audited one; a streamed one is
				// read by its handler, which asks again itself.
				if au == nil && !streamedBodies[pattern] {
					s.readAhead(r, pattern)
				}
				again, ok := s.admit(w, r, pattern, capability, mode)
				if again != nil && au != nil {
					au.p = again // the audit names who was refused
				}
				if !ok {
					return
				}
				p = again
				// an apartment's route by the scope of now: a room taken
				// from it meanwhile is absent
				if apt != nil && !resolve(p) {
					return
				}
			}
			// a sign-in's body may come long after its admission too: the
			// mode may have been switched on meanwhile
			if capability == capNone && r.ContentLength != 0 && !strings.HasPrefix(pattern, "GET ") {
				if shut, _ := s.maintenanceShut(r, pattern); shut {
					writeRefusal(w, refuse(http.StatusServiceUnavailable, codeMaintenance))
					return
				}
			}
			if capability != capNone {
				s.noteProxied(r, p)
			}
			if res != nil && res.target != "" {
				auditTarget(r, res.target)
			}
			if au != nil && !noCommand[action] && !addressWrite(au) && s.beginCommand(w, r, au) {
				return
			}
			r = s.withLabels(withPrincipal(r, p), p)
			handler := h
			if resErr != nil {
				handler = func(http.ResponseWriter, *http.Request) error { return resErr }
			}
			if err := handler(w, r); err != nil {
				var he *httpError
				if errors.As(err, &he) {
					if he.retryAfter > 0 {
						w.Header().Set("Retry-After", strconv.Itoa(he.retryAfter))
					}
					if he.etag != "" {
						w.Header().Set("ETag", quoteTag(he.etag))
					}
					writeJSON(w, he.status, he.body())
					return
				}
				// Every handler error should come through fail; one that
				// does not is a bug, logged so that it gets noticed.
				s.log.Error("api: error not mapped to a status", "method", r.Method, "path", r.URL.Path, "error", err)
				writeError(w, http.StatusInternalServerError, err.Error())
			}
		})
	}
	// api registers an unscoped route, or a public one where the capability
	// is none; the others have registrars of their own, one per mode
	// (routeMode, route_modes.go).
	api := func(pattern, capability string, h func(http.ResponseWriter, *http.Request) error) {
		mode := routeUnscoped
		if capability == capNone {
			mode = routePublic
		}
		register(pattern, capability, mode, nil, h)
	}
	// apiSelf registers a route of the caller's own account, or one that
	// tells every user the same of the server, as the app link does: a
	// scoped principal reaches it as anyone does, its capability still asked.
	apiSelf := func(pattern, capability string, h func(http.ResponseWriter, *http.Request) error) {
		register(pattern, capability, routeSelf, nil, h)
	}
	// apiMaker registers a route of the users a scoped maker made.
	apiMaker := func(pattern, capability string, h func(http.ResponseWriter, *http.Request) error) {
		register(pattern, capability, routeMaker, nil, h)
	}
	// apiFiltered registers a route whose handler narrows its answer by
	// the scope.
	apiFiltered := func(pattern, capability string, h func(http.ResponseWriter, *http.Request) error) {
		register(pattern, capability, routeFiltered, nil, h)
	}
	// apiApt registers a route of an apartment: api with the capability
	// apartments beside the one given and a resolver (apartment_view.go)
	// that turns the route into the Cube route it stands for.
	apiApt := func(pattern, capability string, resolve aptResolver, h func(http.ResponseWriter, *http.Request) error) {
		register(pattern, capability, routeApartment, resolve, h)
	}
	api("GET /api/v1/cubes", "read", s.listCubes)
	api("GET /api/v1/key-statements", "none", s.keyStatements)
	api("POST /api/v1/server-proof", "none", s.serverProof)
	api("POST /api/v1/login", "none", s.login)
	api("POST /api/v1/login/start", "none", s.loginStart)
	api("POST /api/v1/login/finish", "none", s.loginFinish)
	api("POST /api/v1/login/second", "none", s.loginSecond)
	api("POST /api/v1/login/second/ask", "none", s.loginSecondAsk)
	api("POST /api/v1/login/code", "none", s.loginCode)
	api("GET /api/v1/login/providers", "none", s.loginProviders)
	api("POST /api/v1/login/oidc/finish", "none", s.oidcFinish)
	api("GET /api/v1/login/oidc/callback", "none", s.oidcCallback)
	api("POST /api/v1/login/oidc/{key}", "none", s.oidcStartLogin)
	apiSelf("POST /api/v1/login/key", "any", s.loginKey)
	api("POST /api/v1/login/handover", "none", s.loginHandover)
	api("POST /api/v1/login/handover/check", "none", s.checkHandover)
	api("POST /api/v1/login/handover/discard", "none", s.discardHandover)
	apiSelf("POST /api/v1/me/handover", "read", s.postMyHandover)
	apiSelf("POST /api/v1/logout", "any", s.logout)
	apiSelf("DELETE /api/v1/me/token", "any", s.deleteMyToken)
	apiSelf("DELETE /api/v1/me/password-mark", "any", s.forgetPasswordMark)
	api("POST /api/v1/tokens/revoke", "none", s.revokeByCode)
	apiSelf("GET /api/v1/me", "any", s.me)
	apiSelf("GET /api/v1/me/stays", "any", s.meStays)
	apiSelf("POST /api/v1/me/second-factor", "any", s.unlockSession)
	api("POST /api/v1/maintenance/enter", "none", s.maintenanceEnter)
	api("POST /api/v1/maintenance/on", "owner", s.maintenanceOn)
	api("POST /api/v1/maintenance/off", "any", s.maintenanceOff)
	api("GET /api/v1/auth/invalidation", "owner", s.getInvalidation)
	api("POST /api/v1/auth/end-sessions", "owner", s.postEndSessions)
	api("POST /api/v1/auth/remove-passwords", "owner", s.postRemovePasswords)
	api("POST /api/v1/auth/confirm-addresses", "owner", s.postConfirmAddresses)
	api("GET /api/v1/audit", "audit", s.getAudit)
	apiFiltered("GET /api/v1/commands/{id}", "read", s.getCommand)
	apiFiltered("GET /api/v1/demand", "read", s.getDemand)
	apiSelf("GET /api/v1/me/preferences", "any", s.getPreferences)
	apiSelf("GET /api/v1/me/preferences/{key}", "any", s.getPreference)
	apiSelf("PUT /api/v1/me/preferences/{key}", "preferences", s.putPreference)
	apiSelf("PATCH /api/v1/me/preferences/{key}", "preferences", s.patchPreference)
	apiSelf("DELETE /api/v1/me/preferences/{key}", "preferences", s.deletePreference)
	// The rules of what notifies, the key notify (notify.PrefKey), are
	// part of being notified (AP IntegrationLeftovers, D14-A): routes of
	// their own, more specific than {key}, with its handlers; reading them
	// stays any signed-in user's.
	apiSelf("GET /api/v1/me/preferences/notify", "any", notifyPreference(s.getPreference))
	apiSelf("PUT /api/v1/me/preferences/notify", "notifications", notifyPreference(s.putPreference))
	apiSelf("PATCH /api/v1/me/preferences/notify", "notifications", notifyPreference(s.patchPreference))
	apiSelf("DELETE /api/v1/me/preferences/notify", "notifications", notifyPreference(s.deletePreference))
	apiSelf("GET /api/v1/push/vapid", "read", s.getVAPID)
	apiSelf("GET /api/v1/me/push", "notifications", s.listPush)
	apiSelf("POST /api/v1/me/push", "notifications", s.addPush)
	apiSelf("GET /api/v1/me/push/renewals", "notifications", s.listPushRenewals)
	apiSelf("DELETE /api/v1/me/push/{id}", "any", s.deletePush)
	apiMaker("GET /api/v1/users", "users", s.listUsers)
	apiMaker("POST /api/v1/users", "users", s.postUser)
	apiMaker("POST /api/v1/invitations", "guests", s.postInvitation)
	apiMaker("GET /api/v1/users/{name}", "users", s.getUser)
	apiMaker("PUT /api/v1/users/{name}", "users", s.putUser)
	apiMaker("DELETE /api/v1/users/{name}", "users", s.deleteUser)
	apiMaker("POST /api/v1/users/{name}/email/verify", "users", s.postEmailVerify)
	apiMaker("GET /api/v1/users/{name}/tokens", "users", s.listTokens)
	apiMaker("POST /api/v1/users/{name}/tokens", "users", s.postToken)
	apiMaker("PUT /api/v1/users/{name}/tokens/{id}", "users", s.putToken)
	apiMaker("POST /api/v1/users/{name}/tokens/{id}/rekey", "users", s.rekeyToken)
	apiMaker("DELETE /api/v1/users/{name}/tokens/{id}", "users", s.deleteToken)
	apiMaker("POST /api/v1/users/{name}/register", "users", s.registerOpaque)
	apiMaker("GET /api/v1/users/{name}/second-factor", "users", s.getSecondFactor)
	apiMaker("POST /api/v1/users/{name}/second-factor", "users", s.startSecondFactor)
	apiMaker("PUT /api/v1/users/{name}/second-factor", "users", s.confirmSecondFactor)
	apiMaker("DELETE /api/v1/users/{name}/second-factor", "users", s.deleteSecondFactor)
	apiMaker("POST /api/v1/users/{name}/second-factor/recovery", "users", s.renewRecovery)
	apiMaker("POST /api/v1/users/{name}/second-factor/code", "users", s.postFactorCode)
	apiMaker("PUT /api/v1/users/{name}/second-factor/provider", "users", s.putProviderFactor)
	apiMaker("GET /api/v1/users/{name}/identities", "users", s.listIdentities)
	apiMaker("POST /api/v1/users/{name}/identities", "users", s.postIdentity)
	apiMaker("PUT /api/v1/users/{name}/identities/{id}", "users", s.putIdentity)
	apiMaker("DELETE /api/v1/users/{name}/identities/{id}", "users", s.deleteIdentity)
	apiMaker("POST /api/v1/users/{name}/identities/link/{key}", "users", s.oidcStartLink)
	apiMaker("GET /api/v1/users/{name}/identities/link/pending/{code}", "users", s.getPendingLink)
	apiMaker("POST /api/v1/users/{name}/identities/link/pending/{code}", "users", s.confirmPendingLink)
	apiMaker("DELETE /api/v1/users/{name}/identities/link/pending/{code}", "users", s.cancelPendingLink)
	// The twins of the routes above for the caller's own account (AP Apartments
	// v1.5, Block 10, part 10b; profile_twins.go): the capability is any, since a
	// guest holds none of users, and register sets the name from the principal.
	apiSelf("GET /api/v1/me/profile", "any", s.getUser)
	apiSelf("PUT /api/v1/me/profile", "any", s.putUser)
	apiSelf("POST /api/v1/me/profile/email/verify", "any", s.postEmailVerify)
	apiSelf("GET /api/v1/me/profile/tokens", "any", s.listTokens)
	apiSelf("POST /api/v1/me/profile/tokens", "any", s.postToken)
	apiSelf("PUT /api/v1/me/profile/tokens/{id}", "any", s.putToken)
	apiSelf("POST /api/v1/me/profile/tokens/{id}/rekey", "any", s.rekeyToken)
	apiSelf("DELETE /api/v1/me/profile/tokens/{id}", "any", s.deleteToken)
	apiSelf("POST /api/v1/me/profile/register", "any", s.registerOpaque)
	apiSelf("GET /api/v1/me/profile/second-factor", "any", s.getSecondFactor)
	apiSelf("POST /api/v1/me/profile/second-factor", "any", s.startSecondFactor)
	apiSelf("PUT /api/v1/me/profile/second-factor", "any", s.confirmSecondFactor)
	apiSelf("DELETE /api/v1/me/profile/second-factor", "any", s.deleteSecondFactor)
	apiSelf("POST /api/v1/me/profile/second-factor/recovery", "any", s.renewRecovery)
	apiSelf("POST /api/v1/me/profile/second-factor/code", "any", s.postFactorCode)
	apiSelf("PUT /api/v1/me/profile/second-factor/provider", "any", s.putProviderFactor)
	apiSelf("GET /api/v1/me/profile/identities", "any", s.listIdentities)
	apiSelf("POST /api/v1/me/profile/identities", "any", s.postIdentity)
	apiSelf("PUT /api/v1/me/profile/identities/{id}", "any", s.putIdentity)
	apiSelf("DELETE /api/v1/me/profile/identities/{id}", "any", s.deleteIdentity)
	apiSelf("POST /api/v1/me/profile/identities/link/{key}", "any", s.oidcStartLink)
	apiSelf("GET /api/v1/me/profile/identities/link/pending/{code}", "any", s.getPendingLink)
	apiSelf("POST /api/v1/me/profile/identities/link/pending/{code}", "any", s.confirmPendingLink)
	apiSelf("DELETE /api/v1/me/profile/identities/link/pending/{code}", "any", s.cancelPendingLink)
	api("POST /api/v1/integrations/requests", "none", s.postIntegrationRequest)
	api("GET /api/v1/integrations/requests/{id}", "none", s.getIntegrationRequest)
	api("GET /api/v1/integrations", "integrations", s.getIntegrations)
	api("POST /api/v1/integrations/{uuid}/approve", "integrations", s.approveIntegration)
	api("POST /api/v1/integrations/{uuid}/refuse", "integrations", s.refuseIntegration)
	api("POST /api/v1/integrations/{uuid}/accept-instance", "integrations", s.acceptInstance)
	api("PUT /api/v1/integrations/{uuid}", "integrations", s.putIntegration)
	api("GET /api/v1/integrations/{uuid}", "integrations", s.getIntegration)
	api("GET /api/v1/integrations/found", "integrations", s.getFoundIntegrations)
	api("PUT /api/v1/integrations/{uuid}/users/{id}", "integrations", s.putIntegrationUser)
	api("DELETE /api/v1/integrations/{uuid}", "integrations", s.deleteIntegration)
	api("GET /api/v1/providers", "auth", s.listProviders)
	api("POST /api/v1/providers", "auth", s.postProvider)
	api("PUT /api/v1/providers/{key}", "auth", s.putProvider)
	api("DELETE /api/v1/providers/{key}", "auth", s.deleteProvider)
	api("GET /api/v1/apartments", "apartments", s.listApartments)
	api("POST /api/v1/apartments", "apartments", s.postApartment)
	api("GET /api/v1/apartments/{id}", "apartments", s.getApartment)
	api("PUT /api/v1/apartments/{id}", "apartments", s.putApartment)
	api("DELETE /api/v1/apartments/{id}", "apartments", s.deleteApartment)
	// The apartment's view (apartment_view.go): each of these stands for
	// the Cube route of its room or device, and needs apartments beside
	// that route's capability.
	apiApt("GET /api/v1/apartments/{id}/rooms", "read", s.resolveApartment, s.getApartmentRooms)
	apiApt("GET /api/v1/apartments/{id}/rooms/{room_uid}/config", "read", s.resolveRoom, s.getRoomConfig)
	apiApt("PUT /api/v1/apartments/{id}/rooms/{room_uid}/config", "configure", s.resolveRoom, s.setRoomConfig)
	apiApt("GET /api/v1/apartments/{id}/rooms/{room_uid}/program", "read", s.resolveRoom, s.getRoomProgram)
	apiApt("PUT /api/v1/apartments/{id}/rooms/{room_uid}/program", "configure", s.resolveRoom, s.setRoomProgram)
	apiApt("PUT /api/v1/apartments/{id}/rooms/{room_uid}/setpoint", "setpoint", s.resolveRoom, s.setRoomSetpoint)
	apiApt("PUT /api/v1/apartments/{id}/devices/{device_uid}/setpoint", "setpoint", s.resolveDevice, s.setDeviceSetpoint)
	apiApt("PUT /api/v1/apartments/{id}/devices/{device_uid}/lock", "lock", s.resolveDevice, s.setDeviceLock)
	api("PUT /api/v1/apartments/{id}/rooms/{room_uid}", "apartments", s.putApartmentRoom)
	api("DELETE /api/v1/apartments/{id}/rooms/{room_uid}", "apartments", s.deleteApartmentRoom)
	api("GET /api/v1/apartments/{id}/labels", "apartments", s.getLabels(s.apartmentLabelTarget))
	api("PUT /api/v1/apartments/{id}/labels/{lang}", "apartments", s.putLabel(s.apartmentLabelTarget))
	api("DELETE /api/v1/apartments/{id}/labels/{lang}", "apartments", s.deleteLabel(s.apartmentLabelTarget))
	apiMaker("POST /api/v1/apartments/{id}/users/{name}/stays", "guests", s.postStay)
	apiMaker("PUT /api/v1/apartments/{id}/users/{name}/stays/{stay}", "guests", s.putStay)
	apiMaker("DELETE /api/v1/apartments/{id}/users/{name}/stays/{stay}", "guests", s.deleteStay)
	api("GET /api/v1/roles", "roles", s.listRoles)
	api("POST /api/v1/roles", "roles", s.postRole)
	api("PUT /api/v1/roles/{key}", "roles", s.putRole)
	api("DELETE /api/v1/roles/{key}", "roles", s.deleteRole)
	api("GET /api/v1/roles/{key}/labels", "roles", s.getLabels(s.roleLabelTarget))
	api("PUT /api/v1/roles/{key}/labels/{lang}", "roles", s.putLabel(s.roleLabelTarget))
	api("DELETE /api/v1/roles/{key}/labels/{lang}", "roles", s.deleteLabel(s.roleLabelTarget))
	api("PUT /api/v1/roles/{key}/disabled", "roles.disable", s.putRoleDisabled)
	api("GET /api/v1/capabilities", "capabilities", s.listCapabilities)
	api("PUT /api/v1/capabilities/{key}", "capabilities", s.putCapability)
	api("PUT /api/v1/capabilities/{key}/second-factor", "capabilities", s.putCapabilitySecondFactor)
	api("POST /api/v1/cubes", "cubes", s.postCube)
	api("PUT /api/v1/cubes/{sn}", "cubes", s.putCube)
	api("DELETE /api/v1/cubes/{sn}", "cubes", s.deleteCube)
	api("POST /api/v1/cubes/{sn}/reboot", "cubes.reboot", s.rebootCube)
	api("POST /api/v1/cubes/{sn}/refresh", "restart", s.refreshCube)
	api("POST /api/v1/cubes/{sn}/clock", "cubes", s.setCubeClock)
	api("GET /api/v1/mail", capMail, s.getMail)
	api("PUT /api/v1/mail", capMail, s.putMail)
	api("POST /api/v1/mail/test", capMail, s.postMailTest)
	api("POST /api/v1/mail/dismiss", capMail, s.postMailDismiss)
	api("POST /api/v1/mail-links/open", "none", s.postLinkOpen)
	api("POST /api/v1/mail-links/register", "none", s.postLinkRegister)
	api("POST /api/v1/mail-links/redeem", "none", s.postLinkRedeem)
	api("GET /api/v1/password-reset", "none", s.getPasswordReset)
	api("POST /api/v1/password-reset", "none", s.postPasswordReset)
	api("GET /api/v1/settings", "settings", s.getSettings)
	api("PUT /api/v1/settings", "settings", s.putSettings)
	api("POST /api/v1/cubes/discover", "discover", s.postDiscover)
	api("GET /api/v1/cubes/{sn}", "read", s.getCube)
	api("GET /api/v1/cubes/{sn}/rooms", "read", s.getRooms)
	api("GET /api/v1/cubes/{sn}/devices", "read", s.getDevices)
	api("GET /api/v1/cubes/{sn}/devices/{rf}", "read", s.getDevice)
	api("GET /api/v1/cubes/{sn}/devices/{rf}/lives", "read", s.deviceLives)
	api("GET /api/v1/cubes/{sn}/devices/{rf}/predecessors", "structure", s.devicePredecessors)
	api("POST /api/v1/cubes/{sn}/devices/{rf}/life", "pair", s.answerLife)
	api("GET /api/v1/cubes/{sn}/devices/{rf}/life/restore", "configure", s.repair(repairLifeRestore, s.buildLifeRestore, false))
	api("POST /api/v1/cubes/{sn}/devices/{rf}/life/restore", "configure", s.repair(repairLifeRestore, s.buildLifeRestore, true))
	api("GET /api/v1/cubes/{sn}/devices/{rf}/life/replace", "structure", s.repair("replace", s.buildReplace, false))
	api("POST /api/v1/cubes/{sn}/devices/{rf}/life/replace", "structure", s.repair("replace", s.buildReplace, true))
	api("PUT /api/v1/cubes/{sn}/devices/{rf}/setpoint", "setpoint", s.setDeviceSetpoint)
	api("PUT /api/v1/cubes/{sn}/rooms/{id}/setpoint", "setpoint", s.setRoomSetpoint)
	api("DELETE /api/v1/cubes/{sn}/rooms/{id}", "structure", s.deleteRoom)
	api("PUT /api/v1/cubes/{sn}/devices/{rf}/lock", "lock", s.setDeviceLock)
	api("POST /api/v1/cubes/{sn}/devices/{rf}/battery", "configure", s.replaceBattery)
	api("GET /api/v1/cubes/{sn}/backup", "backup", s.getBackup)
	api("GET /api/v1/cubes/{sn}/backups", "backup", s.listBackups)
	api("POST /api/v1/cubes/{sn}/backups", "backup", s.postBackup)
	api("GET /api/v1/cubes/{sn}/backups/{id}", "backup", s.getStoredBackup)
	api("DELETE /api/v1/cubes/{sn}/backups/{id}", "restore", s.deleteBackup)
	api("GET /api/v1/cubes/{sn}/backups/{id}/diff", "backup", s.diffBackups)
	api("GET /api/v1/backups/unserved", "backup", s.listUnserved)
	api("POST /api/v1/cubes/{sn}/restore/plan", "restore", s.planRestore)
	api("POST /api/v1/cubes/{sn}/restore", "restore", s.startRestore)
	api("GET /api/v1/cubes/{sn}/restore", "read", s.getRestore)
	api("DELETE /api/v1/cubes/{sn}/restore", "restore", s.abortRestore)
	api("GET /api/v1/cubes/{sn}/events", "read", s.events)
	api("POST /api/v1/cubes/{sn}/events/ticket", "read", s.issueTicket)
	apiApt("GET /api/v1/apartments/{id}/events", "read", s.resolveApartment, s.apartmentEvents)
	apiApt("POST /api/v1/apartments/{id}/events/ticket", "read", s.resolveApartment, s.issueApartmentTicket)
	api("GET /api/v1/events", "read", s.allEvents)
	api("POST /api/v1/events/ticket", "read", s.issueAllTicket)
	api("GET /api/v1/cubes/{sn}/log", "read", s.getLog)
	apiFiltered("GET /api/v1/log", "read", s.getAllLog)
	apiFiltered("GET /api/v1/log/alerts", "read", s.getLogAlerts)
	apiFiltered("POST /api/v1/log/alerts/{id}/settle", "read", s.settleLogAlert)
	api("POST /api/v1/cubes/{sn}/factory-reset", "factory.reset", s.factoryReset)
	api("POST /api/v1/cubes/{sn}/proxy/reset-window", "factory.reset", s.openResetWindow)
	api("GET /api/v1/cubes/{sn}/proxy/reset-window", "read", s.getResetWindow)
	api("DELETE /api/v1/cubes/{sn}/proxy/reset-window", "factory.reset", s.closeResetWindow)
	api("POST /api/v1/cubes/{sn}/pairing", "pair", s.startPairing)
	api("GET /api/v1/cubes/{sn}/pairing", "read", s.getPairing)
	api("DELETE /api/v1/cubes/{sn}/pairing", "pair", s.stopPairing)
	api("GET /api/v1/system", "read", s.getSystem)
	apiSelf("GET /api/v1/app-link", "read", s.getAppLink)
	api("GET /api/v1/update", "read", s.getUpdate)
	api("POST /api/v1/update", "update", s.startUpdate)
	api("PUT /api/v1/update/answer", "update", s.putUpdateAnswer)
	api("POST /api/v1/update/backup", "update", s.postUpdateBackup)
	api("GET /api/v1/restart", "restart", s.getRestart)
	api("POST /api/v1/restart", "restart", s.startRestart)
	api("POST /api/v1/reload", "restart", s.reloadSettings)
	api("GET /api/v1/reboot", "reboot", s.getReboot)
	api("POST /api/v1/reboot", "reboot", s.startReboot)
	api("DELETE /api/v1/reboot", "reboot", s.cancelReboot)
	api("GET /api/v1/store", "settings", s.getStore)
	api("GET /api/v1/config", "settings", s.getConfig)
	s.configRoutes(api)
	s.repairRoutes(api)
	s.unitRoutes(api)
	s.unitStreamRoutes(api)
	s.serverBackupRoutes(api)
	s.newBoxRoutes(api)
	s.uiRoutes(mux)
	s.mux = mux
	s.routeTable = table
	// A write that another site's page sent is refused before it is
	// routed (docs/api-v1.md, "Authentication"): a browser sends a POST
	// with a plain-text body without asking the server first, and a
	// server that asks for no key would serve it.
	cop := http.NewCrossOriginProtection()
	cop.SetDenyHandler(http.HandlerFunc(s.crossOriginRefused))
	inner := cop.Handler(noDotItems(mux))
	s.handler = inner
	if s.opts.TLS != nil {
		s.handler = s.atPort(inner)
	}
}

// atPort is the handler of a server that terminates TLS itself: plain
// HTTP only from the callers it is for (plain.go), and HSTS on a
// connection that showed the public certificate. A browser that saw HSTS
// refuses http:// to this host for that long, and a way past a
// certificate it does not trust, so the box's own certificate never
// carries it; max-age=0 (-hsts 0) is how a box going back to plain HTTP
// clears it.
func (s *Server) atPort(inner http.Handler) http.Handler {
	hsts := "max-age=" + strconv.Itoa(max(s.opts.HSTSDays, 0)*24*60*60)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.TLS == nil && !s.plainAllowed(r) {
			s.refusePlain(w, r)
			return
		}
		if shown, ok := certs.ShownFrom(r.Context()); ok && shown.Public {
			w.Header().Set("Strict-Transport-Security", hsts)
		}
		inner.ServeHTTP(w, r)
	})
}

// shownTLS is the certificate r's connection showed, as its source
// describes it now; false for a plain connection, and on a server without
// TLS.
func (s *Server) shownTLS(r *http.Request) (certs.Status, bool) {
	shown, ok := certs.ShownFrom(r.Context())
	if !ok {
		return certs.Status{}, false
	}
	if l, ok := s.opts.TLS.(interface {
		Live(certs.Shown) certs.Status
	}); ok {
		return l.Live(shown), true
	}
	return shown.Status, true
}

// keyStatements handles GET /api/v1/key-statements, without a sign-in:
// the signed statements by which an app that pins an earlier certificate
// or CA comes to pin the server's CA (certs.Statement), none where the
// server's certificate source keeps none, and none to a request through a
// reverse proxy: a statement may carry an old self-signed certificate,
// which names the box, and an app follows statements only on a connection
// that shows the box's own certificate (D36-B, as GET /ca.crt).
func (s *Server) keyStatements(w http.ResponseWriter, r *http.Request) error {
	out := []certs.Statement{}
	if src, ok := s.opts.TLS.(interface{ Statements() []certs.Statement }); ok && !s.behindProxy(r) {
		out = append(out, src.Statements()...)
	}
	writeJSON(w, http.StatusOK, keyStatementsView{Statements: out})
	return nil
}

// keyStatementsView is the answer of GET /api/v1/key-statements.
type keyStatementsView struct {
	Statements []certs.Statement `json:"statements"`
}

// crossOriginRefused answers a write another site's page sent, with 403;
// on an audited route it is counted with the other refusals of its
// address (audit.go).
func (s *Server) crossOriginRefused(w http.ResponseWriter, r *http.Request) {
	if s.opts.Store != nil {
		if _, pattern := s.mux.Handler(r); pattern != "" {
			if action := actions[pattern]; action != "" {
				s.refusals.note(r, pattern, action, s.clientIP(r), http.StatusForbidden)
			}
		}
	}
	writeRefusal(w, refuse(http.StatusForbidden, codeCrossOriginRefused))
}

type httpError struct {
	status int
	msg    string
	// code is the refusal's declared code (errcodes.go), nil for an
	// error that keeps none; params are its parameters by name.
	code   *errCode
	params map[string]any
	// noState lists room members the Cube holds no state for when a
	// room command was discarded for that reason.
	noState []string
	// retryAfter is the Retry-After header's seconds, none when 0.
	retryAfter int
	// etag is the current tag of what a 412 refused a write to.
	etag string
	// extra are further fields of the answer: whom a change affects
	// (second_affected.go).
	extra map[string]any
}

func (e *httpError) Error() string { return e.msg }

// body is the answer of the error: its English text, its code and
// params where it has a code, and no_state or etag where they are set.
func (e *httpError) body() map[string]any {
	b := map[string]any{"error": e.msg}
	if e.code != nil {
		b["code"] = e.code.name
	}
	if len(e.params) > 0 {
		b["params"] = e.params
	}
	if len(e.noState) > 0 {
		b["no_state"] = e.noState
	}
	if e.etag != "" {
		b["etag"] = e.etag
	}
	maps.Copy(b, e.extra)
	return b
}

func fail(status int, format string, args ...any) error {
	return &httpError{status: status, msg: fmt.Sprintf(format, args...)}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	enc.Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func (s *Server) cube(r *http.Request) (*runtime, error) {
	key := strings.ToLower(r.PathValue("sn"))
	s.mu.RLock()
	rt := s.cubes[key]
	s.mu.RUnlock()
	if rt == nil {
		return nil, refuse(http.StatusNotFound, codeCubeUnknown, r.PathValue("sn"))
	}
	return rt, nil
}

// deviceSerial is the form of a device's serial number: three letters
// and seven digits, as printed on the device.
var deviceSerial = regexp.MustCompile(`^[A-Za-z]{3}[0-9]{7}$`)

// deviceOf resolves the device a path or a query names on a Cube: by
// its radio address, six hex digits, or by its serial number, which the
// Cube's snapshot holds while the Cube has the device. The two cannot be
// confused. A serial the snapshot does not know is a 404, anything else
// that is neither a 400, and so is radio address 000000, which a Cube may
// list but is no device (cube.ZeroAddress).
func deviceOf(rt *runtime, name string) (cube.RFAddress, error) {
	if !deviceSerial.MatchString(name) {
		rf, err := cube.ParseRFAddress(name)
		if err != nil {
			return 0, fail(http.StatusBadRequest, "bad device %q: a radio address of six hex digits, or a serial number", name)
		}
		if rf == cube.ZeroAddress {
			return 0, refuseSaying(http.StatusBadRequest, cube.ErrZeroAddress.Error(), codeDeviceZeroAddress)
		}
		return rf, nil
	}
	rf, ok := rt.client.Snapshot().BySerial(name)
	if !ok {
		return 0, refuse(http.StatusNotFound, codeDeviceUnknown, strings.ToUpper(name))
	}
	return rf, nil
}

// deviceTarget is a device's audit target: "device:" and its serial
// number, whichever form the request named it by; its radio address
// for a device whose serial the Cube's snapshot does not hold.
func (s *Server) deviceTarget(sn, name string) string {
	s.mu.RLock()
	rt := s.cubes[strings.ToLower(sn)]
	s.mu.RUnlock()
	if rt == nil {
		return "device:" + strings.ToLower(name)
	}
	if room, ok := virtualOf(rt, name); ok {
		// A virtual wall thermostat's commands are its room's.
		return "room:" + strconv.Itoa(int(room.ID))
	}
	rf, err := deviceOf(rt, name)
	if err != nil {
		return "device:" + strings.ToLower(name)
	}
	if serial := rt.client.Snapshot().Serial(rf); serial != "" {
		return "device:" + serial
	}
	return "device:" + rf.String()
}

// Views.

type cubeView struct {
	Serial  string `json:"serial"`
	Name    string `json:"name,omitempty"`
	Address string `json:"address"`
	// Configured is true for the Cubes the server serves; GET /cubes
	// also lists Cubes discovery found that are not (foundCube).
	Configured bool `json:"configured"`
	// Source is where the Cube's configuration comes from: "env" (the
	// settings file, seeded into the store), "ui" (the API), "flag"
	// (-addr, for this run); absent without a store.
	Source string `json:"source,omitempty"`
	// FileDiffers lists the settings file's lines for this Cube whose
	// values differ from the store's, which wins.
	FileDiffers []fileDifference `json:"file_differs,omitempty"`
	// Backups counts the backups the store keeps of the Cube (GET
	// …/backups); 0 for a Cube without a row in the store, and without a
	// store.
	Backups int `json:"backups"`
	// The configuration PUT /api/v1/cubes/{sn} changes: whether the
	// address follows discovery, the proxy listener's address and the
	// serial of its discovery replies, and the hidden radio addresses.
	ConfiguredAddress string `json:"configured_address"` // "" follows discovery; Address is where it connects now
	FollowDiscovery   bool   `json:"follow_discovery"`
	ProxyAddress      string `json:"proxy_address,omitempty"`
	ProxySerial       string `json:"proxy_serial,omitempty"`
	// ProxyVirtual is the option that makes the proxy show the virtual
	// wall thermostats.
	ProxyVirtual bool     `json:"proxy_virtual"`
	Hidden       []string `json:"hidden"`
	// ProxyEnabled is the Cube's own proxy switch (PUT proxy_enabled):
	// its listener runs only where this and the setting proxy.enabled are
	// both on. ProxyStopped says why a listener the Cube has is stopped:
	// "server" (the setting), "cube" (this switch); ProxyFixedBy names
	// what fixes the listeners instead of the switches ("-proxy").
	ProxyEnabled bool   `json:"proxy_enabled"`
	ProxyStopped string `json:"proxy_stopped,omitempty"`
	ProxyFixedBy string `json:"proxy_fixed_by,omitempty"`
	// ProxyListening lists the addresses the Cube's proxy listens on now.
	ProxyListening []string `json:"proxy_listening,omitempty"`
	// ProxyFailing lists the Cube's proxy listeners that do not listen,
	// and are tried again (runtimes.go).
	ProxyFailing []proxyFailure `json:"proxy_failing,omitempty"`
	// SlotsLow says that the Cube's memory slots stayed short (warn) or
	// full (error) for an hour, with nothing of the server's in flight
	// (slots.go): radiograms held for devices that do not answer, which a
	// reboot of the Cube drops; absent otherwise.
	SlotsLow *slotsLow `json:"slots_low,omitempty"`
	// ClockOff says that the Cube's clock was more than 5 minutes off the
	// server's at a greeting, and the warning stands (cube_clock.go);
	// absent otherwise. ClockEstimatePct is what setting the Cube's clock
	// and its devices' (POST …/clock) is expected to cost of its duty
	// cycle, in points: 1 per device that answers and 3 per silent one
	// (ClockWakeup.D19-D), counted in ClockDevicesAnswering and
	// ClockDevicesSilent (the devices the Cube holds a valid state for,
	// and the others); ClockRoomPct the room its duty cycle leaves below the
	// queue's limit, at which radio commands wait, for the UI to show next to
	// it (ClockWakeup.D16-A).
	ClockOff              *clockOff `json:"clock_off,omitempty"`
	ClockEstimatePct      int       `json:"clock_estimate_pct"`
	ClockDevicesAnswering int       `json:"clock_devices_answering"`
	ClockDevicesSilent    int       `json:"clock_devices_silent"`
	ClockRoomPct          int       `json:"clock_room_pct"`
	// MAC and LastSeen come from discovery: the Cube's MAC address and
	// when it last answered.
	MAC      string     `json:"mac,omitempty"`
	LastSeen *time.Time `json:"last_seen,omitempty"`
	// Problems are the Cube's devices with a problem, for a client that
	// shows every Cube's (the web UI's header): a radio fault, a weak or
	// low battery, a clock off (device_clock.go), a window open, with its
	// times (problems.go).
	Problems []cubeProblem `json:"problems,omitempty"`
	// FoundAddress is the host discovery last found the Cube at, which
	// may differ from Address: the server connects through a proxy, or
	// to a fixed address the Cube has left.
	FoundAddress string `json:"found_address,omitempty"`
	// FoundElsewhere is a Cube with a fixed address that answered the
	// latest discovery at another one, neither it nor a proxy answering
	// at its own; absent otherwise (discovery.go noteElsewhere).
	FoundElsewhere *addressElsewhere `json:"found_elsewhere,omitempty"`
	// OtherNetwork says that the address the server connects to lies in
	// none of this host's networks (hostnets.go otherNetwork): the
	// server reaches it only through a router; absent otherwise.
	OtherNetwork bool `json:"other_network,omitempty"`
	Connected    bool `json:"connected"`
	// Link says how the server stands with the Cube beyond connected:
	// a lost connection held open, a Cube that refuses a new one while it
	// holds the server's old one (stale) or another client's (busy).
	Link      *cubelan.Link  `json:"link,omitempty"`
	Firmware  string         `json:"firmware,omitempty"`
	RFAddress string         `json:"rf_address,omitempty"`
	Budget    cubelan.Budget `json:"budget"`
	// Pending counts radiograms the Cube sent and no device has
	// acknowledged yet (memory slots in use); their effect is not in
	// the device states yet.
	Pending int       `json:"pending_radiograms"`
	Updated time.Time `json:"updated,omitempty"`
	// ObservedSince is when the server first heard from the Cube; a
	// device value received at that time was already there and may be
	// older.
	ObservedSince time.Time        `json:"observed_since,omitempty"`
	Rooms         int              `json:"rooms"`
	Devices       int              `json:"devices"`
	Queued        int              `json:"queued"`
	Config        *cube.CubeConfig `json:"config,omitempty"`
	RoomList      []view.Room      `json:"room_list,omitempty"`
	CubeTime      string           `json:"cube_time,omitempty"`
	// CubeTimeAt is when the server read CubeTime, the Cube's clock in
	// its greeting at the last connect, so that a client can move it on.
	CubeTimeAt *time.Time `json:"cube_time_at,omitempty"`
}

type deviceDetail struct {
	view.Device
	Firmware   uint8                  `json:"firmware,omitempty"`
	Thermostat *cube.ThermostatConfig `json:"thermostat,omitempty"`
	Wall       *cube.WallConfig       `json:"wall_thermostat,omitempty"`
	// Life is the device's life the store keeps (devicelife_api.go);
	// absent without a store, or before the store knows the device.
	Life *lifeView `json:"life,omitempty"`
}

// summary is a served Cube's view; counts are the store's backup counts
// (backupCounts), nil for none.
func (s *Server) summary(rt *runtime, counts map[string]int) cubeView {
	snap := rt.client.Snapshot()
	b := rt.client.Budget()
	cfg := rt.config()
	v := cubeView{Serial: rt.cubeSerial(), Name: cfg.Name, Address: rt.client.Address(), Configured: true, Source: cfg.Source, ConfiguredAddress: cfg.Addr, FollowDiscovery: cfg.Addr == "" || cfg.FollowDiscovery,
		ProxyAddress: s.proxyAddress(rt), ProxySerial: cfg.ProxySerial, ProxyVirtual: rt.proxyVirtual.Load(), ProxyEnabled: !cfg.ProxyOff, Hidden: hiddenStrings(cfg.Hidden), Budget: b, Pending: view.Pending(snap, b), Queued: rt.queue.Len()}
	v.FileDiffers = s.fileDiffers(rt.cubeSerial())
	if rt.storeID.Load() != 0 {
		v.Backups = counts[store.NormalSerial(rt.cubeSerial())]
	}
	link := rt.client.Link()
	v.Link = &link
	v.ProxyListening = s.proxyListening(rt)
	v.ProxyFailing = s.proxyFailing(rt)
	v.ProxyStopped, v.ProxyFixedBy = s.proxyStoppedBy(rt), s.proxyFixedBy()
	v.OtherNetwork = otherNetwork(s.hostNetworks(), v.Address)
	if f, ok := s.foundInfo(rt.cubeSerial()); ok {
		v.MAC, v.LastSeen, v.FoundAddress = f.MAC, &f.LastSeen, f.Address
		v.FoundElsewhere = foundElsewhere(f, cfg, v.Address)
	}
	if h := snap.Hello(); h != nil {
		v.Connected = rt.client.Connected()
		v.Firmware, v.RFAddress, v.Updated, v.ObservedSince = h.FirmwareVersion, h.RFAddress.String(), snap.Updated(), snap.Since()
		v.CubeTime = strings.TrimSpace(h.CubeDate + " " + h.CubeTime)
		if at := snap.HelloAt(); !at.IsZero() && v.CubeTime != "" {
			v.CubeTimeAt = &at
		}
		if c := snap.Config(h.RFAddress); c != nil {
			v.Config = c.Cube
		}
	}
	v.Rooms, v.Devices = view.Counts(snap, rt.hidden())
	v.Problems = s.problemsOf(rt)
	v.SlotsLow = rt.slotsState()
	v.ClockDevicesAnswering, v.ClockDevicesSilent = view.Answers(snap, rt.hidden())
	v.ClockOff, v.ClockEstimatePct, v.ClockRoomPct = rt.clockState(), clockEstimate(v.ClockDevicesAnswering, v.ClockDevicesSilent), clockRoom(rt.queue, b)
	return v
}

// Handlers.

// listCubes handles GET /cubes: the configured Cubes, then the ones
// discovery found that are not configured, each with the backups the
// store keeps of it, from one count (AP BackupWatch v1.0, D5-A).
func (s *Server) listCubes(w http.ResponseWriter, r *http.Request) error {
	counts := s.backupCounts(r.Context())
	out := []any{}
	for _, rt := range s.runtimes() {
		out = append(out, s.summary(rt, counts))
	}
	for _, f := range s.unconfigured() {
		n := counts[store.NormalSerial(f.Serial)]
		f.Backups = &n
		out = append(out, f)
	}
	writeJSON(w, http.StatusOK, out)
	return nil
}

// backupCounts are the store's backup counts by serial
// (store.BackupCounts); nil without a store, or where they could not be
// read, which the views then show as none.
func (s *Server) backupCounts(ctx context.Context) map[string]int {
	st := s.opts.Store
	if st == nil {
		return nil
	}
	counts, err := st.BackupCounts(ctx)
	if err != nil {
		s.log.Warn("store: backup counts not read", "error", err)
		return nil
	}
	return counts
}

func (s *Server) getCube(w http.ResponseWriter, r *http.Request) error {
	rt, err := s.cube(r)
	if err != nil {
		return err
	}
	kind, err := kindOf(r)
	if err != nil {
		return err
	}
	v := s.summary(rt, s.backupCounts(r.Context()))
	v.RoomList = s.roomsOf(rt, kind)
	labelsOf(r.Context()).labelRooms(rt, v.RoomList)
	writeJSON(w, http.StatusOK, v)
	return nil
}

func (s *Server) getRooms(w http.ResponseWriter, r *http.Request) error {
	rt, err := s.cube(r)
	if err != nil {
		return err
	}
	kind, err := kindOf(r)
	if err != nil {
		return err
	}
	rooms := s.roomsOf(rt, kind)
	labelsOf(r.Context()).labelRooms(rt, rooms)
	writeJSON(w, http.StatusOK, rooms)
	return nil
}

func (s *Server) getDevices(w http.ResponseWriter, r *http.Request) error {
	rt, err := s.cube(r)
	if err != nil {
		return err
	}
	kind, err := kindOf(r)
	if err != nil {
		return err
	}
	devs := s.devicesOf(rt, kind)
	labelsOf(r.Context()).labelDevices(rt, devs)
	writeJSON(w, http.StatusOK, devs)
	return nil
}

func (s *Server) getDevice(w http.ResponseWriter, r *http.Request) error {
	rt, err := s.cube(r)
	if err != nil {
		return err
	}
	if room, ok := virtualOf(rt, r.PathValue("rf")); ok {
		vd := s.virtualDetail(rt, room)
		labelsOf(r.Context()).labelDevice(rt, &vd.Device)
		writeJSON(w, http.StatusOK, vd)
		return nil
	} else if roomAlias.MatchString(r.PathValue("rf")) {
		return noAliasRoom(r.PathValue("rf"))
	}
	rf, err := deviceOf(rt, r.PathValue("rf"))
	if err != nil {
		return err
	}
	snap := rt.client.Snapshot()
	st, ok := snap.State(rf)
	c := snap.Config(rf)
	if !ok && c == nil || rt.hidden()[rf] {
		return refuse(http.StatusNotFound, codeDeviceUnknown, rf.String())
	}
	d := deviceDetail{Device: view.DeviceOf(snap, rf, s.staleness())}
	d.Life = s.lifeView(r.Context(), rt, rf)
	d.SetWindow(s.windowLimits())
	labelsOf(r.Context()).labelDevice(rt, &d.Device)
	rt.setBattery(&d.Device)
	rt.setUID(&d.Device)
	s.setClock(rt, &d.Device)
	rt.setConfirmation(&d.Device)
	rt.setMismatches(&d.Device)
	if c != nil {
		d.Firmware, d.Thermostat, d.Wall = c.Firmware, c.Thermostat, c.Wall
		if d.Wall != nil && st.Valid {
			w := *d.Wall
			w.DisplayActual = st.DisplayActual
			d.Wall = &w
		}
	}
	writeJSON(w, http.StatusOK, d)
	return nil
}

// setpointRequest is the body of the setpoint endpoints.
type setpointRequest struct {
	Mode  string  `json:"mode"`            // auto, manual, vacation, boost
	Temp  float64 `json:"temp,omitempty"`  // °C in 0.5 steps; 0 with auto follows the program
	Until string  `json:"until,omitempty"` // vacation end, "YYYY-MM-DD HH:MM"
}

func (s *Server) setDeviceSetpoint(w http.ResponseWriter, r *http.Request) error {
	rt, err := s.cube(r)
	if err != nil {
		return err
	}
	if room, ok := virtualOf(rt, r.PathValue("rf")); ok {
		return s.onVirtual(w, r, rt, room, vwtSetpoint)
	}
	rf, err := deviceOf(rt, r.PathValue("rf"))
	if err != nil {
		return err
	}
	snap := rt.client.Snapshot()
	c := snap.Config(rf)
	if c == nil || rt.hidden()[rf] {
		return refuse(http.StatusNotFound, codeDeviceUnknown, rf.String())
	}
	if !c.Type.IsRadiatorThermostat() && c.Type != cube.DeviceWallThermostat {
		return fail(http.StatusBadRequest, "device %s is a %s and has no setpoint", rf, c.Type)
	}
	return s.setpoint(w, r, rt, cube.SetpointTarget(rf, c.RoomID), rf, "device:"+rf.String())
}

// setDeviceLock locks or unlocks the buttons of one thermostat with
// radiogram 0x80, sent directly to the device after a wakeup of its
// room, like the other per-device settings.
func (s *Server) setDeviceLock(w http.ResponseWriter, r *http.Request) error {
	rt, err := s.cube(r)
	if err != nil {
		return err
	}
	if room, ok := virtualOf(rt, r.PathValue("rf")); ok {
		return s.onVirtual(w, r, rt, room, vwtLock)
	}
	rf, err := deviceOf(rt, r.PathValue("rf"))
	if err != nil {
		return err
	}
	c := rt.client.Snapshot().Config(rf)
	if c == nil || rt.hidden()[rf] {
		return refuse(http.StatusNotFound, codeDeviceUnknown, rf.String())
	}
	if !c.Type.IsRadiatorThermostat() && c.Type != cube.DeviceWallThermostat {
		return fail(http.StatusBadRequest, "device %s is a %s and has no key lock", rf, c.Type)
	}
	var req struct {
		Locked *bool `json:"locked"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Locked == nil {
		return fail(http.StatusBadRequest, "body must be {\"locked\": true|false}")
	}
	m := cube.CmdLockControls(cube.Target{RFAddress: rf}, *req.Locked)
	ctx, cancel := writeContext(r, 2*time.Minute)
	defer cancel()
	unlock, err := s.lockSettings(ctx, rt)
	if err != nil {
		return err
	}
	defer unlock()
	res := rt.sendWrite(ctx, engine.Command{Key: "lock:" + rf.String(), Priority: engine.PriorityHigh, Target: rf, RoomID: c.RoomID, Wakeup: c.RoomID != 0, Lines: []cube.Message{m}})
	if err := s.commandError(rt, res, 0); err != nil {
		return err
	}
	rt.afterWrite()
	answer := rt.beginConfirm(&confirmWrite{what: writeLock, target: "device:" + rf.String(), source: "api", command: commandOf(ctx),
		want: map[string]any{fieldLocked: *req.Locked}}, []cube.RFAddress{rf})
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "discarded": res.Discarded, "budget": res.Budget, "confirmation": answer})
	return nil
}

// deleteRoom removes an empty room from the Cube's metadata. A room
// with devices, visible or hidden, is refused: the devices have to be
// moved first (updateDevice).
func (s *Server) deleteRoom(w http.ResponseWriter, r *http.Request) error {
	rt, err := s.cube(r)
	if err != nil {
		return err
	}
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id < 1 || id > 255 {
		return fail(http.StatusBadRequest, "bad room id %q", r.PathValue("id"))
	}
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Minute)
	defer cancel()
	unlock, err := s.lockStructureFree(ctx, rt)
	if err != nil {
		return err
	}
	defer unlock()
	md := rt.client.Snapshot().Metadata()
	if md == nil {
		return refuse(http.StatusServiceUnavailable, codeCubeNotConnectedYet)
	}
	if _, ok := rt.hidden().Room(md, uint8(id)); !ok {
		return refuse(http.StatusNotFound, codeRoomUnknown, id)
	}
	for _, d := range md.Devices {
		if int(d.RoomID) == id {
			return refuse(http.StatusConflict, codeRoomNotEmpty, id, d.RFAddress.String())
		}
	}
	cp := *md
	cp.Rooms = nil
	for _, room := range md.Rooms {
		if int(room.ID) != id {
			cp.Rooms = append(cp.Rooms, room)
		}
	}
	if err := s.writeMetadata(ctx, rt, &cp); err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "rooms": len(cp.Rooms)})
	return nil
}

func (s *Server) setRoomSetpoint(w http.ResponseWriter, r *http.Request) error {
	rt, err := s.cube(r)
	if err != nil {
		return err
	}
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id < 1 || id > 255 {
		return fail(http.StatusBadRequest, "bad room id %q", r.PathValue("id"))
	}
	md := rt.client.Snapshot().Metadata()
	if md == nil {
		return refuse(http.StatusServiceUnavailable, codeCubeNotConnectedYet)
	}
	room, ok := rt.hidden().Room(md, uint8(id))
	if !ok {
		return refuse(http.StatusNotFound, codeRoomUnknown, id)
	}
	// The device the room command names (cubeio.RoomAddressee): every
	// member of the room takes a room-flagged command whichever it names,
	// but the named device takes it too, whatever its room.
	addr, ok := cubeio.RoomAddressee(rt.client.Snapshot(), room.ID, rt.hidden())
	if !ok {
		return noThermostat(rt, http.StatusConflict, room.ID)
	}
	return s.setpoint(w, r, rt, cube.Target{RFAddress: addr, RoomID: room.ID, Room: true}, 0, fmt.Sprintf("room:%d", id))
}

func (s *Server) setpoint(w http.ResponseWriter, r *http.Request, rt *runtime, t cube.Target, target cube.RFAddress, key string) error {
	var req setpointRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		return fail(http.StatusBadRequest, "bad body: %v", err)
	}
	mode, err := cube.ParseMode(req.Mode)
	if err != nil {
		return refuse(http.StatusBadRequest, codeSetpointModeInvalid)
	}
	if mode == cube.ModeBoost && req.Temp == 0 {
		// The thermostats ignore the temperature of a boost: they open
		// their valves by their boost settings for their boost time and
		// then return to the mode they had (seen on hardware 2026-11-13,
		// docs/cube-protocol.md). The command still carries one; the
		// setpoint the device has keeps the line what it was.
		req.Temp = cube.TempOff
		if st, ok := rt.client.Snapshot().State(t.RFAddress); ok && st.Setpoint != nil {
			req.Temp = *st.Setpoint
		}
	}
	var until cube.Until
	if mode == cube.ModeVacation {
		if err := until.UnmarshalText([]byte(req.Until)); err != nil {
			return refuseSaying(http.StatusBadRequest, err.Error(), codeUntilInvalid)
		}
	}
	if !(mode == cube.ModeAuto && req.Temp == 0) {
		// the temperature as CmdSetTemperature checks it, with its code
		if _, err := cube.EncodeTemp(req.Temp); err != nil {
			return refuseSaying(http.StatusBadRequest, err.Error(), codeTempInvalid, "temp")
		}
	}
	m, err := cube.CmdSetTemperature(t, req.Temp, mode, until)
	if err != nil && mode == cube.ModeVacation {
		// the temperature checked, what is left is the end's encoding:
		// on the half hour, a date the protocol holds
		return refuseSaying(http.StatusBadRequest, err.Error(), codeUntilInvalid)
	}
	if err != nil {
		return fail(http.StatusBadRequest, "%v", err)
	}
	ctx, cancel := writeContext(r, 2*time.Minute)
	defer cancel()
	rt.setpointAsked(t) // a newer write than a waiting re-send to its room (resend.go)
	res := rt.sendWrite(ctx, engine.Command{Key: "setpoint:" + key, Priority: engine.PriorityHigh, Target: target, Lines: []cube.Message{m}})
	var roomCmd uint8
	if t.Room {
		roomCmd = t.RoomID
	}
	if err := s.commandError(rt, res, roomCmd); err != nil {
		return err
	}
	rt.afterWrite()
	if t.Room {
		rt.intend(t.RoomID, mode, req.Temp, until, s.roomNow()) // the room's intended state (drift.go)
	}
	answer := rt.setpointConfirm(ctx, t, target, cube.SetTemperature{Mode: mode, Setpoint: req.Temp, Until: until}, "api")
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "discarded": res.Discarded, "budget": res.Budget, "confirmation": answer})
	return nil
}

func (s *Server) getBackup(w http.ResponseWriter, r *http.Request) error {
	rt, err := s.cube(r)
	if err != nil {
		return err
	}
	var ntp []string
	if reply, err := rt.client.Send(r.Context(), cube.CmdGetNTP); err == nil {
		ntp = cube.ParseNTPServers(reply.Data)
	}
	f, err := backup.Take(rt.client.Snapshot(), ntp, s.opts.Version, time.Now(), rt.hidden())
	if err != nil {
		return backupNotTaken(err)
	}
	yaml := r.URL.Query().Get("format") == "yaml"
	data, err := f.Marshal(yaml)
	if err != nil {
		return fail(http.StatusInternalServerError, "backup: %v", err)
	}
	if yaml {
		w.Header().Set("Content-Type", "application/yaml")
		w.Header().Set("Content-Disposition", "attachment; filename="+f.DefaultName("yaml"))
	} else {
		w.Header().Set("Content-Type", "application/json")
	}
	w.Write(data)
	return nil
}

func (s *Server) events(w http.ResponseWriter, r *http.Request) error {
	rt, err := s.cube(r)
	if err != nil {
		return err
	}
	fl, ok := w.(http.Flusher)
	if !ok {
		return fail(http.StatusNotImplemented, "streaming not supported")
	}
	kind, err := kindOf(r)
	if err != nil {
		return err
	}
	ch := make(chan event, 64)
	p := principalOf(r)
	// Names are resolved as each event is written, for this caller's
	// language (labels.go); a nil set resolves nothing.
	ls := s.streamLabels(r, p)
	sub := &subscriber{user: p.userID(), audit: p.has("audit"), bound: p.throughIntegration(), holds: heldNeeds(p), withheld: p.withheld, kind: kind, gone: make(chan struct{})}
	// The last id the client read: the browser's own retry sends the
	// header, a client that opens a new stream (the web UI, with a fresh
	// ticket) the parameter; the header is the newer of the two.
	last := r.Header.Get("Last-Event-ID")
	if last == "" {
		last = r.URL.Query().Get("last_event_id")
	}
	if last != "" && !sub.bound {
		// What its user is told now, read before the lock (resume.go,
		// subscriber.told).
		sub.told = s.toldKinds(r.Context(), sub.user)
	}
	// Taken before the answer's headers, so that a nudge reaches every
	// stream whose caller has its answer (streamNudge).
	nudged := s.streamNudge.wait()
	// Asked again after that: a mode switched on since api let the
	// request in may have nudged before.
	if s.streamShut(r, p) {
		return refuse(http.StatusServiceUnavailable, codeMaintenance)
	}
	// The replay and the subscription under one lock, so that no event
	// falls between them; head is the id of the newest event so far.
	rt.subsMu.Lock()
	replay, resumed := rt.since(last, sub)
	head := rt.streamID(rt.seq)
	rt.subs[ch] = sub
	rt.subsMu.Unlock()
	defer func() {
		rt.subsMu.Lock()
		delete(rt.subs, ch)
		rt.subsMu.Unlock()
	}()
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	// nginx would hold the stream back until its buffer is full; this
	// header switches that off, and Caddy streams on its own.
	w.Header().Set("X-Accel-Buffering", "no")
	w.WriteHeader(http.StatusOK)
	ls.reset()
	// write writes a published event; a heating unit's line only where the
	// caller sees the unit now.
	write := func(ev event) {
		if isUnitLine(ev) {
			var ok bool
			if ev, ok = s.unitLineFor(r, p, ls, ev); !ok {
				return
			}
		}
		writeEvent(w, ls.labelEvent(rt, ev), rt.streamID(ev.seq))
	}
	if resumed {
		for _, ev := range replay {
			write(ev)
		}
	} else {
		if last != "" {
			// Too old, from before a restart, or not ours: what came
			// since is lost, so the client starts over.
			writeEvent(w, event{Kind: "resync", Source: "system", Level: "info", Time: time.Now()}, "")
		}
		// Current state first, so a client needs no separate fetch; the
		// last of it carries the newest id, where a reconnection resumes.
		devs := s.devicesOf(rt, kind)
		for i, d := range devs {
			id := ""
			if i == len(devs)-1 {
				id = head
			}
			writeEvent(w, ls.labelEvent(rt, event{Kind: "state", Device: d.RFAddress, State: d, Time: time.Now()}), id)
		}
	}
	fl.Flush()
	keep := time.NewTicker(time.Duration(s.streamKeepAlive.Load()))
	defer keep.Stop()
	// keepAlive asks whether the caller would be let in now, and sends
	// the keep-alive where it would: false where the stream ends. A
	// stream outlives neither a key revoked nor the first user of an
	// open server (auth.go), nor a key's list of addresses narrowed past
	// the stream's (AP KeyLife v1.3, D44-A).
	keepAlive := func() bool {
		q, ok := s.streamAdmitted(r, p)
		if ok && s.streamShut(r, q) {
			ok = false
		}
		if !ok {
			s.log.Info("event stream ended: its caller is not let in any more", "cube", rt.cubeSerial(), "remote", s.clientIP(r))
			return false
		}
		// What the caller holds now: a maximum narrowed, or a capability
		// marked as needing a second factor, while the stream runs holds
		// back what it no longer reads, as at the subscriptions
		// (admitPush), and a session marked since gets it.
		audit, holds := q.has("audit"), heldNeeds(q)
		ls.refreshLanguage(q.userID())
		ls.reset()
		rt.subsMu.Lock()
		sub.audit, sub.holds, sub.withheld = audit, holds, q.withheld
		rt.subsMu.Unlock()
		fmt.Fprint(w, ": keep-alive\n\n")
		fl.Flush()
		return true
	}
	// The stream ends with the server's run too, so that a stop does not
	// wait out the HTTP server's grace for a client that stays.
	stopped := s.runContext().Done()
	for {
		select {
		case <-r.Context().Done():
			return nil
		case <-stopped:
			return nil
		case ev := <-ch:
			write(ev)
			fl.Flush()
		case <-sub.gone:
			// Fell behind: the events still queued go out, then the
			// stream ends, and the client's reconnection resumes.
			for {
				select {
				case ev := <-ch:
					write(ev)
					continue
				default:
				}
				break
			}
			fl.Flush()
			s.log.Info("event stream ended: its client fell behind", "cube", rt.cubeSerial(), "remote", s.clientIP(r))
			return nil
		case <-keep.C:
			if !keepAlive() {
				return nil
			}
		case <-nudged:
			nudged = s.streamNudge.wait()
			if !keepAlive() {
				return nil
			}
		}
	}
}

// A nudge wakes each of its waiters once at each call of nudge: a waiter
// keeps the channel wait gave it until it is closed and takes the next
// one then, so that a call while it was busy is not lost, and calls
// until it takes the next one are one wake, its work after them. The
// zero nudge is ready to use.
type nudge struct {
	mu   sync.Mutex
	wake chan struct{} // closed at the next nudge; nil while no one waits
}

// wait returns a channel closed at the next call of nudge.
func (n *nudge) wait() <-chan struct{} {
	n.mu.Lock()
	defer n.mu.Unlock()
	if n.wake == nil {
		n.wake = make(chan struct{})
	}
	return n.wake
}

// nudge wakes every waiter.
func (n *nudge) nudge() {
	n.mu.Lock()
	defer n.mu.Unlock()
	if n.wake != nil {
		close(n.wake)
		n.wake = nil
	}
}

// writeEvent writes an event to a stream, with its id where it has one.
func writeEvent(w http.ResponseWriter, ev event, id string) {
	data, _ := json.Marshal(ev)
	if id != "" {
		fmt.Fprintf(w, "id: %s\n", id)
	}
	fmt.Fprintf(w, "event: %s\ndata: %s\n\n", ev.Kind, data)
}
