// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package main

// massimo cube restore through this computer's running serve (AP
// HouseSettings, Block 8, item 13; D16-B, D17-A): the command reads no
// write the server still has on its way and holds none of its locks, so
// the server plans and restores, and the command shows the plan, asks
// and watches. It goes to the Cube itself only with -direct, and for a
// -dry-run where no server here restores the Cube. Once a server has
// answered, no error ends in a write of the command's own.

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"go.metaworx.ch/massimo/internal/backup"
	"go.metaworx.ch/massimo/internal/cubelan"
	"go.metaworx.ch/massimo/internal/env"
	"go.metaworx.ch/massimo/internal/netif"
	"go.metaworx.ch/massimo/internal/store"
)

// restorePoll is how often the command asks how the restore goes.
const restorePoll = 2 * time.Second

// The longest the command waits for an answer. A plan reads the Cube
// through the server's queue; a start waits for the Cube's other changes.
const (
	restoreReadWait  = 30 * time.Second
	restorePlanWait  = 90 * time.Second
	restoreStartWait = 3 * time.Minute
)

// cubeRestoreArgs are massimo cube restore's options.
type cubeRestoreArgs struct {
	addr, from, skip string
	sn               string // -sn or MASSIMO_CUBE_SN, "" for none
	dry, yes, direct bool
	gap              time.Duration
	gapGiven         bool
	opts             backup.PlanOptions // Portal, State and the skipped groups
}

// cubeRestoreCLI is what massimo cube restore runs with.
type cubeRestoreCLI struct {
	dir, listen string // where this computer's serve is looked for (findServe)
	tls         bool
	// serviceDir is the service's data directory where nobody named one
	// and the current directory holds no store; "" else.
	serviceDir string
	// again is the command line, for running it as the service's user.
	again       []string
	token       string
	in          io.Reader
	out, errOut io.Writer
	poll        time.Duration
	// interrupt gives the context that Ctrl-C ends.
	interrupt func(context.Context) (context.Context, context.CancelFunc)
}

// apiCube is a Cube as GET /api/v1/cubes lists it.
type apiCube struct {
	Serial            string   `json:"serial"`
	Address           string   `json:"address"`
	ConfiguredAddress string   `json:"configured_address"`
	ProxyAddress      string   `json:"proxy_address"`
	ProxyListening    []string `json:"proxy_listening"`
	Configured        bool     `json:"configured"`
	Firmware          string   `json:"firmware"`
}

// apiRestorePlan is the answer of POST …/restore/plan.
type apiRestorePlan struct {
	Plan  string `json:"plan"`
	Steps []struct {
		What string `json:"what"`
	} `json:"steps"`
	Notes         []string       `json:"notes"`
	RadioCommands int            `json:"radio_commands"`
	DutyCostPct   float64        `json:"duty_cost_pct"`
	CeilingPct    int            `json:"ceiling_pct"`
	Waits         bool           `json:"waits"`
	Budget        cubelan.Budget `json:"budget"`
}

// apiRestore is the answer of GET …/restore.
type apiRestore struct {
	ID    string `json:"id"`
	State string `json:"state"` // none, running, done or failed
	Steps []struct {
		What   string `json:"what"`
		State  string `json:"state"`
		Why    string `json:"why"`
		Device string `json:"device"`
		// NoRoom marks a move that ended with its device perhaps linked in
		// neither room.
		NoRoom bool `json:"no_room"`
		Result *struct {
			OK     bool           `json:"ok"`
			Error  string         `json:"error"`
			Budget cubelan.Budget `json:"budget"`
		} `json:"result"`
	} `json:"steps"`
	Sent    int    `json:"sent"`
	Waiting string `json:"waiting"`
	// Why says an abort or an interruption's reason, also where Code names
	// a parted move.
	Why string `json:"why"`
	// CountedPct is what a restore waiting for the budget counts it at.
	CountedPct int            `json:"counted_pct"`
	Budget     cubelan.Budget `json:"budget"`
	CeilingPct int            `json:"ceiling_pct"`
	Error      string         `json:"error"`
	Code       string         `json:"code"`
}

// run is massimo cube restore.
func (c *cubeRestoreCLI) run(ctx context.Context, a cubeRestoreArgs) error {
	f, err := backup.Load(a.from)
	if err != nil {
		return err
	}
	if a.direct {
		return c.direct(ctx, a, f, "", "")
	}
	api, other := findServe(ctx, c.dir, c.listen, c.tls, c.token)
	if api == nil {
		if why := c.unseen(); why != "" {
			return c.notSeen(ctx, a, f, why)
		}
		dir := absDir(c.dir)
		why := "no server of this computer answers for the data directory " + dir
		if other != "" {
			why += " (the one at " + other + " is another's)"
		}
		return c.notRestored(ctx, a, f, why, "-data or MASSIMO_DATA names the server's directory, which this user must be able to read")
	}
	var cubes []apiCube
	if err := c.get(ctx, api, "/api/v1/cubes", &cubes); err != nil {
		return refused(err)
	}
	cube, unmanaged, err := c.cubeMeant(a, cubes)
	if err != nil {
		return err
	}
	if cube == nil {
		return c.notRestored(ctx, a, f, fmt.Sprintf("the server at %s %s", api.base, unmanaged), "")
	}
	return c.throughServe(ctx, api, a, f, *cube)
}

// absDir is dir as an error names it.
func absDir(dir string) string {
	if abs, err := filepath.Abs(dir); err == nil {
		return abs
	}
	return dir
}

// unseen says why this user cannot tell whether a server runs on the
// data directory meant: it cannot read it, or nobody named one and the
// service has its own; "" where it can.
func (c *cubeRestoreCLI) unseen() string {
	f, err := os.Open(store.Path(c.dir))
	if err == nil {
		f.Close()
		return ""
	}
	if errors.Is(err, fs.ErrPermission) {
		return "this user cannot read the data directory " + absDir(c.dir) + ", so whether a server runs on it cannot be told"
	}
	if c.serviceDir != "" {
		return "the current directory holds no store, and the service's data directory is " + c.serviceDir +
			": whether its server runs cannot be told from here"
	}
	return ""
}

// notSeen is the end where a server may run that this user cannot find:
// it asks for the service's user before it names -direct, which would
// write past that server.
func (c *cubeRestoreCLI) notSeen(ctx context.Context, a cubeRestoreArgs, f *backup.File, why string) error {
	args := []string{"cube", "restore"}
	for _, x := range c.again {
		if strings.ContainsAny(x, " \t'\"$&;()") {
			x = "'" + strings.ReplaceAll(x, "'", `'\''`) + "'"
		}
		args = append(args, x)
	}
	again := "run the command as the user the server runs as, for example\n  " + serviceExample(args...)
	if a.dry {
		fmt.Fprintf(c.errOut, "note: %s; %s\n", why, again)
		return c.direct(ctx, a, f, why, "to restore, run the command as the user the server runs as")
	}
	return fmt.Errorf("cube restore: %s; nothing was sent to the Cube.\nTo restore, %s\n-direct writes past a running server: use it only where none runs", why, again)
}

// notRestored is the end where no server here restores the Cube: with
// -dry-run the plan the command makes itself, else an error.
func (c *cubeRestoreCLI) notRestored(ctx context.Context, a cubeRestoreArgs, f *backup.File, why, hint string) error {
	if hint != "" {
		hint = " (" + hint + ")"
	}
	if a.dry {
		if hint != "" {
			fmt.Fprintf(c.errOut, "note: %s%s\n", why, hint)
		}
		return c.direct(ctx, a, f, why, "the restore itself needs -direct")
	}
	return fmt.Errorf("cube restore: %s%s; nothing was sent to the Cube. massimo cube restore -direct restores straight to the Cube", why, hint)
}

// cubeMeant is the Cube of cubes that the command means: by -addr, as the
// Cube's address or its proxy's, else by -sn, else the only one. nil with
// unmanaged, what the server does not do, where it serves no such Cube.
func (c *cubeRestoreCLI) cubeMeant(a cubeRestoreArgs, cubes []apiCube) (cube *apiCube, unmanaged string, err error) {
	var served, found []apiCube
	for _, cb := range cubes {
		if !cb.Configured {
			continue
		}
		served = append(served, cb)
		switch {
		case a.addr != "":
			if cubeHasAddress(cb, a.addr) {
				found = append(found, cb)
			}
		case a.sn != "":
			if strings.EqualFold(cb.Serial, a.sn) {
				found = append(found, cb)
			}
		default:
			found = append(found, cb)
		}
	}
	switch {
	case len(found) == 1:
		if a.addr != "" && a.sn != "" && !strings.EqualFold(found[0].Serial, a.sn) {
			fmt.Fprintf(c.errOut, "warning: -sn %s given, but the cube at that address is %s; using %s\n", a.sn, found[0].Serial, found[0].Serial)
		}
		return &found[0], "", nil
	case len(found) > 1:
		var sns []string
		for _, cb := range found {
			sns = append(sns, cb.Serial)
		}
		return nil, "", fmt.Errorf("cube restore: the server manages %s; name one with -sn", strings.Join(sns, ", "))
	case a.addr != "":
		return nil, "manages no Cube at " + a.addr, nil
	case len(served) == 0:
		return nil, "manages no Cube", nil
	}
	return nil, "does not manage the Cube " + a.sn, nil
}

// cubeHasAddress says whether given is where the server reaches cb, or
// where cb's proxy is reached.
func cubeHasAddress(cb apiCube, given string) bool {
	host, port, err := net.SplitHostPort(env.WithPort(given))
	if err != nil {
		return false
	}
	match := func(addr string, proxy bool) bool {
		if addr == "" {
			return false
		}
		h, p, err := net.SplitHostPort(env.WithPort(addr))
		if err != nil || p != port {
			return false
		}
		// A proxy that listens on every interface is reached at each
		// of this computer's addresses.
		if proxy && (h == "" || net.ParseIP(h).IsUnspecified()) {
			return atThisComputer(host)
		}
		return sameHost(h, host)
	}
	if match(cb.Address, false) || match(cb.ConfiguredAddress, false) || match(cb.ProxyAddress, true) {
		return true
	}
	for _, addr := range cb.ProxyListening {
		if match(addr, true) {
			return true
		}
	}
	return false
}

// hostIPs are the addresses of a host, itself where it is one.
func hostIPs(host string) []net.IP {
	if ip := net.ParseIP(host); ip != nil {
		return []net.IP{ip}
	}
	ips, _ := net.LookupIP(host)
	return ips
}

// sameHost says whether two hosts name an address in common.
func sameHost(a, b string) bool {
	if strings.EqualFold(a, b) {
		return true
	}
	bs := hostIPs(b)
	for _, x := range hostIPs(a) {
		for _, y := range bs {
			if x.Equal(y) {
				return true
			}
		}
	}
	return false
}

// atThisComputer says whether host is this computer.
func atThisComputer(host string) bool {
	own, _ := netif.InterfaceAddrs()
	for _, ip := range hostIPs(host) {
		if ip.IsLoopback() {
			return true
		}
		for _, a := range own {
			if n, ok := a.(*net.IPNet); ok && n.IP.Equal(ip) {
				return true
			}
		}
	}
	return false
}

// get asks the server, waiting restoreReadWait at most.
func (c *cubeRestoreCLI) get(ctx context.Context, api *serveAPI, path string, out any) error {
	ctx, cancel := context.WithTimeout(ctx, restoreReadWait)
	defer cancel()
	return api.do(ctx, http.MethodGet, path, nil, out)
}

// refused is a request's error as the command ends with it: the server's
// words, and for a key that does not do what is missing.
func refused(err error) error {
	var ae *apiError
	if errors.As(err, &ae) {
		switch ae.Status {
		case http.StatusUnauthorized:
			return fmt.Errorf("cube restore: %w. Set %s, in the environment or the settings file, to an API key with the capability \"restore\", "+
				"or restore straight to the Cube with -direct", err, tokenVar)
		case http.StatusForbidden:
			return fmt.Errorf("cube restore: %w. The key of %s needs the capability \"restore\"; -direct restores straight to the Cube", err, tokenVar)
		}
	}
	return fmt.Errorf("cube restore: %w", err)
}

// apiCode is the code of the API's error answer, "" for none.
func apiCode(err error) string {
	var ae *apiError
	var e struct {
		Code string `json:"code"`
	}
	if errors.As(err, &ae) {
		_ = json.Unmarshal(ae.Body, &e)
	}
	return e.Code
}

// throughServe has the server plan the restore of cube, asks, starts it
// and watches it to its end.
func (c *cubeRestoreCLI) throughServe(ctx context.Context, api *serveAPI, a cubeRestoreArgs, f *backup.File, cube apiCube) error {
	data, err := os.ReadFile(a.from)
	if err != nil {
		return err
	}
	contentType := "application/json"
	if ext := strings.ToLower(filepath.Ext(a.from)); ext == ".yaml" || ext == ".yml" {
		contentType = "application/yaml"
	}
	if a.gapGiven {
		fmt.Fprintln(c.errOut, "note: -gap has no effect through the server, which paces its commands itself")
	}
	if showHidden {
		fmt.Fprintln(c.errOut, "note: -show-hidden has no effect through the server, which has its own list of hidden devices")
	}
	q := url.Values{}
	if a.opts.Portal {
		q.Set("portal", "true")
	}
	if a.opts.State {
		q.Set("state", "true")
	}
	if a.skip != "" {
		q.Set("skip", a.skip)
	}
	base := "/api/v1/cubes/" + url.PathEscape(cube.Serial) + "/restore"
	post := func(ctx context.Context, wait time.Duration, path string, q url.Values, out any) error {
		ctx, cancel := context.WithTimeout(ctx, wait)
		defer cancel()
		if len(q) > 0 {
			path += "?" + q.Encode()
		}
		return api.send(ctx, http.MethodPost, path, contentType, data, out)
	}
	for changed := 0; ; changed++ {
		var p apiRestorePlan
		if err := post(ctx, restorePlanWait, base+"/plan", q, &p); err != nil {
			return refused(err)
		}
		fmt.Fprintf(c.out, "backup from %s taken %s; cube %s fw %s, duty cycle %d%%, %d free slots; through the server at %s\n",
			f.Cube.Serial, f.TakenAt.Format(time.RFC3339), cube.Serial, cube.Firmware, p.Budget.DutyCyclePct, p.Budget.FreeMemorySlots, api.base)
		steps := make([]string, len(p.Steps))
		for i, s := range p.Steps {
			steps[i] = s.What
		}
		notes := p.Notes
		if p.Waits {
			notes = append(notes, fmt.Sprintf("the restore costs about %.0f%% of the duty cycle and waits at %d%% on its way; it goes on by itself", p.DutyCostPct, p.CeilingPct))
		}
		printPlanSteps(c.out, notes, steps, p.RadioCommands)
		if len(steps) == 0 || a.dry {
			return nil
		}
		// -yes answers a changed plan once: a plan that changes again
		// is not followed by itself.
		if a.yes && changed > 1 {
			return fmt.Errorf("cube restore: the plan changed again; nothing was sent")
		}
		if !a.yes && !c.confirmed() {
			return fmt.Errorf("cube restore: cancelled")
		}
		start := url.Values{"plan": {p.Plan}}
		for k, v := range q {
			start[k] = v
		}
		watch, stop := c.interrupt(ctx)
		var started struct {
			ID string `json:"id"`
		}
		// Ctrl-C does not cut the start off, after which nobody would
		// know whether the restore runs.
		err := post(context.WithoutCancel(watch), restoreStartWait, base, start, &started)
		if err == nil {
			defer stop()
			return c.follow(watch, api, base, started.ID)
		}
		stop()
		var ae *apiError
		switch {
		case apiCode(err) == "restore_plan_changed":
			fmt.Fprintln(c.out, "the plan has changed meanwhile; nothing was sent")
		case errors.As(err, &ae):
			return refused(err)
		default:
			return fmt.Errorf("cube restore: %w. Whether the restore started is not known: look at the Cube's Backup and restore at %s", err, api.base)
		}
	}
}

// follow asks how the restore id goes until its end, and prints a line
// for each step's result and for each wait. ctx ends the watching alone.
func (c *cubeRestoreCLI) follow(ctx context.Context, api *serveAPI, path, id string) error {
	where := fmt.Sprintf("abort it at %s, on the Cube's Backup and restore, or with DELETE %s%s", api.base, api.base, path)
	detached := func() error {
		return fmt.Errorf("cube restore: no longer watching; the restore goes on on the server: %s", where)
	}
	shown := map[int]string{}
	parted := map[int]bool{}
	waiting := ""
	for {
		var r apiRestore
		if err := c.get(ctx, api, path, &r); err != nil {
			if ctx.Err() != nil {
				return detached()
			}
			return fmt.Errorf("cube restore: %w. The restore may go on on the server: %s", err, where)
		}
		if r.ID != id {
			return fmt.Errorf("cube restore: the server no longer shows this restore (%s); look at its log at %s", id, api.base)
		}
		for i, s := range r.Steps {
			if s.NoRoom && !parted[i] {
				parted[i] = true
				fmt.Fprintf(c.out, "%2d. the device %s may be in no room. Retry puts it right, once the restore is over: "+
					"on the Cube's Backup and restore at %s, or with POST %s%s?retry=%s\n", i+1, s.Device, api.base, api.base, path, id)
			}
			state := s.State
			if state == "" && s.Result != nil { // a server that names no states
				state = "sent"
				if !s.Result.OK {
					state = "failed"
				}
			}
			var line string
			switch state {
			case "", "waiting", "sending":
				continue
			case "sent":
				line = "sent"
				if s.Result != nil && s.Result.OK {
					line = fmt.Sprintf("ok (duty cycle %d%%, %d free slots)", s.Result.Budget.DutyCyclePct, s.Result.Budget.FreeMemorySlots)
				}
			case "unsent":
				line = "not sent"
			case "unconfirmed":
				line = "not confirmed"
			case "partial":
				line = "confirmed in part"
			default:
				line = state
			}
			if state == "failed" && s.Result != nil && s.Result.Error != "" {
				line += ": " + s.Result.Error
			} else if s.Why != "" {
				line += ": " + cmp.Or(stepWhy[s.Why], s.Why)
			}
			if shown[i] != state {
				shown[i] = state
				fmt.Fprintf(c.out, "%2d. %s: %s\n", i+1, s.What, line)
			}
		}
		if r.Waiting != waiting {
			waiting = r.Waiting
			if waiting != "" {
				fmt.Fprintln(c.out, "waiting: "+waitingFor(r))
			}
		}
		switch r.State {
		case "running":
		case "done":
			fmt.Fprintf(c.out, "done: %d steps sent\n", r.Sent)
			return nil
		default:
			why := cmp.Or(r.Error, r.Code, r.State)
			aborted := r.Why == "aborted" || r.Code == "restore_aborted"
			interrupted := !aborted && (r.Why != "" || r.Code == "restore_interrupted")
			switch {
			case !aborted && !interrupted:
				return fmt.Errorf("cube restore: the restore failed after %d steps sent: %s", r.Sent, why)
			case r.Code == "restore_aborted":
				// The server's words for an abort and an interruption say
				// it all.
				return fmt.Errorf("cube restore: %s after %d steps sent", why, r.Sent)
			}
			end := "the restore was aborted"
			if interrupted {
				end = "the restore was interrupted"
				if reason := interruption[r.Why]; reason != "" {
					end += " (" + reason + ")"
				}
			}
			// A parted move's words stand beside the end.
			if r.Code != "" && r.Code != "restore_interrupted" {
				return fmt.Errorf("cube restore: %s after %d steps sent: %s", end, r.Sent, why)
			}
			return fmt.Errorf("cube restore: %s after %d steps sent", end, r.Sent)
		}
		select {
		case <-ctx.Done():
			return detached()
		case <-time.After(c.poll):
		}
	}
}

// stepWhy are the reasons of a step's state in words; a failed step's
// error says its own.
var stepWhy = map[string]string{
	"changed":     "changed by somebody since the plan",
	"gone":        "the device is no longer on the Cube or in its room",
	"move_failed": "the device's move did not get through",
	"ended":       "the backup's holiday has ended",
	"silent":      "no thermostat shows a state to compare with",
	"restart":     "sent again after a restart once already",
}

// interruption is why a restore was interrupted, in words.
var interruption = map[string]string{
	"idle":    "the Cube was not reachable for two hours",
	"away":    "the server was off for more than a day",
	"stopped": "the server stopped or the Cube was removed",
}

// waitingFor is what a waiting restore waits for.
func waitingFor(r apiRestore) string {
	switch r.Waiting {
	case "cube":
		return "for the Cube, which is not connected or does not answer"
	case "budget":
		duty := fmt.Sprintf("duty cycle %d%%", r.Budget.DutyCyclePct)
		if r.CountedPct > r.Budget.DutyCyclePct {
			duty = fmt.Sprintf("counted at %d%%, the Cube last reported %d%%: what was sent since counts too", r.CountedPct, r.Budget.DutyCyclePct)
		}
		return fmt.Sprintf("for the radio budget: %s (ceiling %d%%), %d free slots", duty, r.CeilingPct, r.Budget.FreeMemorySlots)
	case "queue":
		return "for other commands in the server's queue"
	case "reading":
		return "for a device to be read after a command was cut off"
	case "silent":
		return "for a device that fell silent"
	case "restart":
		return "after the server's restart"
	case "update":
		return "for a software update of the server"
	case "store":
		return "for the server's store, which did not take the restore"
	case "turn":
		return "for its turn: another Cube is sending"
	case "stuck":
		return "for the Cube, which takes commands and sends nothing on: reboot it"
	}
	return "(" + r.Waiting + ")"
}
