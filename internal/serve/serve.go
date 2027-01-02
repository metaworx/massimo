// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

// Package serve is the server as massimo serve runs it, for a program to
// start: Open builds an Instance from a Config (the certificate source,
// the store of the data directory, the Cubes of the store and the
// settings file, the server and its listener), and Run serves until its
// context ends, then closes the store. A program embedding the server
// calls these two, as the command does.
//
// What only a process of its own has stays in the command: the flags and
// their help, the log file and level, the signals, the service manager,
// the settings file's reloader and SIGHUP, the restart, reboot and
// update helpers (given here as the server's options they are), the
// configuration view and the exit codes.
package serve

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"go.metaworx.ch/massimo/internal/announce"
	"go.metaworx.ch/massimo/internal/applink"
	"go.metaworx.ch/massimo/internal/certs"
	"go.metaworx.ch/massimo/internal/engine"
	"go.metaworx.ch/massimo/internal/env"
	"go.metaworx.ch/massimo/internal/push"
	"go.metaworx.ch/massimo/internal/server"
	"go.metaworx.ch/massimo/internal/serverbackup"
	"go.metaworx.ch/massimo/internal/store"
)

// stopGrace is how long Run waits for the server to stop, taking the
// backups of the changes pending (5 s at most, server's backupsAtStop)
// and writing the log's pending events, before the store closes under
// it; a check of the box's certificate under way has the same time.
const stopGrace = 10 * time.Second

// Config is what a server is started with.
type Config struct {
	// Listen is the API's address, such as 127.0.0.1:8099; port 0 takes
	// a free one, which Instance.Addr gives.
	Listen string
	// Addr serves this one Cube (host[:port]) instead of the configured
	// ones, without the store: massimo.db is neither opened nor
	// created, and nothing is written.
	Addr string
	// DataDir holds massimo.db and the certificates of TLS.
	DataDir string
	// Version is the build's version, for the store and the API.
	Version string
	// SettingsFile names the settings file the environment was read
	// from, for the log; the Cubes of the file are read from the
	// environment (FileCubes).
	SettingsFile string
	// SettingsNotes are the notes on the settings file the start read,
	// their texts, which the log's settings_read says after the start's
	// server_started (server.Options.SettingsNotes).
	SettingsNotes []string
	// Serial is the Cube chosen with -sn or MASSIMO_CUBE_SN, which the
	// per-Cube variables are read for; SerialGiven says it came from
	// -sn, and then that Cube alone is served.
	Serial      string
	SerialGiven bool
	// Proxies are the proxy listeners for this run, each an address,
	// <serial>=<address>, or off; none takes each Cube's proxy address,
	// and :62910 for a single Cube without one.
	Proxies []string
	// ProxySerial is the serial in discovery replies for this run,
	// instead of the Cube's.
	ProxySerial string
	// ShowHidden shows the hidden devices in the API and to proxy
	// clients.
	ShowHidden bool
	// Token is the API token (MASSIMO_API_TOKEN); with the store it
	// becomes the owner's key, without one it is the only one.
	Token string
	// PollInterval, RefreshInterval and DiscoverInterval win over the
	// store's settings for this run where they are set, 0 included
	// (never, or only on request: a PollInterval of 0 or less polls
	// never); nil takes the store's setting, else
	// server.DefaultPollInterval and the others.
	PollInterval, RefreshInterval, DiscoverInterval *time.Duration
	// StaleAfter wins over the store's stale_after and stale_after_wall
	// for this run where it is set; 0 takes view.StaleAfter and
	// view.StaleAfterWall. Tests make a device stale with a
	// short one.
	StaleAfter *time.Duration
	// CubeHold is how long a Cube's lost connection is held open
	// (server.Options.CubeHold): 0 is the default, negative none.
	CubeHold time.Duration
	// DiscoveryTargets are sent the discovery requests instead of the
	// broadcast, each host:port.
	DiscoveryTargets []string
	// DiscoveryListen is the local address of the discovery socket, for
	// the searches and the proxy's answers, instead of UDP 23272, the
	// only port the Cubes answer to and the original software asks; for
	// tests, with DiscoveryTargets.
	DiscoveryListen string
	// NoBackupCatchUp leaves a scheduled server backup missed while the
	// server was down to the next daily time
	// (server.Options.ServerBackupNoCatchUp); for tests.
	NoBackupCatchUp bool
	// discoveryWait is how long a search waits for answers
	// (server.Options.DiscoveryWait), for the tests, whose fake Cubes
	// answer at once; 0 is server.DefaultDiscoveryWait.
	discoveryWait time.Duration
	// addressWatch stands in for addressWatchEvery in the tests; 0 is that.
	addressWatch time.Duration
	// lookupHost looks up the hosts of the plain MASSIMO_CUBE_ADDRESS
	// and of the store's Cubes where they are not the same as written
	// (PlainRow), for the tests, which answer without the network; nil
	// is the system's resolver.
	lookupHost HostLookup
	// TLS is the public certificate of the listener; the zero value has
	// none, and the port presents the box's own.
	TLS TLS
	// HSTSDays is how long browsers are told to use https:// for the
	// host, on a connection that showed the public certificate; 0 sends
	// max-age=0, which clears it.
	HSTSDays int
	// PlainHTTP names the callers answered in plain HTTP beside this
	// computer itself and the trusted proxies (server.ParsePlainHTTP).
	PlainHTTP server.PlainHTTP
	// NoPlainHTTP refuses plain HTTP from this computer itself too, and
	// from its own addresses: the server on a phone, whose port every app
	// of the phone can reach (app/core). No setting of the command line or
	// of the environment sets it.
	NoPlainHTTP bool
	// TrustedProxies are the reverse proxies whose headers name the
	// client (server.ParseTrustedProxies).
	TrustedProxies []netip.Prefix
	// ProxyCerts are the certificate files of the reverse proxies
	// (certs.ParseProxyCerts), which the signed answer names through a
	// trusted one.
	ProxyCerts []string
	// AllowedHosts are the names an open server answers to besides its
	// own (MASSIMO_ALLOWED_HOSTS, server.ParseAllowedHosts).
	AllowedHosts string
	// LAN and ProxyLAN are the addresses of the home network
	// MASSIMO_LAN_ADDRESSES and MASSIMO_PROXY_LAN_ADDRESS name
	// (applink.ParseHosts), the box's and the reverse proxy's.
	LAN, ProxyLAN []applink.Host
	// Update, Restart and Reboot are what the API's update, restart and
	// reboot do; a program embedding the server leaves them empty, and
	// the API then offers none of them.
	Update  server.UpdateOptions
	Restart server.RestartOptions
	Reboot  server.RebootOptions
	// Install says how the server was installed (server.Options.Install).
	Install string
	// LogAttrs are added to the first log line, "api listening", after
	// the restart and the reboot: the command's sighup.
	LogAttrs []any
	// Deliverers take the users' notifications beside Web Push: an app
	// embedding the server shows them itself, with push.Local.
	Deliverers []push.Deliverer
	// Announce announces the server on the LAN by mDNS once it listens,
	// until it stops; off in the zero value.
	Announce Announce
	// KeyInBackups puts the key file, identity.key, into the server's
	// backups (serve -key-in-backups; server.Options.KeyInBackups).
	KeyInBackups bool
	// NoMaintenanceSwitch takes the maintenance mode's switch off the page
	// (server.Options.NoMaintenanceSwitch): the server on a phone.
	NoMaintenanceSwitch bool
	// AppContractMin is server.Options.AppContractMin: a test server's
	// hidden override of the app contract version /healthz names.
	AppContractMin int
	// Logger takes the log; nil is slog.Default().
	Logger *slog.Logger
}

// Announce says whether and how the server announces itself on the LAN
// (internal/announce). A server without a store has no node, and
// announces nothing.
type Announce struct {
	// On is the announcement given by -announce or MASSIMO_ANNOUNCE;
	// with Auto, the store's setting announce decides instead (open).
	On bool
	// Auto leaves it to the setting, auto where it is none: on unless the
	// server listens on a loopback address.
	Auto bool
	// FixedBy names what gave On where Auto is off: -announce or
	// MASSIMO_ANNOUNCE, for the settings' fixed_by.
	FixedBy string
	// Name is the instance name; "" takes the box's host name.
	Name string
	// Version is the TXT record's v, the build's version alone, such as
	// v0.12.0.
	Version string
	// PublicURL is the TXT record's url where the clients reach the API
	// at another address than the server's own (MASSIMO_PUBLIC_URL).
	PublicURL string
}

// allowedHosts are the names an open server answers to besides its own:
// MASSIMO_ALLOWED_HOSTS and the host of MASSIMO_PUBLIC_URL, which the
// announcement gives the clients.
func allowedHosts(cfg Config) []string {
	names := server.ParseAllowedHosts(cfg.AllowedHosts)
	if u, err := url.Parse(cfg.Announce.PublicURL); err == nil && u.Hostname() != "" {
		names = append(names, server.ParseAllowedHosts(u.Hostname())...)
	}
	return names
}

// announceSetting is the announcement the store's setting asks for:
// on, off, or auto, on unless the server listens on a loopback address.
// A value that is none of them is logged and taken as auto; without a
// store the server announces nothing anyway.
func announceSetting(ctx context.Context, st *store.Store, listen string, log *slog.Logger) bool {
	v := store.AnnounceAuto
	if st != nil {
		s, err := st.SettingString(ctx, store.AnnounceKey)
		switch {
		case err != nil:
			log.Warn("setting ignored", "key", store.AnnounceKey, "error", err)
		case s == store.AnnounceOn, s == store.AnnounceOff:
			v = s
		case s != "" && s != store.AnnounceAuto:
			log.Warn("setting ignored", "key", store.AnnounceKey, "value", s, "want", "auto, on or off")
		}
	}
	switch v {
	case store.AnnounceOn:
		return true
	case store.AnnounceOff:
		return false
	}
	return !LoopbackListen(listen)
}

// LoopbackListen says whether the listen address is reachable from this
// machine alone: localhost or a loopback address.
func LoopbackListen(listen string) bool {
	host := ListenHost(listen)
	if strings.EqualFold(host, "localhost") {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

// browseHomeAssistant asks the LAN for Home Assistant; a test replaces
// it, so that no test reaches the network.
var browseHomeAssistant = announce.BrowseHomeAssistant

// browseServers asks the LAN for the massimo servers beside each
// discovery run (server.Options.BrowseServers); the tests replace it
// (TestMain), so that none reaches the network.
var browseServers = announce.Browse

// findIntegrations is the server's look at the LAN for integrations:
// Home Assistant's zeroconf records, two seconds of answers.
func findIntegrations(ctx context.Context) ([]server.FoundIntegration, error) {
	found, err := browseHomeAssistant(ctx, 2*time.Second)
	if err != nil {
		return nil, err
	}
	out := []server.FoundIntegration{}
	for _, f := range found {
		if !store.ValidInstanceID(f.UUID) {
			continue
		}
		out = append(out, server.FoundIntegration{Kind: store.KindHomeAssistant, Name: f.Name, InstanceID: f.UUID, Location: f.Location,
			URL: f.InternalURL, Version: f.Version, Address: f.From.String()})
	}
	return out, nil
}

// startAnnounce starts the responder; a test replaces it, so that no
// test reaches the network. joined is closed once an interface takes the
// announcement (announce.Responder.Joined).
var startAnnounce = func(ctx context.Context, svc announce.Service, log *slog.Logger) (joined <-chan struct{}, stop func(), err error) {
	r, err := announce.Start(ctx, svc, log)
	if err != nil {
		return nil, nil, err
	}
	return r.Joined(), r.Stop, nil
}

// Instance is a server opened and not yet stopped.
type Instance struct {
	cfg   Config
	log   *slog.Logger // serve's own lines, source system
	root  *slog.Logger // the logger the parts get, each with its source
	src   *certs.ByName
	st    *store.Store // nil with Config.Addr
	srv   *server.Server
	ln    net.Listener
	cubes []server.CubeConfig

	release sync.Once // the listener and the store, by Run's end or Close
}

// Open makes the certificate source, opens the store, seeds it from the
// settings file, resolves the Cubes and the proxy listeners, creates the
// server and opens its listener. The server does not run yet: Run
// starts it; an instance that is not run is released with Close.
func Open(ctx context.Context, cfg Config) (*Instance, error) {
	log := cfg.Logger
	if log == nil {
		log = slog.Default()
	}
	// Every line says whose it is (AP OneLog, Block 3): serve's own are
	// the system's, and each part gets the logger with its source.
	// The public certificate's source is made before the store opens, so
	// that what the flags refuse is refused before either; the box's own
	// needs the store's keys and node, so it is made once the store is
	// open.
	tlsLog := log.With("source", "tls")
	public, err := publicSource(cfg.TLS, cfg.DataDir, tlsLog)
	if err != nil {
		return nil, err
	}
	stLog := log.With("source", "store")
	st, err := openStore(cfg, stLog)
	if err != nil {
		return nil, err
	}
	var src *certs.ByName
	box, err := identityOf(st, cfg.DataDir, tlsLog)
	if err == nil {
		src, err = tlsSource(public, cfg.TLS, cfg.Listen, cfg.DataDir, box, tlsLog)
	}
	var inst *Instance
	if err == nil {
		inst, err = open(ctx, cfg, log, src, st)
	}
	if err != nil {
		if st != nil {
			closeStore(st, stLog)
		}
		return nil, err
	}
	return inst, nil
}

// open is Open once the store is open.
func open(ctx context.Context, cfg Config, root *slog.Logger, src *certs.ByName, st *store.Store) (*Instance, error) {
	log := root.With("source", "system")
	// The values given win for this run, and GET /api/v1/settings names
	// their flags; otherwise the store's settings.
	poll, refresh, discover := server.DefaultPollInterval, server.DefaultRefreshInterval, server.DefaultDiscoverInterval
	var staleAfter, staleAfterWall time.Duration
	fixedBy := map[string]string{}
	for _, d := range []struct {
		key   string
		flag  string
		given *time.Duration
		v     *time.Duration
	}{{store.PollIntervalKey, "-poll", cfg.PollInterval, &poll}, {store.RefreshIntervalKey, "-refresh", cfg.RefreshInterval, &refresh},
		{store.DiscoverIntervalKey, "-discover-interval", cfg.DiscoverInterval, &discover}, {store.StaleAfterKey, "-stale-after", cfg.StaleAfter, &staleAfter},
		{store.StaleAfterWallKey, "-stale-after", cfg.StaleAfter, &staleAfterWall}} {
		if d.given != nil {
			*d.v = *d.given
			fixedBy[d.key] = d.flag
			continue
		}
		if st == nil {
			continue
		}
		if v, ok, err := st.SettingDuration(ctx, d.key); err != nil {
			log.Warn("setting ignored", "key", d.key, "error", err)
		} else if ok {
			*d.v = v
		}
	}
	if cfg.PollInterval != nil && *cfg.PollInterval <= 0 {
		poll = -1 // never, where the server takes 0 for its default
	}

	// The duty cycle's hold (AP LegacyLogs, D143-A) has no flag.
	var queue engine.Options
	if st != nil {
		if v, ok, err := st.SettingDuration(ctx, store.DutyWaitKey); err != nil {
			log.Warn("setting ignored", "key", store.DutyWaitKey, "error", err)
		} else if ok {
			queue.DutyWait = v
		}
	}

	if cfg.Announce.Auto {
		cfg.Announce.On = announceSetting(ctx, st, cfg.Listen, log)
	}

	su, err := setupCubes(ctx, st, cfg, log)
	if err != nil {
		return nil, err
	}
	var find func(context.Context) ([]server.FoundIntegration, error)
	if cfg.Announce.On && st != nil {
		// The server present on the LAN looks for the integrations there.
		find = findIntegrations
	}
	srv := server.New(server.Options{Cubes: su.cubes, Token: cfg.Token, PollInterval: poll, CubeHold: cfg.CubeHold, RefreshInterval: refresh, DiscoverInterval: discover, DiscoveryTargets: cfg.DiscoveryTargets, DiscoveryAddr: cfg.DiscoveryListen, DiscoveryWait: cfg.discoveryWait, Logger: root, Version: cfg.Version, Proxy: su.listeners, ShowHidden: cfg.ShowHidden,
		Store: st, Queue: queue, FileCubes: su.fileCubes, SettingsFile: cfg.SettingsFile, SettingsNotes: cfg.SettingsNotes, StaleAfter: staleAfter, StaleAfterWall: staleAfterWall, SettingsFixedBy: fixedBy, ProxyFixed: len(cfg.Proxies) > 0, Update: cfg.Update, TLS: src, HSTSDays: cfg.HSTSDays, PlainHTTP: cfg.PlainHTTP, NoPlainHTTP: cfg.NoPlainHTTP, TrustedProxies: cfg.TrustedProxies, ProxyCerts: cfg.ProxyCerts, PublicURL: cfg.Announce.PublicURL, AllowedHosts: allowedHosts(cfg), LAN: cfg.LAN, ProxyLAN: cfg.ProxyLAN,
		Restart: cfg.Restart, Reboot: cfg.Reboot, Install: cfg.Install, KeyInBackups: cfg.KeyInBackups, NoMaintenanceSwitch: cfg.NoMaintenanceSwitch, AppContractMin: cfg.AppContractMin, Deliverers: cfg.Deliverers, FindIntegrations: find, BrowseServers: browseServers,
		BackupTLSFiles:        func() []serverbackup.TLSFile { return BackupTLSFiles(cfg.TLS, cfg.DataDir, cfg.KeyInBackups) },
		RestoreTLSPlace:       func() serverbackup.TLSPlace { return RestoreTLSPlace(cfg.TLS, cfg.DataDir) },
		CheckBoxCert:          func() { src.CheckBox(time.Now()) },
		ServerBackupNoCatchUp: cfg.NoBackupCatchUp,
		Announce:              server.AnnounceState{On: cfg.Announce.On && st != nil, FixedBy: cfg.Announce.FixedBy, Loopback: LoopbackListen(cfg.Listen)}})
	// An error of the box's state, such as a port taken, names its
	// setting as the start's checks name theirs (cmd/massimo).
	ln, err := net.Listen("tcp", cfg.Listen)
	if err != nil {
		return nil, fmt.Errorf("serve: -listen or MASSIMO_LISTEN: %w", err)
	}
	srv.SetAPIAddr(ln.Addr()) // System Info's interfaces
	return &Instance{cfg: cfg, log: log, root: root, src: src, st: st, srv: srv, ln: ln, cubes: su.cubes}, nil
}

// Addr is the address the API listens on, its port the one taken where
// Config.Listen asked for port 0.
func (i *Instance) Addr() string { return i.ln.Addr().String() }

// Server is the server, for the hooks a program adds before Run: the
// reloader, the configuration view.
func (i *Instance) Server() *server.Server { return i.srv }

// Store is the store, nil with Config.Addr.
func (i *Instance) Store() *store.Store { return i.st }

// Run serves the API and every Cube until ctx ends, then closes the
// store: once the server has stopped, taken the automatic backup of
// each Cube with a change pending and written the log's pending events,
// or after a grace of ten seconds. An instance runs once.
func (i *Instance) Run(ctx context.Context) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	defer i.Close()
	for _, c := range i.cubes {
		i.log.Info("serving cube", "serial", c.Serial, "addr", c.Addr, "from", c.Source)
	}
	auth := any(i.cfg.Token != "")
	if i.st != nil {
		auth = i.srv.AuthMode()
	}
	restart := i.cfg.Restart.By
	if restart == "" {
		restart = "none"
	}
	attrs := append([]any{"addr", i.Addr(), "auth", auth, "restart", restart, "reboot", rebootAttr(i.cfg.Reboot)}, i.cfg.LogAttrs...)
	hs, port := portServer(i.ln, i.src, i.srv.Handler())
	cs := i.src.Status()
	attrs = append(attrs, "tls", cs.Source, "names", strings.Join(cs.Names, ","), "expires", cs.NotAfter.Format(time.RFC3339), "fingerprint", cs.Fingerprint)
	own := i.src.Box().Status()
	if i.src.Public() != nil {
		attrs = append(attrs, "hsts_days", i.cfg.HSTSDays, "box_fingerprint", own.Fingerprint)
	}
	if own.CAFingerprint != "" {
		attrs = append(attrs, "ca", own.CAFingerprint)
	}
	plain := i.cfg.PlainHTTP.String()
	if i.cfg.NoPlainHTTP {
		plain = "none"
	}
	attrs = append(attrs, "plain_http", plain)
	if len(i.cfg.ProxyCerts) > 0 {
		attrs = append(attrs, "proxy_certs", strings.Join(i.cfg.ProxyCerts, ","))
	}
	if i.st != nil {
		attrs = append(attrs, "data", i.st.Dir(), "node", i.st.NodeID())
	} else {
		attrs = append(attrs, "store", "none (-addr)")
	}
	i.log.Info("api listening", attrs...)
	defer i.publishAPI()()
	if i.cfg.Announce.On {
		defer i.announce(ctx)()
	}
	if a, ok := i.src.Public().(*certs.ACME); ok && i.cfg.TLS.HTTP != "" {
		// The plain helper: the HTTP-01 challenge and a redirect to
		// https://; serving it is what lets the manager use HTTP-01.
		hln, err := net.Listen("tcp", i.cfg.TLS.HTTP)
		if err != nil {
			return fmt.Errorf("serve: -tls-http or %s: %w", env.TLSHTTP, err)
		}
		i.log.Info("http helper listening", "addr", hln.Addr().String(), "for", "the ACME HTTP-01 challenge and the redirect to https://")
		go func() {
			if err := serveHTTP(ctx, &http.Server{Handler: a.HTTPHandler()}, hln); err != nil {
				i.log.Error("http helper", "error", err)
			}
		}()
	}
	runDone := make(chan struct{})
	go func() { i.srv.Run(ctx); close(runDone) }()
	go certs.Watch(ctx, i.src, certWatch)
	// Ends at once where the certificate is renewed for no address, as that
	// of serve on a box is.
	go certs.WatchAddresses(ctx, i.src, cmp.Or(i.cfg.addressWatch, addressWatchEvery))
	err := serveHTTP(ctx, hs, port)
	// The store is closed when this returns; the server's run writes the
	// log's pending events first. A check of the box's certificate, which
	// writes into the data directory, ends first too.
	cancel()
	checked := i.src.Stop()
	grace, done := context.WithTimeout(context.Background(), stopGrace)
	defer done()
	select {
	case <-runDone:
	case <-grace.Done():
		i.log.Warn("the server did not stop within 10s: the store closes under it, and what it writes from now on is lost")
	}
	select {
	case <-checked:
	case <-grace.Done():
		select {
		case <-checked: // ended while the run took the grace
		default:
			i.log.Warn("tls: the server certificate's check did not end within 10s; the server stops without it")
		}
	}
	return err
}

// announce starts the announcement on the LAN, which ends with ctx, and
// returns what waits for its goodbye. A responder that cannot start (the
// port refused) is a warning, and the server runs unannounced. So is one
// that no interface takes yet (no multicast, or no network so far); a
// line follows once one does.
func (i *Instance) announce(ctx context.Context) (wait func()) {
	if i.st == nil {
		i.log.Info("not announced on the LAN", "reason", "no store (-addr), so no node")
		return func() {}
	}
	_, p, _ := net.SplitHostPort(i.Addr())
	port, err := strconv.ParseUint(p, 10, 16)
	if err != nil {
		i.log.Warn("not announced on the LAN", "error", fmt.Errorf("the listener's port %q: %w", p, err))
		return func() {}
	}
	name := i.cfg.Announce.Name
	if name == "" {
		name, _ = os.Hostname()
	}
	location, _ := os.Hostname()
	if i.cfg.Announce.Name != "" {
		location = i.cfg.Announce.Name
	}
	st := i.st
	svc := announce.Service{Instance: name, Port: uint16(port), Node: st.NodeID(), Version: i.cfg.Announce.Version, Location: location,
		URL:          func() string { return cmp.Or(i.cfg.Announce.PublicURL, i.srv.ProxiedURL()) },
		Registration: func() bool { return st.IntegrationRequests(context.Background()) }}
	// A client that found the server connects to an address, which the
	// box's own certificate answers.
	if src := i.src; src != nil {
		svc.Fingerprint = func() string { return src.Box().Status().Fingerprint }
	}
	joined, stop, err := startAnnounce(ctx, svc, i.root.With("source", "announce"))
	if err != nil {
		i.log.Warn("not announced on the LAN", "error", err)
		return func() {}
	}
	said := func() {
		i.log.Info("announced on the LAN", "service", announce.ServiceType, "name", announce.InstanceName(name), "port", port)
	}
	select {
	case <-joined:
		said()
		return stop
	default:
	}
	i.log.Warn("not announced on the LAN", "error", announce.ErrNoInterface, "retry", "until an interface joins")
	ended, waited := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(waited)
		select {
		case <-joined:
			said()
		case <-ended:
		}
	}()
	return func() {
		close(ended)
		<-waited
		stop()
	}
}

// Close releases an instance that was not run: its listener and its
// store. Once Run has returned, it does nothing.
func (i *Instance) Close() error {
	var err error
	i.release.Do(func() {
		if err = i.ln.Close(); errors.Is(err, net.ErrClosed) {
			err = nil // closed by the shutdown already
		}
		if i.st != nil {
			closeStore(i.st, i.root.With("source", "store"))
		}
	})
	return err
}

// openStore opens the store of the data directory, or, with Config.Addr,
// none: such a run serves one Cube for this run only and writes nothing,
// not even the found Cubes. Its error names the setting of the
// directory, whose store it is, but for a store refused
// (store.ErrRefused), whose text says what to do: install the newer
// release again, or downgrade the store; the directory is the right one.
func openStore(cfg Config, log *slog.Logger) (*store.Store, error) {
	if cfg.Addr != "" {
		return nil, nil
	}
	st, err := store.Open(cfg.DataDir, store.Options{Version: cfg.Version, Logger: log})
	if errors.Is(err, store.ErrRefused) {
		return nil, fmt.Errorf("serve: %w", err)
	}
	if err != nil {
		return nil, fmt.Errorf("serve: -data or %s: %w", env.DataVar, err)
	}
	return st, nil
}

// closeStore closes the store and says so, or says why massimo.db alone
// is behind: Close brings the WAL into the file first.
func closeStore(st *store.Store, log *slog.Logger) {
	if err := st.Close(); err != nil {
		log.Error("store not closed cleanly", "path", st.File(), "error", err)
		return
	}
	log.Info("store closed", "path", st.File())
}

// rebootAttr is the reboot in the first log line: who reboots, off
// while the owner's switch is, no-helper while one is missing, none
// where nobody can.
func rebootAttr(o server.RebootOptions) string {
	switch {
	case o.By == "":
		return "none"
	case !o.Allowed:
		return "off"
	case o.Helper != nil && o.Helper() != "":
		return "no-helper"
	}
	return o.By
}
