// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"net"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"

	"go.metaworx.ch/massimo/internal/announce"
	"go.metaworx.ch/massimo/internal/applink"
	"go.metaworx.ch/massimo/internal/certs"
	"go.metaworx.ch/massimo/internal/cubelan"
	"go.metaworx.ch/massimo/internal/env"
	"go.metaworx.ch/massimo/internal/install"
	"go.metaworx.ch/massimo/internal/logfile"
	"go.metaworx.ch/massimo/internal/password"
	"go.metaworx.ch/massimo/internal/serve"
	"go.metaworx.ch/massimo/internal/server"
	"go.metaworx.ch/massimo/internal/update"
)

// emptyToken returns the index of the argument after the first -token
// given an empty value that is followed by something other than a flag of
// fs or a request for help, and -1 where there is none. A blank value
// counts as empty, and so does a lone = in the argument after -token,
// which is what "-token = <value>" gives it.
func emptyToken(fs *flag.FlagSet, args []string) int {
	for i, a := range args {
		name, value, joined := strings.Cut(a, "=")
		if name != "-token" && name != "--token" {
			continue
		}
		next := i + 1
		if !joined {
			if next == len(args) {
				continue
			}
			value = args[next]
			if value == "=" {
				value = ""
			}
			next++
		}
		if strings.TrimSpace(value) != "" || next == len(args) {
			continue
		}
		flagName, _, _ := strings.Cut(strings.TrimPrefix(strings.TrimPrefix(args[next], "-"), "-"), "=")
		if !strings.HasPrefix(args[next], "-") || fs.Lookup(flagName) == nil && flagName != "h" && flagName != "help" {
			return next
		}
	}
	return -1
}

// runServe starts the HTTP API over every configured Cube.
func runServe(args []string) error {
	fs := flag.NewFlagSet("serve", flag.ContinueOnError)
	listenDefault := os.Getenv("MASSIMO_LISTEN")
	if listenDefault == "" {
		listenDefault = "127.0.0.1:8099"
	}
	listen := fs.String("listen", listenDefault, "address to listen on (default MASSIMO_LISTEN, else 127.0.0.1:8099)")
	addr := fs.String("addr", "", "serve this one Cube (host[:port]) instead of the configured ones, for this run and without the store: massimo.db is neither opened nor created, and nothing is written")
	poll := fs.Duration("poll", server.DefaultPollInterval, "how often to ask each Cube for its device list, which costs no radio time (0 = never, as for tests; default the store's poll_interval, else 10s)")
	refresh := fs.Duration("refresh", server.DefaultRefreshInterval, "how often to reconnect to each Cube to re-read everything it holds (0 = never; default the store's refresh_interval, else 6h)")
	cubeHold := fs.Duration("cube-hold", cubelan.DefaultHold, "how long a Cube's lost connection is held open, so that it resumes on the same session when the network is back, before serve connects anew, which a Cube that still holds the old session refuses (0 = not at all; with -poll 0 nothing is held)")
	staleAfter := fs.Duration("stale-after", 0, "mark a thermostat stale once its entry has not changed for this long, radiator and wall thermostats alike (default the store's stale_after and stale_after_wall, else 50h and 24h); short values are for tests")
	discoverEvery := fs.Duration("discover-interval", server.DefaultDiscoverInterval, "how often to look for Cubes on the LAN, with a first run at the start (0 = only on request through the API; default the store's discover_interval, else 30m)")
	var discoverTargets []string
	fs.Func("discover-target", "send discovery requests to this host[:port] instead of broadcasting (repeatable; for another subnet, or a fake Cube's -discovery)", func(v string) error {
		if _, _, err := net.SplitHostPort(v); err != nil {
			v = net.JoinHostPort(v, "23272")
		}
		discoverTargets = append(discoverTargets, v)
		return nil
	})
	discoverListen := fs.String("discover-listen", "", "the local address of the discovery socket, for the searches and the proxy's answers, instead of :23272, the only port the Cubes answer to and the original software asks; for tests, with -discover-target (a fake Cube's -discovery answers to any port)")
	backupCatchUp := fs.Bool("backup-catch-up", true, "make a scheduled server backup missed while the server was down five minutes after the start; false leaves it to the next daily time, for tests, whose fresh store has missed every run")
	token := fs.String("token", "", "API token required as Bearer token (default MASSIMO_API_TOKEN; empty = no authentication)")
	logPath := fs.String("log", os.Getenv("MASSIMO_LOG"), "append the log (connections, commands, device state changes) to this file as well as stderr, made 0640 (default MASSIMO_LOG)")
	logLevelFlag := fs.String("log-level", os.Getenv(env.LogLevel), "log at this level and above: "+logLevelNames+" (default "+env.LogLevel+", else info)")
	var logFormats logFormatFlags
	fs.StringVar(&logFormats.general, "log-format", os.Getenv(env.LogFormat), "the log's format on stderr and in the -log file alike: "+logFormatNames+"; -log-file-format and -log-process-format win over it (default "+env.LogFormat+", else plain on stderr and json in the file)")
	fs.StringVar(&logFormats.file, "log-file-format", os.Getenv(env.LogFileFormat), "the -log file's format, over -log-format: "+logFormatNames+" (default "+env.LogFileFormat+")")
	var logRotate logRotation
	fs.StringVar(&logRotate.size, "log-rotate-size", os.Getenv(env.LogRotateSize), "rotate the -log file once it would grow past this size, such as 10M; 0 rotates it only on a format change, SIGHUP and a reload from the API (default "+env.LogRotateSize+", else 10M)")
	fs.StringVar(&logRotate.keep, "log-keep", os.Getenv(env.LogKeep), "keep at least this many rotated -log files, serve.log.1 and the older ones gzipped (default "+env.LogKeep+", else 8)")
	fs.StringVar(&logRotate.keepMin, "log-keep-min", os.Getenv(env.LogKeepMin), "delete the oldest rotated file only while the others still cover this much, such as 5M, so that many small files stay (default "+env.LogKeepMin+", else 5M)")
	fs.StringVar(&logFormats.process, "log-process-format", os.Getenv(env.LogProcessFormat), "stderr's format, over -log-format: json, plain, or none for nothing on stderr (default "+env.LogProcessFormat+")")
	var proxies []string
	fs.Func("proxy", "answer as a Cube on this address, for this run (repeatable; default the store's proxy address per Cube, else :62910 with a single Cube; \"off\" disables; with several Cubes give <serial>=<addr>)", func(v string) error {
		proxies = append(proxies, v)
		return nil
	})
	var showAll bool
	fs.BoolVar(&showAll, "show-hidden", false, "show the hidden devices (those of room 255 and of the Cube's hidden list) in the API and to proxy clients")
	fs.BoolVar(&showAll, "show-ghosts", false, "older name of -show-hidden")
	proxySerial := fs.String("proxy-serial", "", "serial to use in UDP discovery replies instead of the Cube's, for this run (default the store's proxy serial; the original software keeps one answer per serial)")
	updateRequest := fs.String("update-request", os.Getenv("MASSIMO_UPDATE_REQUEST"), "with the update helper installed: the request file that asks it for an update, such as "+update.DefaultRequestPath+"; on Windows the server then starts the helper itself (default MASSIMO_UPDATE_REQUEST; empty = updates cannot be started from the API)")
	updateStatus := fs.String("update-status", defaultUpdateStatus(), "the update helper's status file (on Windows install passes it, and the helper's update.log goes next to it)")
	tlsFlag := fs.String("tls", os.Getenv(tlsVar), "the public certificate of the port, whose names get it: off for none; files for the certificate of -tls-cert and -tls-key; acme for one from Let's Encrypt for the names of -tls-names. Every other name and every address get the box's own certificate, signed by the server's own CA and kept in the data directory's tls/; self-signed says that this one is what the server is to be used with (default "+tlsVar+", else off; files when -tls-cert is given)")
	tlsCert := fs.String("tls-cert", os.Getenv(tlsCertVar), "the certificate for -tls files, PEM, the chain after the server's certificate; re-read when it changes (default "+tlsCertVar+")")
	tlsKey := fs.String("tls-key", "", "the certificate's private key, PEM (default "+tlsKeyVar+")")
	tlsNames := fs.String("tls-names", os.Getenv(tlsNamesVar), "with -tls acme, the DNS names to get a certificate for; with off and self-signed, names and addresses of the box's own certificate, as -local-names; ignored with files; comma-separated (default "+tlsNamesVar+")")
	localNames := fs.String("local-names", os.Getenv(localNamesVar), "names and addresses the box's own certificate holds besides the box's own, in every mode of -tls, comma-separated, or off for none; a name the public certificate is loaded for stays that one's (default "+localNamesVar+")")
	acmeEmail := fs.String("acme-email", os.Getenv(acmeEmailVar), "with -tls acme, the account's contact address, which the CA writes to about its certificates (default "+acmeEmailVar+")")
	acmeDirectory := fs.String("acme-directory", os.Getenv(acmeDirectoryVar), "with -tls acme, the ACME directory URL (default "+acmeDirectoryVar+", else Let's Encrypt's; its staging directory for experiments)")
	tlsHTTP := fs.String("tls-http", os.Getenv(tlsHTTPVar), "with -tls acme, also listen on this plain address, such as :80, for the HTTP-01 challenge and a redirect to https://<name>:443/, the port a router forwards (default "+tlsHTTPVar+"; without it the TLS-ALPN-01 challenge on the TLS listener alone)")
	trustedProxies := fs.String("trusted-proxies", os.Getenv(trustedProxiesVar), "the reverse proxies whose X-Forwarded-For and X-Real-IP name the client, addresses and CIDRs separated by commas, such as 127.0.0.1 for a proxy on this box (default "+trustedProxiesVar+"; empty: the headers are ignored, anyone can set them)")
	plainHTTP := fs.String("plain-http", os.Getenv(env.PlainHTTP), "the callers answered in plain HTTP beside this computer and the trusted proxies, addresses and CIDRs separated by commas, or all; others are redirected to https:// for GET and HEAD and refused otherwise (default "+env.PlainHTTP+", else none)")
	proxyCerts := fs.String("proxy-certs", os.Getenv(env.ProxyCerts), "the certificate files of the reverse proxies in front of the server, PEM, comma-separated, or off: the signed answer to an app through a trusted proxy names their certificates, not the address; the certificate alone, never the proxy's key (default "+env.ProxyCerts+", else none)")
	acmeDNSHook := fs.String("acme-dns-hook", os.Getenv(acmeDNSHookVar), "with -tls acme, get the certificate by the DNS-01 challenge through this executable, run as '<hook> set <record> <txt>' and '<hook> clear <record> <txt>' (packaging/acme-dns-hooks/); no port needed, wildcards allowed (default "+acmeDNSHookVar+")")
	sighupMode := fs.String("sighup", os.Getenv(sighupVar), "what SIGHUP does on Unix: reload reads the settings file again, applying MASSIMO_API_TOKEN at once, and checkpoints the store; stop stops as SIGTERM does; auto reloads under a service manager and where SIGHUP was ignored at the start (nohup), and stops in a terminal, where SIGHUP means it closed (default "+sighupVar+", else auto)")
	restartMode := fs.String("restart", os.Getenv(restartVar), "what a restart from the API and the web UI does: auto offers it under a service manager that starts the server again (systemd, launchd, Homebrew, the Windows service); exit stops and exits with status 75 for whatever runs serve, such as Docker's --restart; off never offers it (default "+restartVar+", else auto)")
	// A switch's variable that it does not take is the start's checks'
	// to refuse (startchecks.go), unless the flag is given.
	allowReboot, _ := newSwitchFlag("allow-reboot", rebootVar, os.Getenv(rebootVar))
	fs.Var(allowReboot, "allow-reboot", "let the owner reboot the computer from the API and the web UI: under systemd or launchd with the root helper of massimo install -reboot-helper, and as the Windows service (default "+rebootVar+", "+switchHelp("allow-reboot")+"; else off)")
	announceOn, _ := newSwitchFlag("announce", env.Announce, os.Getenv(env.Announce))
	fs.Var(announceOn, "announce", "announce the server on the LAN by mDNS as "+announce.ServiceType+", with its node, version and certificate, for massimo discover and the apps (default "+env.Announce+", "+switchHelp("announce")+"; else the setting announce of the store, ☰ → Maintenance, whose auto is on when -listen is reachable from the LAN, off on a loopback address)")
	// On unless the flag or the variable says off.
	commonOn, _ := newSwitchFlag("common-passwords", env.CommonPasswords, os.Getenv(env.CommonPasswords))
	commonOn.on = commonOn.on || !commonOn.set
	fs.Var(commonOn, "common-passwords", "refuse a new password that is one of the commonest, by Have I Been Pwned's Pwned Passwords; off takes them, for a test server, and System info then says so (default "+env.CommonPasswords+", "+switchHelp("common-passwords")+"; else on)")
	// Off unless the flag or the variable says on: the key file, identity.key,
	// goes into the server's backups only where this start asks for it, the
	// option being the settings file's and no setting of the store.
	keyInBackups, _ := newSwitchFlag("key-in-backups", env.KeyInBackups, os.Getenv(env.KeyInBackups))
	fs.Var(keyInBackups, "key-in-backups", "put the key file, identity.key, into the server's backups, so that a restore on a new box needs no other copy of it; without it a backup holds none, the key file is kept elsewhere, and a log warning says so once (default "+env.KeyInBackups+", "+switchHelp("key-in-backups")+"; else off)")
	// Hidden from -h (the usage below leaves it out): a test server's
	// app_contract.min of /healthz (AP AppPages v1.4, Block 22); a value
	// that is no whole number above 0 keeps the constant.
	appContractMin := fs.String("app-contract-min", os.Getenv(env.AppContractMin), "")
	hstsFlag := fs.String("hsts", os.Getenv(hstsVar), "with a public certificate, tell browsers to use https:// for its host for this many days (Strict-Transport-Security; default "+hstsVar+", else 365); 0 sends max-age=0, which clears it, and is the way before going back to plain HTTP")
	snFlag(fs)
	fs.Usage = func() {
		fmt.Fprint(os.Stderr, "usage: massimo [-data <dir>] serve [-listen 127.0.0.1:8099] [-addr <ip>] [-proxy <addr>[:<port>]] [-log <file>] [-log-level debug] [-log-format json|plain] [-tls files -tls-cert <pem> -tls-key <pem> | -tls self-signed | -tls acme -tls-names <name> [-tls-http :80 | -acme-dns-hook <script>]] [-local-names <list>] [-plain-http <list>|all] [-proxy-certs <files>]\n\nKeep every configured Cube connected, serve the JSON API (see internal/server\nfor the routes) and answer as a Cube on the LAN (port 62910 and UDP\ndiscovery), so that other programs and the original software connect to the\nserver instead of the Cube, which serves only one client at a time.\n\nOn an address the LAN reaches, the server announces itself by mDNS as\n_massimo._tcp (-announce), so that massimo discover and the apps find it.\n\nThe Cubes and the server's settings are kept in massimo.db in the data\ndirectory (-data, MASSIMO_DATA, else the current directory). At every start\na Cube of the settings file (MASSIMO_CUBE_<SN>_ADDRESS, _NAME, _PROXY) that\nthe store does not know is added to it; afterwards the store wins, and a\nline of the file that differs is logged.\n\nThe port always speaks TLS. It presents the box's own certificate, which the\nserver's own CA signs for the box's names and -local-names, and which browsers\nwarn about once per device until the CA is installed (massimo tls ca):\ncompare the fingerprint the log shows. With -tls files or -tls acme the names\nof a public certificate get that one instead: from the certificate and key\nfiles, re-read when they change, so a renewal needs no restart; or from\nLet's Encrypt for a DNS name that resolves to this box, validated on port\n443 (TLS-ALPN-01), or on port 80 too with -tls-http :80 (HTTP-01), or with\n-acme-dns-hook through a script that sets the DNS record (DNS-01: no port,\nwildcards), kept and renewed in the data directory's tls/acme/. Browsers are\nthen told to use https:// for those names for a year (-hsts). Plain HTTP on\nthe same port is answered to this computer, to the trusted proxies\n(-trusted-proxies) and to the callers of -plain-http alone.\n\n")
		printDefaultsBut(fs, "app-contract-min")
	}
	// What follows an empty -token may be the token itself, typed after a
	// space: the flags are read up to it, and it is printed nowhere.
	parsed, cut := args, emptyToken(fs, args)
	if cut >= 0 {
		parsed = args[:cut]
	}
	if err := fs.Parse(parsed); err != nil {
		return err
	}
	// An argument the flags leave over is a mistake, which serve would
	// otherwise run past with the flags after it unread: "-announce off"
	// announced, and "-allow-reboot off" allowed a reboot.
	if fs.NArg() > 0 {
		return fmt.Errorf("serve: unexpected argument %q%s", fs.Arg(0), strayHint(fs, args, fs.Arg(0)))
	}
	if cut >= 0 {
		return fmt.Errorf("serve: -token got no value, and what followed it is not shown: write -token=<value>, without a space")
	}
	// The flags given, with their values: they win over the settings
	// file, at this start and at the next (reload.go).
	given := map[string]string{}
	fs.Visit(func(f *flag.Flag) { given[f.Name] = f.Value.String() })
	fixed := fixedSettings(given)
	// The token and the TLS key's path are secrets (server.SecretVariable),
	// which -h would print as a flag's default: their flags get the
	// variable's value here, and only where they were not given, so that
	// -token "" still asks for none.
	for name, v := range map[string]*string{"token": token, "tls-key": tlsKey} {
		if _, ok := given[name]; !ok {
			*v = os.Getenv(flagVars[name])
		}
	}
	// What the start refuses of its settings, before it opens anything,
	// in the order and the words a reload names it in (startchecks.go).
	if errs := startRefusals(settingOf(fixed), os.Environ(), nil); len(errs) > 0 {
		return fmt.Errorf("serve: %w", errs[0].err)
	}
	// The values the checks passed, parsed again: an error here is one
	// the checks lack, and stops serve rather than run it on a zero value.
	fileFormat, processFormat, err := logFormats.formats()
	if err != nil {
		return fmt.Errorf("serve: %w", err)
	}
	rotateSize, keep, keepMin, err := logRotate.options()
	if err != nil {
		return fmt.Errorf("serve: %w", err)
	}
	hsts, err := hstsDays(*hstsFlag)
	if err != nil {
		return fmt.Errorf("serve: %w", err)
	}
	trusted, err := server.ParseTrustedProxies(*trustedProxies)
	if err != nil {
		return fmt.Errorf("serve: %w", err)
	}
	plain, err := server.ParsePlainHTTP(*plainHTTP)
	if err != nil {
		return fmt.Errorf("serve: %w", err)
	}
	lanHosts, err := applink.ParseHosts(os.Getenv(env.LANAddresses))
	if err != nil {
		return fmt.Errorf("serve: %s: %w", env.LANAddresses, err)
	}
	proxyLANHosts, err := applink.ParseHosts(os.Getenv(env.ProxyLANAddress))
	if err != nil {
		return fmt.Errorf("serve: %s: %w", env.ProxyLANAddress, err)
	}
	restartFor, restartBlocked, err := restartBy(*restartMode, currentProcess())
	if err != nil {
		return fmt.Errorf("serve: %w", err)
	}
	managed, _, _ := restartBy(restartAuto, currentProcess())
	hup, err := sighupAction(*sighupMode, managed != "", signal.Ignored(syscall.SIGHUP))
	if err != nil {
		return fmt.Errorf("serve: %w", err)
	}
	if runtime.GOOS == "windows" {
		hup = "none" // no SIGHUP to handle
	}
	// The log file rotates itself (internal/logfile): at its size, at a
	// change of its format, on SIGHUP and a reload from the API.
	var logFile *logfile.File
	var fileOut io.Writer
	var narrowErr error
	if *logPath != "" {
		logFile, narrowErr, err = logfile.Open(logfile.Options{Path: *logPath, Format: logfile.Format(fileFormat), Size: rotateSize, Keep: keep, KeepMin: keepMin})
		if err != nil {
			return fmt.Errorf("serve: -log or MASSIMO_LOG: %w", err)
		}
		defer logFile.Close()
		fileOut = logFile
	}
	root, err := newServeLogger(os.Stderr, fileOut, fileFormat, processFormat, *logLevelFlag, serveLevelWhat)
	if err != nil {
		return fmt.Errorf("serve: %w", err)
	}
	// Every line says whose it is: serve's own are the system's, and the
	// parts get root, each with its source (internal/serve).
	logger := root.With("source", "system")
	if narrowErr != nil {
		logger.Warn("log file not narrowed: others may read it", "path", *logPath, "mode", fmt.Sprintf("%#o", logfile.Mode), "error", narrowErr)
	}
	// A rotation is the new file's first line, which the file writes
	// itself, stderr's, and the log's log_rotated once the server runs.
	rotations := &rotationSink{}
	if logFile != nil {
		stderrLog := newStderrLogger(os.Stderr, processFormat)
		logFile.Notify(func(r logfile.Rotation) {
			logRotated(stderrLog, r)
			rotations.add(r)
		})
	}
	// SIGHUP as a reload is caught from here on, so that one during the
	// start is logged rather than ending serve (sighup.go).
	var hups *hupReload
	if hup == sighupReload {
		var stopHups func()
		hups, stopHups = catchSighup(logger)
		defer stopHups()
	}
	// The settings as this run started with them, for what a change of
	// the settings file applies only at the next start (reload.go).
	startSettings := settings()
	settingsRead := time.Now() // the settings file as the start read it
	// The list of common passwords, set once for every check of a new
	// password this run makes (internal/password).
	password.UseCommon(commonOn.on)
	if !commonOn.on {
		by := env.CommonPasswords
		if _, ok := given["common-passwords"]; ok {
			by = "-common-passwords"
		}
		logger.Warn("common passwords are not refused: the list is off", "by", by)
	}
	// Given, the flag or the variable decides; otherwise the store's
	// setting, once serve has opened it (serve.Announce.Auto).
	announceBy := ""
	if announceOn.set {
		announceBy = env.Announce
		if _, ok := given["announce"]; ok {
			announceBy = "-announce"
		}
	}
	tlsCfg := serve.TLS{Mode: *tlsFlag, Cert: *tlsCert, Key: *tlsKey, Names: *tlsNames, LocalNames: *localNames, ACMEEmail: *acmeEmail, ACMEDirectory: *acmeDirectory, HTTP: *tlsHTTP, DNSHook: *acmeDNSHook}
	tlsInEffect := serve.TLSMode(*tlsFlag, *tlsCert, *tlsKey)

	// SIGINT from a terminal, SIGTERM from systemd, launchd and kill, and
	// the Windows service manager's stop: each stops the server, which
	// takes the backups of the changes pending and writes the log's
	// pending events, before the store is closed; so does a SIGHUP that
	// -sighup makes a stop (sighup.go).
	stopOn := []os.Signal{os.Interrupt, syscall.SIGTERM}
	if hup == sighupStop {
		stopOn = append(stopOn, syscall.SIGHUP)
	}
	ctx, stop := signal.NotifyContext(context.Background(), stopOn...)
	defer stop()
	ctx, cancel := serviceContext(ctx)
	defer cancel()
	// A restart from the API ends this context too (restart.go), or, as a
	// Windows service, asks the service manager to stop and start it.
	ctx, restartCancel := context.WithCancel(ctx)
	defer restartCancel()
	rs := &restarter{by: restartFor, cancel: restartCancel}
	if restartFor == byWindows {
		exe, err := os.Executable()
		if err != nil {
			return fmt.Errorf("serve: %w", err)
		}
		if rs.helper, restartBlocked = restartHelperStarter(logger, exe); rs.helper == nil {
			restartFor = ""
			logger.Warn("the restart cannot be started from the API", "reason", restartBlocked)
		}
	}
	reboot := serveReboot(logger, allowReboot.on)
	upd := server.UpdateOptions{Version: version, Flavour: flavour, Channel: os.Getenv("MASSIMO_UPDATE_CHANNEL"), Request: *updateRequest, Status: *updateStatus}
	pkg, packaged := install.Packaged("")
	if packaged {
		packagedUpdate(&upd, pkg, "", os.Getenv)
		if pkg.Name == "brew" {
			serveBrewUpdate(logger, &upd, pkg, *listen, tlsInEffect != "off")
		}
	}
	if runtime.GOOS == "windows" && *updateRequest != "" {
		if upd.Start, upd.Blocked, err = serveUpdateHelper(logger, *listen, tlsInEffect != "off", *updateRequest, *updateStatus); err != nil {
			return fmt.Errorf("serve: %w", err)
		}
	}

	cfg := serve.Config{Listen: *listen, Addr: *addr, DataDir: dataDir(), Version: versionString(), SettingsFile: env.File(), SettingsNotes: noteTexts(startNotes), Serial: selectedSN, SerialGiven: snExplicit,
		Proxies: proxies, ProxySerial: *proxySerial, ShowHidden: showAll || showHidden, Token: *token, DiscoveryTargets: discoverTargets, DiscoveryListen: *discoverListen, NoBackupCatchUp: !*backupCatchUp,
		TLS: tlsCfg, HSTSDays: hsts, TrustedProxies: trusted, ProxyCerts: certs.ParseProxyCerts(*proxyCerts), PlainHTTP: plain, AllowedHosts: os.Getenv(env.AllowedHosts), LAN: lanHosts, ProxyLAN: proxyLANHosts, Update: upd, Reboot: reboot, Install: installKind(pkg, packaged, currentProcess()),
		Restart: server.RestartOptions{By: restartFor, Blocked: restartBlocked, Restart: rs.restart}, LogAttrs: []any{"sighup", hup}, Logger: root,
		Announce: serve.Announce{On: announceOn.on, Auto: !announceOn.set, FixedBy: announceBy, Version: buildVersion(), PublicURL: os.Getenv(env.PublicURL)}, CubeHold: *cubeHold,
		KeyInBackups: keyInBackups.on, AppContractMin: appContractMinOf(*appContractMin)}
	if *cubeHold <= 0 {
		cfg.CubeHold = -1 // none
	}
	// The flags given win for this run; otherwise the store's settings.
	for _, d := range []struct {
		flag string
		v    *time.Duration
		to   **time.Duration
	}{{"poll", poll, &cfg.PollInterval}, {"refresh", refresh, &cfg.RefreshInterval}, {"discover-interval", discoverEvery, &cfg.DiscoverInterval}, {"stale-after", staleAfter, &cfg.StaleAfter}} {
		if _, ok := given[d.flag]; ok {
			*d.to = d.v
		}
	}
	inst, err := serve.Open(ctx, cfg)
	if err != nil {
		return err
	}
	srv := inst.Server()
	rotations.set(srv)
	// The settings file while the server runs (reload.go): looked at every
	// few seconds, and read again on SIGHUP where that is a reload, which
	// also checkpoints the store.
	reloader := newSettingsReloader(env.File(), logger, srv, startSettings, fixed, cfg.SettingsNotes)
	go watchSettings(ctx, env.File(), startStamp, settingsWatchEvery, func() { reloader.reload(ctx, "the settings file changed") })
	// POST /api/v1/reload: what SIGHUP does, from ☰ → Maintenance;
	// the file counts as read at the start.
	srv.SetReloader(env.File(), reloader.apiReload(func(rctx context.Context) {
		if logFile != nil {
			logFile.Rotate("reload")
		}
		checkpointStore(rctx, inst.Store(), logger)
	}))
	srv.SetSettingsRead(settingsRead)
	// GET /api/v1/config: the settings in effect, as massimo config shows
	srv.SetConfigView(func() server.ConfigView { return configView(*listen, tlsInEffect) })
	if hups != nil {
		hups.ready(func() {
			if ctx.Err() != nil {
				return // serve is stopping
			}
			reloader.reload(ctx, "SIGHUP")
			if logFile != nil {
				logFile.Rotate("sighup")
			}
			checkpointStore(ctx, inst.Store(), logger)
		})
	}
	// The store is closed when Run returns, once the server has written
	// the log's pending events.
	err = inst.Run(ctx)
	if rs.asked.Load() {
		logger.Info("stopped for a restart", "by", restartFor, "exit", exitRestart)
	}
	return rs.result(err)
}

// loopbackListen says whether the listen address is reachable from this
// box alone: a loopback address or localhost, not every interface.
func loopbackListen(listen string) bool { return serve.LoopbackListen(listen) }

// serveReboot finds who reboots this server's computer (reboot.go) and
// what asks for it; a request a helper never took is removed first.
func serveReboot(log *slog.Logger, allowed bool) server.RebootOptions {
	by, blocked, helper := rebootBy(currentProcess(), "")
	o := server.RebootOptions{By: by, Blocked: blocked, Allowed: allowed, Helper: helper}
	switch by {
	case byWindows:
		o.Reboot = windowsRebooter()
	case bySystemd, byLaunchd:
		removeStaleReboot(install.RebootRequest, log)
		o.Reboot = rebootRequester(install.RebootRequest)
	}
	return o
}

// defaultUpdateStatus is the helper's status file where install puts it:
// the Unix path, on Windows the one in %ProgramData%\Massimo.
func defaultUpdateStatus() string {
	if runtime.GOOS == "windows" {
		return install.WindowsPaths(os.Getenv("ProgramFiles"), os.Getenv("ProgramData")).Status
	}
	return update.DefaultStatusPath
}

// serveUpdateHelper prepares the start of the update helper by the
// server itself (Windows): this binary in its helper mode, with the
// /healthz of the listen address, https:// when this server has TLS,
// and update.log next to the status file. A listen address with no
// /healthz the helper can ask, port 0 or a service name, blocks updates
// from the API with a *server.HealthURLError, the address and
// HealthURL's error, whose text names the setting, and the start goes
// on, as under brew (AP StartConfiguration, D21-A); the API refuses it
// with update_no_health_url (AP BlockedCauses, D4-A).
func serveUpdateHelper(log *slog.Logger, listen string, tls bool, request, status string) (start func() error, blocked, err error) {
	exe, err := os.Executable()
	if err != nil {
		return nil, nil, err
	}
	if health, herr := install.HealthURL(listen, tls); herr != nil {
		blocked = &server.HealthURLError{Listen: listen, Err: herr}
	} else {
		start, blocked = updateHelperStarter(log, exe, request, status, health, filepath.Join(filepath.Dir(status), "update.log"))
	}
	if blocked != nil {
		log.Warn("updates cannot be started from the API", "reason", blocked)
	}
	return start, blocked, nil
}

// appContractMinOf is the hidden -app-contract-min's number: 0, the
// constant of internal/server, for what is no whole number above 0.
func appContractMinOf(v string) int {
	n, err := strconv.Atoi(strings.TrimSpace(v))
	if err != nil || n < 1 {
		return 0
	}
	return n
}

// printDefaultsBut is fs.PrintDefaults without the flags named, which are
// hidden ones: the output is read back and their blocks (the flag's line
// and the indented lines after it) are left out.
func printDefaultsBut(fs *flag.FlagSet, hidden ...string) {
	out := fs.Output()
	var b strings.Builder
	fs.SetOutput(&b)
	fs.PrintDefaults()
	fs.SetOutput(out)
	skip := false
	for _, line := range strings.SplitAfter(b.String(), "\n") {
		if strings.HasPrefix(line, "  -") {
			name, _, _ := strings.Cut(strings.TrimPrefix(line, "  -"), " ")
			name = strings.TrimSpace(name)
			skip = slices.Contains(hidden, name)
		}
		if !skip {
			fmt.Fprint(out, line)
		}
	}
}
