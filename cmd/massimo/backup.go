// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package main

import (
	"bufio"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"
	"time"

	"go.metaworx.ch/massimo/internal/backup"
	"go.metaworx.ch/massimo/internal/cubeio"
	"go.metaworx.ch/massimo/internal/cubelan"
	"go.metaworx.ch/massimo/internal/engine"
	"go.metaworx.ch/massimo/internal/env"
	"go.metaworx.ch/massimo/internal/protocol/cube"
	"go.metaworx.ch/massimo/internal/store"
)

// connectCube connects to a Cube and waits for the greeting.
func connectCube(ctx context.Context, addr string) (*cubelan.Client, error) {
	logger, err := newLogger(os.Stderr)
	if err != nil {
		return nil, err
	}
	c := cubelan.New(cubelan.Options{Addr: addr, Logger: logger})
	go c.Run(ctx)
	select {
	case <-c.Ready():
		return c, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-time.After(30 * time.Second):
		return nil, fmt.Errorf("no greeting from %s within 30 s", addr)
	}
}

// fetchNTP asks the Cube for its NTP servers.
func fetchNTP(ctx context.Context, c *cubelan.Client) ([]string, error) {
	reply, err := c.Send(ctx, cube.CmdGetNTP)
	if err != nil {
		return nil, err
	}
	return cube.ParseNTPServers(reply.Data), nil
}

// runBackup saves everything the Cube reports into a file.
func runBackup(args []string) error {
	fs := newFlagSet(cmdCubeBackup)
	addr := fs.String("addr", "", "Cube address, `host[:port]`")
	out := fs.String("out", "", "output `file`; .yaml/.yml writes YAML, anything else JSON (default: massimo-backup-<serial>-<time>.json)")
	yamlOut := fs.Bool("yaml", false, "write YAML instead of JSON when -out is not given")
	snFlag(fs)
	fs.Usage = func() {
		fmt.Fprint(fs.Output(), "usage: massimo cube backup [-addr <ip>] [-out file]\n\nSave the Cube's rooms, device names, thermostat settings, week programs,\nNTP servers and time zone rules, together with the raw protocol lines.\n\n")
		fs.PrintDefaults()
	}
	if err := parseFlags(fs, args); err != nil {
		return err
	}
	if err := noLeftover(fs); err != nil {
		return err
	}
	if err := defaultAddr(addr, cmdCubeBackup); err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	c, err := connectCube(ctx, *addr)
	if err != nil {
		return err
	}
	ntp, err := fetchNTP(ctx, c)
	if err != nil {
		fmt.Fprintln(os.Stderr, "warning: NTP servers not read:", err)
	}
	useDeviceSerial(c.Snapshot().Hello().Serial)
	hidden, err := hiddenSet(c.Snapshot())
	if err != nil {
		return err
	}
	f, err := backup.Take(c.Snapshot(), ntp, versionString(), time.Now(), hidden)
	if err != nil {
		return err
	}
	path := *out
	if path == "" {
		ext := "json"
		if *yamlOut {
			ext = "yaml"
		}
		path = f.DefaultName(ext)
	}
	if err := f.Save(path); err != nil {
		return err
	}
	fmt.Printf("saved %s: cube %s fw %s, %d rooms, %d devices, %d lines\n", path, f.Cube.Serial, f.Cube.Firmware, len(f.Rooms), len(f.Devices), len(f.Lines))
	stop()
	return nil
}

// lateChangeNote is what restore says before every plan: a device shows a
// change minutes after it was made, and what a running serve has on its
// way is not known here (AP ConfigWrites v1.5, D9-D).
const lateChangeNote = "a setting or week program changed in the last few minutes may not show yet and is then missed here; run this again a few minutes later"

// printRestorePlan prints what restoring f to the Cube that greeted with
// h takes: the notes and the steps of p, or that there are none.
func printRestorePlan(w io.Writer, f *backup.File, h *cube.Hello, p *backup.Plan) {
	fmt.Fprintf(w, "backup from %s taken %s; cube %s fw %s, duty cycle %d%%, %d free slots\n",
		f.Cube.Serial, f.TakenAt.Format(time.RFC3339), h.Serial, h.FirmwareVersion, h.DutyCycle, h.FreeMemorySlots)
	steps := make([]string, len(p.Steps))
	radio := 0
	for i, s := range p.Steps {
		steps[i] = s.What
		for _, l := range s.Command.Lines {
			if l.Type == 's' {
				radio++
			}
		}
	}
	printPlanSteps(w, append([]string{lateChangeNote}, p.Notes...), steps, radio)
}

// printPlanSteps prints a plan's notes and its steps, or that there are
// none.
func printPlanSteps(w io.Writer, notes, steps []string, radio int) {
	for _, n := range notes {
		fmt.Fprintln(w, "note:", n)
	}
	if len(steps) == 0 {
		fmt.Fprintln(w, "nothing to do: the cube shows what the backup holds")
		return
	}
	for i, s := range steps {
		fmt.Fprintf(w, "%2d. %s\n", i+1, s)
	}
	fmt.Fprintf(w, "%d steps, %d radio commands\n", len(steps), radio)
}

const restoreUsage = `usage: massimo cube restore -from <file> [-sn <serial>] [-addr <ip>] [-dry-run] [-yes] [-portal] [-state] [-skip groups] [-direct] [-gap <pause>]

Write a backup back to the Cube. Only settings that differ are sent.
The server running on this computer does the restore: it must manage the
Cube, named by -sn, by -addr (the Cube's or its proxy's) or as its only
one. It waits for the duty cycle and goes on by itself; Ctrl-C ends only
the watching. MASSIMO_API_TOKEN is the key shown to the server: none on
an open server, else one with the capability "restore".
-direct goes straight to the Cube instead: needed without a running
server and for a Cube it does not manage, where -dry-run alone works
without it.
Devices in the backup that are not paired with the Cube are reported;
pairing cannot be restored over the LAN.

`

// runRestore compares a backup with the Cube and writes the differences,
// through this computer's server or, with -direct, itself.
func runRestore(args []string) error {
	fs := newFlagSet(cmdCubeRestore)
	var a cubeRestoreArgs
	fs.StringVar(&a.addr, "addr", "", "Cube address, `host[:port]`")
	fs.StringVar(&a.from, "from", "", "backup `file` (JSON or YAML)")
	fs.BoolVar(&a.dry, "dry-run", false, "only print what would be sent")
	fs.BoolVar(&a.yes, "yes", false, "do not ask before sending")
	fs.BoolVar(&a.opts.Portal, "portal", false, "also restore the portal URL and whether the Cube polls it")
	fs.BoolVar(&a.opts.State, "state", false, "also re-apply each thermostat's mode and setpoint from the backup's state section")
	fs.StringVar(&a.skip, "skip", "", "comma-separated `groups` to leave alone: names, settings, programs, clock")
	fs.DurationVar(&a.gap, "gap", 200*time.Millisecond, "pause between commands (with -direct; the server paces its own)")
	direct := fs.Bool("direct", false, "restore straight to the Cube, not through the server")
	snFlag(fs)
	fs.Usage = func() {
		fmt.Fprint(fs.Output(), restoreUsage)
		fs.PrintDefaults()
	}
	if err := parseFlags(fs, args); err != nil {
		return err
	}
	if err := noLeftover(fs); err != nil {
		return err
	}
	fs.Visit(func(f *flag.Flag) { a.gapGiven = a.gapGiven || f.Name == "gap" })
	if *direct && proxyMode == env.ProxyRequired {
		return fmt.Errorf("%s: -direct and -no-direct exclude each other", cmdCubeRestore)
	}
	a.direct = *direct || proxyMode == env.ProxySkip
	a.sn = selectedSN
	if a.from == "" {
		return fmt.Errorf("%s: -from is required", cmdCubeRestore)
	}
	for _, g := range strings.Split(a.skip, ",") {
		switch strings.TrimSpace(g) {
		case "":
		case "names":
			a.opts.SkipNames = true
		case "settings":
			a.opts.SkipSettings = true
		case "programs":
			a.opts.SkipPrograms = true
		case "clock":
			a.opts.SkipClock = true
		default:
			return fmt.Errorf("%s: unknown -skip group %q", cmdCubeRestore, g)
		}
	}
	listen, tls := listenSettings()
	c := &cubeRestoreCLI{dir: dataDir(), listen: listen, tls: tls, token: os.Getenv(tokenVar),
		in: os.Stdin, out: os.Stdout, errOut: os.Stderr, poll: restorePoll, interrupt: interruptContext, again: args}
	if _, err := os.Stat(store.Path(c.dir)); errors.Is(err, os.ErrNotExist) && implicitDataDir() {
		c.serviceDir = serviceStoreDir()
	}
	return c.run(context.Background(), a)
}

// interruptContext is ctx ended by Ctrl-C.
func interruptContext(ctx context.Context) (context.Context, context.CancelFunc) {
	return signal.NotifyContext(ctx, os.Interrupt)
}

// direct restores straight to the Cube; with why, the server does not
// restore it, only the plan is printed (-dry-run), and then says what
// restoring takes.
func (c *cubeRestoreCLI) direct(ctx context.Context, a cubeRestoreArgs, f *backup.File, why, then string) error {
	addr := a.addr
	if addr == "" {
		mode := proxyMode
		if a.direct {
			mode = env.ProxySkip
		}
		var err error
		if addr, err = env.ResolveAddr(cmdCubeRestore, a.sn, mode, c.errOut); err != nil {
			return err
		}
	}
	ctx, stop := c.interrupt(ctx)
	defer stop()
	cl, err := connectCube(ctx, addr)
	if err != nil {
		return err
	}
	useDeviceSerial(cl.Snapshot().Hello().Serial)
	opts := a.opts
	if opts.Hidden, err = hiddenDevices(); err != nil {
		return err
	}
	opts.ShowHidden = showHidden
	cur := backup.Current{Snapshot: cl.Snapshot()}
	if !opts.SkipClock {
		if cur.NTP, err = fetchNTP(ctx, cl); err != nil {
			fmt.Fprintln(c.errOut, "warning: NTP servers not read:", err)
		}
	}
	p, err := backup.NewPlan(f, cur, opts)
	if err != nil {
		return err
	}
	printRestorePlan(c.out, f, cl.Snapshot().Hello(), p)
	if why != "" {
		fmt.Fprintf(c.out, "only the plan: %s; %s\n", why, then)
	}
	if p.Empty() || a.dry {
		return nil
	}
	if !a.yes && !c.confirmed() {
		return fmt.Errorf("%s: cancelled", cmdCubeRestore)
	}
	logger, err := newLogger(os.Stderr)
	if err != nil {
		return err
	}
	q := engine.NewQueue(cl, engine.Options{Gap: a.gap, Logger: logger})
	go q.Run(ctx)
	results, err := p.Run(ctx, cubeio.Writer{Client: cl, Queue: q}, func(i int, s backup.Step, r engine.Result) {
		status := fmt.Sprintf("ok (duty cycle %d%%, %d free slots)", r.Budget.DutyCyclePct, r.Budget.FreeMemorySlots)
		if r.Err != nil {
			status = "failed: " + r.Err.Error()
		}
		fmt.Fprintf(c.out, "%2d. %s: %s\n", i+1, s.What, status)
	})
	if err != nil {
		return err
	}
	fmt.Fprintf(c.out, "done: %d steps sent\n", len(results))
	return nil
}

// confirmed asks the restore's question; only y and yes say yes.
func (c *cubeRestoreCLI) confirmed() bool {
	fmt.Fprint(c.errOut, "send these to the cube? [y/N] ")
	var line string
	if c.in != nil {
		line, _ = bufio.NewReader(c.in).ReadString('\n')
	}
	a := strings.ToLower(strings.TrimSpace(line))
	return a == "y" || a == "yes"
}
