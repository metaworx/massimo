// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package install

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"html"
	"io/fs"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"go.metaworx.ch/massimo/internal/env"
	"go.metaworx.ch/massimo/packaging"
)

// The macOS install: the binary, the settings, the state and the log in
// the same places as on Linux (/usr/local/bin/massimo, /etc/massimo/env,
// /var/lib/massimo, /var/log/massimo; on macOS /etc and /var are
// /private/etc and /private/var, which belong to the system's owner and
// survive system updates), so that the documentation, the defaults of
// serve's -update-status and the update helper's paths are one set. The
// service is the LaunchDaemon ch.metaworx.massimo, run by launchd as the
// hidden system user _massimo; the update helper is a second one,
// ch.metaworx.massimo-update, run as root when the server writes the
// update request, and the reboot helper, ch.metaworx.massimo-reboot,
// installed only on request. The property lists are embedded from
// packaging/launchd/. Nothing here needs macOS to build, so the tests
// run everywhere with Options.Root.
const (
	Label          = "ch.metaworx.massimo"
	HelperLabel    = "ch.metaworx.massimo-update"
	RebootLabel    = "ch.metaworx.massimo-reboot"
	DaemonDir      = "/Library/LaunchDaemons"
	DarwinUser     = User // the same account name as on Linux
	StateDir       = "/var/lib/massimo"
	HelperStateDir = "/var/lib/massimo-update"
	LogDir         = "/var/log/massimo"
	HelperLog      = "/var/log/massimo-update.log"
	RebootLog      = "/var/log/massimo-reboot.log"
	DarwinLog      = LogDir + "/serve.log"
	// DarwinStderrLog is launchd's file of serve's stderr, which holds
	// only what the Go runtime prints itself: serve writes DarwinLog.
	DarwinStderrLog = LogDir + "/serve.stderr.log"
	// darwinLogGroup reads the log, as adm does on Linux.
	darwinLogGroup = "admin"

	launchctl      = "/bin/launchctl"
	dscl           = "/usr/bin/dscl"
	socketfilterfw = "/usr/libexec/ApplicationFirewall/socketfilterfw"
)

// PlistPath is where the LaunchDaemon with this label is installed.
func PlistPath(label string) string { return DaemonDir + "/" + label + ".plist" }

const (
	listenMark      = "@LISTEN@"
	healthMark      = "@HEALTH@"
	updateArgsServe = "\t\t<string>-update-request</string>\n\t\t<string>/var/lib/massimo/update-request</string>\n"
)

// launchdPlists returns the service's and the helper's property lists for
// a listen address, the helper's health URL https:// when the service
// has TLS; without the helper the service gets no -update-request.
func launchdPlists(listen string, tls, noHelper bool) (serve, helper []byte, err error) {
	host, port, err := splitListen(listen)
	if err != nil {
		return nil, nil, err
	}
	if serve, err = readPlist(Label); err != nil {
		return nil, nil, err
	}
	serve = bytes.Replace(serve, []byte("<string>"+listenMark+"</string>"), []byte("<string>"+xmlEscape(listen)+"</string>"), 1)
	if noHelper {
		serve = bytes.Replace(serve, []byte(updateArgsServe), nil, 1)
	}
	if helper, err = readPlist(HelperLabel); err != nil {
		return nil, nil, err
	}
	// Twice: in the comment and in the arguments.
	helper = bytes.ReplaceAll(helper, []byte(healthMark), []byte(xmlEscape(healthURL(host, port, tls))))
	return serve, helper, nil
}

// readPlist reads an embedded property list with Unix line ends, which a
// checkout on Windows (autocrlf) would otherwise turn into CRLF.
func readPlist(label string) ([]byte, error) {
	b, err := fs.ReadFile(packaging.Files, "launchd/"+label+".plist")
	return bytes.ReplaceAll(b, []byte("\r\n"), []byte("\n")), err
}

func xmlEscape(s string) string {
	var b strings.Builder
	xml.EscapeText(&b, []byte(s))
	return b.String()
}

var listenArg = regexp.MustCompile(`<string>-listen</string>\s*<string>([^<]*)</string>`)

// ListenFromPlist returns the -listen value of a service property list
// written by install, or "" when it has none, so that installing again
// keeps an address chosen earlier.
func ListenFromPlist(b []byte) string {
	m := listenArg.FindSubmatch(b)
	if m == nil {
		return ""
	}
	return html.UnescapeString(string(m[1]))
}

// CheckDarwin says why this Mac cannot take the install, or nil.
func CheckDarwin(o Options) error {
	if o.Root != "" || o.DryRun {
		return nil
	}
	if os.Geteuid() != 0 {
		return errors.New("installing needs root: run it with sudo")
	}
	if _, err := os.Stat(launchctl); err != nil {
		return errors.New("no launchctl on this system")
	}
	return nil
}

// InstallDarwin installs or updates massimo serve as a LaunchDaemon. A
// Mac whose package manager owns the binary (Homebrew) runs it through
// that manager's services, not through this layout.
func InstallDarwin(o Options) error {
	if m, ok := Packaged(o.Root); ok {
		return fmt.Errorf("%s; massimo service install is for a Mac without it (docs/install/macos.md, \"Homebrew\")", m)
	}
	if err := CheckDarwin(o); err != nil {
		return err
	}
	if o.Listen != "" {
		if _, _, err := launchdPlists(o.Listen, false, false); err != nil {
			return err
		}
	}
	if err := o.checkTLS(unixAbs); err != nil {
		return err
	}
	if err := o.checkSettingsFile(launchdStart()); err != nil {
		return err
	}
	if err := o.checkTLSFile(filepath.Join(o.Root, EnvPath)); err != nil {
		return err
	}
	in := newInstaller(o)
	in.svcUser, in.darwin, in.svc = DarwinUser, true, launchdStart()

	listen := in.Listen
	if listen == "" {
		if b, err := os.ReadFile(in.path(PlistPath(Label))); err == nil {
			if listen = ListenFromPlist(b); listen != "" {
				fmt.Fprintf(in.Out, "listen address %s kept; change it with -listen\n", listen)
			}
		}
	}
	if listen == "" {
		listen = DefaultListen
	}
	in.checkDarwinListen(listen)
	if o.TLSHTTP != "" {
		in.checkDarwinListen(o.TLSHTTP)
	}

	if err := in.binary(); err != nil {
		return err
	}
	if err := in.darwinUser(); err != nil {
		return err
	}
	startable, err := in.settings()
	if err != nil {
		return err
	}
	if err := in.tlsFiles(EnvDir+"/"+certName, EnvDir+"/"+keyName, EnvPath, true); err != nil {
		return err
	}
	if err := in.keyOption(EnvPath, true); err != nil {
		return err
	}
	if err := in.plainOption(EnvPath, true); err != nil {
		return err
	}
	if err := in.localNamesOption(EnvPath, true); err != nil {
		return err
	}
	serve, helper, err := launchdPlists(listen, in.tlsEffective(in.path(EnvPath)), in.NoUpdateHelper)
	if err != nil {
		return err
	}
	if startable {
		in.checkSettings()
		in.checkDarwinSettings()
	}
	owner := DarwinUser + ":" + DarwinUser
	for _, d := range []struct{ path, owner, mode string }{
		{StateDir, owner, "0750"},
		// serve writes and rotates the log: the service user's directory,
		// the admin group's to read; a new file takes the directory's
		// group on macOS.
		{LogDir, DarwinUser + ":" + darwinLogGroup, "0750"},
		{HelperStateDir, "root:wheel", "0755"},
	} {
		if err := in.dir(d.path, d.owner, d.mode); err != nil {
			return err
		}
	}
	if err := in.logFiles(); err != nil {
		return err
	}

	if in.NoUpdateHelper {
		in.unload(HelperLabel)
		in.remove(PlistPath(HelperLabel), false)
	} else {
		changed, err := in.plist(HelperLabel, helper)
		if err != nil {
			return err
		}
		// Loaded as soon as it is there: it runs only on a request.
		if err := in.load(HelperLabel, changed, false); err != nil {
			return err
		}
	}
	_, err = os.Lstat(in.path(PlistPath(RebootLabel)))
	if in.rebootWanted(err == nil) {
		b, err := readPlist(RebootLabel)
		if err != nil {
			return err
		}
		changed, err := in.plist(RebootLabel, b)
		if err != nil {
			return err
		}
		// A request left from before would be taken at once.
		in.remove(RebootRequest, false)
		if err := in.load(RebootLabel, changed, false); err != nil {
			return err
		}
		in.rebootHint(EnvPath)
	} else if in.NoRebootHelper {
		in.unload(RebootLabel)
		in.remove(PlistPath(RebootLabel), false)
	}
	changed, err := in.plist(Label, serve)
	if err != nil {
		return err
	}
	in.darwinFirewall()

	bootstrap := "launchctl bootstrap system " + PlistPath(Label)
	switch {
	case in.NoStart:
		fmt.Fprintf(in.Out, "not (re)started; it starts at the next boot, or now with: sudo %s\n", bootstrap)
	case !startable && !in.loaded(Label):
		in.notStarted(ownerLine(BinPath), "sudo "+bootstrap)
	default:
		// Restarted when loaded already, so that installing again takes
		// the new binary.
		if err := in.load(Label, changed, true); err != nil {
			return err
		}
		in.say("start %s; follow it with: tail -f %s/serve.log", Label, LogDir)
	}
	return nil
}

// checkDarwinListen warns about an address the service user cannot bind:
// macOS lets a user other than root bind a port below 1024 only on every
// address.
func (in *installer) checkDarwinListen(listen string) {
	host, port, _ := net.SplitHostPort(listen)
	n, _ := strconv.Atoi(port)
	if n >= 1024 || host == "" {
		return
	}
	if ip := net.ParseIP(host); ip != nil && ip.IsUnspecified() {
		return
	}
	fmt.Fprintf(in.Out, "warning: on macOS only root may listen on a port below 1024 on a single address; %s cannot listen on %s, use :%s\n", DarwinUser, listen, port)
}

// darwinEnvTemplate is envTemplate without MASSIMO_LOG: the plist passes
// -log.
func darwinEnvTemplate() string {
	return strings.Replace(envTemplate(), "MASSIMO_LOG=/var/log/massimo/serve.log\n",
		"# The log is "+DarwinLog+", which the plist passes as -log; no MASSIMO_LOG here.\n", 1)
}

// darwinFixed are the settings the plist's own flags fix on macOS, which
// the start then takes from the flag, not from the settings file
// (launchdStart): -log-process-format none, nothing on stderr, which
// launchd appends to a file beside the log.
var darwinFixed = map[string]string{env.LogProcessFormat: "none"}

// checkDarwinSettings warns about MASSIMO_LOG, which the plist's -log
// overrides on macOS.
func (in *installer) checkDarwinSettings() {
	env := in.checkedFile(in.path(EnvPath))
	if vars, err := in.readSettings(env); err == nil && vars["MASSIMO_LOG"] != "" {
		fmt.Fprintf(in.Out, "warning: MASSIMO_LOG in %s is not read: the plist passes -log %s\n", EnvPath, DarwinLog)
	}
}

// logFiles hands an older release's log, which launchd wrote, to the
// admin group, 0640, as serve makes the files it rotates; and makes
// launchd's file of serve's stderr beside it the service user's, which
// launchd opens as that user, the admin group's to read. A link the
// service user put in their place is left alone: a link gains them
// nothing at launchd's open, but root's chmod would follow it.
func (in *installer) logFiles() error {
	stderr, made := in.path(DarwinStderrLog), false
	if _, err := os.Lstat(stderr); errors.Is(err, os.ErrNotExist) {
		in.say("make %s", DarwinStderrLog)
		made = true
		if !in.DryRun {
			// O_EXCL follows no link.
			f, err := os.OpenFile(stderr, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o640)
			if err != nil {
				return err
			}
			f.Close()
		}
	}
	for _, p := range []string{in.path(DarwinLog), stderr} {
		fi, err := os.Lstat(p)
		if !(p == stderr && made) && (err != nil || !fi.Mode().IsRegular()) {
			continue
		}
		if err := in.run("chown", "-h", DarwinUser+":"+darwinLogGroup, p); err != nil {
			return err
		}
		if err := in.run("chmod", "0640", p); err != nil {
			return err
		}
	}
	return nil
}

// darwinUser makes the hidden system user and group _massimo, with the
// lowest ID from 400 on that neither a user nor a group has.
func (in *installer) darwinUser() error {
	if in.Root == "" && in.Run(dscl, ".", "-read", "/Users/"+DarwinUser) == nil { // read-only, also in a dry run
		fmt.Fprintf(in.Out, "user %s exists\n", DarwinUser)
		return nil
	}
	group := "/Groups/" + DarwinUser
	gid := ""
	if in.Root == "" && in.Run(dscl, ".", "-read", group) == nil {
		out, err := in.Output(dscl, ".", "-read", group, "PrimaryGroupID")
		if err != nil {
			return fmt.Errorf("group %s: %v", DarwinUser, err)
		}
		gid = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(string(out)), "PrimaryGroupID:"))
	}
	id, err := in.freeID()
	if err != nil {
		return err
	}
	var cmds [][]string
	if gid == "" {
		gid = id
		cmds = append(cmds,
			[]string{"-create", group},
			[]string{"-create", group, "PrimaryGroupID", gid},
			[]string{"-create", group, "RealName", "Massimo"},
			[]string{"-create", group, "Password", "*"})
	}
	user := "/Users/" + DarwinUser
	cmds = append(cmds,
		[]string{"-create", user},
		[]string{"-create", user, "UniqueID", id},
		[]string{"-create", user, "PrimaryGroupID", gid},
		[]string{"-create", user, "UserShell", "/usr/bin/false"},
		[]string{"-create", user, "NFSHomeDirectory", StateDir},
		[]string{"-create", user, "RealName", "Massimo"},
		[]string{"-create", user, "Password", "*"},
		[]string{"-create", user, "IsHidden", "1"})
	in.say("make the hidden system user %s (ID %s)", DarwinUser, id)
	for _, c := range cmds {
		if err := in.run(dscl, append([]string{"."}, c...)...); err != nil {
			return err
		}
	}
	return nil
}

func (in *installer) freeID() (string, error) {
	used := map[int]bool{}
	for _, l := range [][]string{{"/Users", "UniqueID"}, {"/Groups", "PrimaryGroupID"}} {
		out, err := in.Output(dscl, ".", "-list", l[0], l[1])
		if err != nil {
			return "", fmt.Errorf("dscl . -list %s %s: %v", l[0], l[1], err)
		}
		for _, line := range strings.Split(string(out), "\n") {
			if f := strings.Fields(line); len(f) == 2 {
				if n, err := strconv.Atoi(f[1]); err == nil {
					used[n] = true
				}
			}
		}
	}
	for id := 400; id < 500; id++ {
		if !used[id] {
			return strconv.Itoa(id), nil
		}
	}
	return "", errors.New("no free system user ID between 400 and 499")
}

func (in *installer) dir(path, owner, mode string) error {
	if !in.DryRun {
		if err := os.MkdirAll(in.path(path), 0o755); err != nil {
			return err
		}
	}
	if err := in.run("chown", owner, in.path(path)); err != nil {
		return err
	}
	return in.run("chmod", mode, in.path(path))
}

// plist writes a property list (root, 0644, as launchd requires) and
// reports whether it changed.
func (in *installer) plist(label string, b []byte) (bool, error) {
	p := PlistPath(label)
	dst := in.path(p)
	old, err := os.ReadFile(dst)
	switch {
	case err == nil && bytes.Equal(old, b):
		fmt.Fprintf(in.Out, "%s is current\n", p)
		return false, nil
	case err == nil:
		in.say("replace %s", p)
	default:
		in.say("write %s", p)
	}
	if in.DryRun {
		return true, nil
	}
	if err := os.MkdirAll(in.path(DaemonDir), 0o755); err != nil {
		return false, err
	}
	return true, writeAtomic(dst, b, 0o644)
}

// loaded asks launchd whether the job is loaded; read-only, also in a
// dry run. launchctl print fails for a job that is not; with Root set,
// nothing is, unless Output answers for it.
func (in *installer) loaded(label string) bool {
	out, err := in.Output(launchctl, "print", "system/"+label)
	return err == nil && len(bytes.TrimSpace(out)) > 0
}

// load (re)loads a LaunchDaemon: a new or changed property list is
// booted out and in again, an unchanged one only restarted (kickstart -k)
// when restart is set.
func (in *installer) load(label string, changed, restart bool) error {
	target := "system/" + label
	loaded := in.loaded(label)
	if loaded && !changed {
		if !restart {
			return nil
		}
		return in.run(launchctl, "kickstart", "-k", target)
	}
	if loaded {
		in.unload(label)
	}
	// A job disabled with launchctl disable does not bootstrap.
	if err := in.run(launchctl, "enable", target); err != nil {
		return err
	}
	return in.run(launchctl, "bootstrap", "system", PlistPath(label))
}

// unload boots a job out and waits until launchd has let go of it, since
// bootstrapping it again before fails.
func (in *installer) unload(label string) {
	if !in.loaded(label) {
		return
	}
	in.run(launchctl, "bootout", "system/"+label)
	if in.DryRun {
		return
	}
	for i := 0; i < 50 && in.loaded(label); i++ {
		time.Sleep(200 * time.Millisecond)
	}
}

// darwinFirewall lets the LAN reach the binary when the application
// firewall is on; with it off there is nothing to do.
func (in *installer) darwinFirewall() {
	// "Firewall is enabled. (State = 1)", or "is disabled. (State = 0)".
	out, err := in.Output(socketfilterfw, "--getglobalstate")
	if err != nil || !bytes.Contains(out, []byte("is enabled")) {
		return
	}
	for _, a := range []string{"--add", "--unblockapp"} {
		if err := in.run(socketfilterfw, a, BinPath); err != nil {
			fmt.Fprintf(in.Out, "warning: firewall: %v\n", err)
		}
	}
}

// RemoveDarwin unloads and removes both LaunchDaemons and the binary;
// with purge also the settings, the state, the logs and the user. A
// packaged Mac is left to its package manager.
func RemoveDarwin(o Options, purge bool) error {
	if m, ok := Packaged(o.Root); ok {
		return fmt.Errorf("%s; %s", m, m.RemoveHint())
	}
	if err := CheckDarwin(o); err != nil {
		return err
	}
	in := newInstaller(o)
	in.svcUser, in.darwin = DarwinUser, true
	for _, l := range []string{HelperLabel, RebootLabel, Label} {
		in.unload(l)
		in.remove(PlistPath(l), false)
	}
	if in.Root == "" {
		if _, err := os.Stat(socketfilterfw); err == nil {
			in.run(socketfilterfw, "--remove", BinPath) // fails when there is no rule
		}
	}
	for _, p := range []string{BinPath, BinPath + ".prev", BinPath + ".failed"} {
		in.remove(p, false)
	}
	if !purge {
		fmt.Fprintf(in.Out, "kept %s, %s, %s and the user %s (remove them with -purge)\n", EnvDir, StateDir, LogDir, DarwinUser)
		return nil
	}
	for _, p := range []string{EnvDir, StateDir, HelperStateDir, LogDir, HelperLog, RebootLog} {
		in.remove(p, true)
	}
	if in.Root == "" && in.Run(dscl, ".", "-read", "/Users/"+DarwinUser) != nil {
		return nil
	}
	in.say("remove the user and group %s", DarwinUser)
	if err := in.run(dscl, ".", "-delete", "/Users/"+DarwinUser); err != nil {
		return err
	}
	return in.run(dscl, ".", "-delete", "/Groups/"+DarwinUser)
}

// RestartLaunchd restarts a loaded LaunchDaemon (kickstart -k: the
// running instance is stopped first); one that StopLaunchd booted out is
// bootstrapped from its property list again, which starts it
// (RunAtLoad). For `massimo update -restart`. The label may carry its
// domain ("system/…").
func RestartLaunchd(label string) error {
	target, domain, bare := launchdTarget(label)
	if exec.Command(launchctl, "print", target).Run() != nil {
		out, err := exec.Command(launchctl, "bootstrap", domain, PlistPath(bare)).CombinedOutput()
		if err != nil {
			return fmt.Errorf("launchctl bootstrap %s %s: %v: %s", domain, PlistPath(bare), err, strings.TrimSpace(string(out)))
		}
		return nil
	}
	out, err := exec.Command(launchctl, "kickstart", "-k", target).CombinedOutput()
	if err != nil {
		return fmt.Errorf("launchctl kickstart -k %s: %v: %s", target, err, strings.TrimSpace(string(out)))
	}
	return nil
}

// StopLaunchd boots a LaunchDaemon out, so that launchd does not start
// it again, and waits until launchd has let go of it; for `massimo
// update`, whose rollback takes the store back with the service stopped.
// RestartLaunchd brings it back. A job that is not loaded is left alone.
func StopLaunchd(label string) error {
	target, _, _ := launchdTarget(label)
	if exec.Command(launchctl, "print", target).Run() != nil {
		return nil
	}
	out, err := exec.Command(launchctl, "bootout", target).CombinedOutput()
	if err != nil {
		return fmt.Errorf("launchctl bootout %s: %v: %s", target, err, strings.TrimSpace(string(out)))
	}
	for i := 0; i < 50 && exec.Command(launchctl, "print", target).Run() == nil; i++ {
		time.Sleep(200 * time.Millisecond)
	}
	return nil
}

// launchdTarget is a label's service target ("system/<label>" where it
// names no domain), its domain and the bare label.
func launchdTarget(label string) (target, domain, bare string) {
	target = label
	if !strings.Contains(target, "/") {
		target = "system/" + target
	}
	i := strings.LastIndex(target, "/")
	return target, target[:i], target[i+1:]
}
