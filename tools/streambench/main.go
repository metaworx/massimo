// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

// Command streambench measures what the stream of all Cubes costs a
// server (AP HomePage v1.0, Block 5): the server held to one core, five
// fake Cubes, three clients. See README.md.
package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"go.metaworx.ch/massimo/internal/cubelan/fakecube"
	"go.metaworx.ch/massimo/internal/protocol/cube"
)

// The layouts of the clients' streams.
const (
	one    = "one Cube's stream per client"
	each   = "a stream of each Cube per client"
	merged = "the stream of all Cubes per client"
)

var layouts = []string{one, each, merged}

var (
	listen    = flag.String("listen", "127.0.0.1:8600", "the server's address")
	fakePort  = flag.Int("fake-port", 61700, "the first fake Cube's port on 127.0.0.1")
	discovery = flag.Int("discovery-port", 24700, "the server's discovery port on 127.0.0.1; the next one is searched")
	cubes     = flag.Int("cubes", 5, "fake Cubes")
	clients   = flag.Int("clients", 3, "clients")
	runs      = flag.Int("runs", 5, "runs of each layout")
	idleFor   = flag.Duration("idle", 20*time.Second, "how long the processor time is read with nothing changing")
	busyFor   = flag.Duration("events", 30*time.Second, "how long the devices change")
	every     = flag.Duration("every", time.Second, "how often every thermostat changes, and the server polls")
	core      = flag.Int("core", -1, "the core the server is held to; -1 for the last one")
	binary    = flag.String("massimo", "", "the program to measure; empty builds it from this checkout")
)

// result is what one run measured.
type result struct {
	rssIdle, rssBusy   float64 // MB, the median of the samples
	cpuIdle, cpuBusy   float64 // ms of processor time per second
	delayP50, delayP95 float64 // ms
	reads              float64 // ms, the median of the page's first reads
	events             int     // events the clients received while they were timed
}

func main() {
	log.SetFlags(log.Ltime)
	flag.Parse()
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	dir, err := os.MkdirTemp("", "streambench")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	bin := *binary
	if bin == "" {
		bin = filepath.Join(dir, "massimo")
		build := exec.Command("go", "build", "-o", bin, "./cmd/massimo")
		build.Stdout, build.Stderr = os.Stderr, os.Stderr
		if err := build.Run(); err != nil {
			return fmt.Errorf("building massimo (run make ui first): %w", err)
		}
	}
	if *core < 0 {
		*core = runtime.NumCPU() - 1
	}
	results := map[string][]result{}
	for n := range *runs {
		// the layouts take turns, so that the host's load falls on each
		for i := range layouts {
			l := layouts[(n+i)%len(layouts)]
			r, err := measure(bin, filepath.Join(dir, fmt.Sprintf("%d-%d", n, i)), l)
			if err != nil {
				return fmt.Errorf("%s: %w", l, err)
			}
			log.Printf("run %d, %s: %+v (load %s)", n+1, l, r, loadAverage())
			results[l] = append(results[l], r)
		}
	}
	report(results)
	return nil
}

func report(results map[string][]result) {
	fmt.Printf("\n%d fake Cubes, %d clients, %d runs each, every thermostat changing every %s; median (lowest to highest)\n\n", *cubes, *clients, *runs, *every)
	fmt.Println("| Measure | " + strings.Join(layouts, " | ") + " |")
	fmt.Println("|---|---|---|---|")
	for _, m := range []struct {
		name, form string
		of         func(result) float64
	}{
		{"resident memory, idle (MB)", "%.1f", func(r result) float64 { return r.rssIdle }},
		{"resident memory, under events (MB)", "%.1f", func(r result) float64 { return r.rssBusy }},
		{"processor time, idle (ms/s)", "%.1f", func(r result) float64 { return r.cpuIdle }},
		{"processor time, under events (ms/s)", "%.1f", func(r result) float64 { return r.cpuBusy }},
		{"delay of an event, median (ms)", "%.1f", func(r result) float64 { return r.delayP50 }},
		{"delay of an event, 95th percentile (ms)", "%.1f", func(r result) float64 { return r.delayP95 }},
		{"a page's first reads (ms)", "%.1f", func(r result) float64 { return r.reads }},
		{"events received by the clients", "%.0f", func(r result) float64 { return float64(r.events) }},
	} {
		fmt.Printf("| %s |", m.name)
		for _, l := range layouts {
			var v []float64
			for _, r := range results[l] {
				v = append(v, m.of(r))
			}
			slices.Sort(v)
			fmt.Printf(" "+m.form+" ("+m.form+" to "+m.form+") |", median(v), v[0], v[len(v)-1])
		}
		fmt.Println()
	}
}

// median is the middle value of a sorted list, 0 of an empty one.
func median(v []float64) float64 {
	if len(v) == 0 {
		return 0
	}
	return (v[(len(v)-1)/2] + v[len(v)/2]) / 2
}

// measure runs a server of its own over fresh fake Cubes, with the
// clients' streams in layout l.
func measure(bin, data, l string) (res result, err error) {
	fakes, serials, addrs, err := startFakes()
	defer func() {
		for _, f := range fakes {
			f.Close()
		}
	}()
	if err != nil {
		return res, err
	}
	if err := os.MkdirAll(data, 0o700); err != nil {
		return res, err
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	server := exec.CommandContext(ctx, "taskset", "-c", strconv.Itoa(*core), bin, "-data", data, "serve",
		"-listen", *listen, "-poll", every.String(), "-refresh", "0", "-discover-interval", "0",
		"-discover-listen", "127.0.0.1:"+strconv.Itoa(*discovery), "-discover-target", "127.0.0.1:"+strconv.Itoa(*discovery+1),
		"-announce=off", "-log-level", "warn", "-common-passwords=off")
	// nothing of the caller's settings: no .env, no token, no real Cube
	for _, e := range os.Environ() {
		if !strings.HasPrefix(e, "MASSIMO_") {
			server.Env = append(server.Env, e)
		}
	}
	server.Env = append(server.Env, "MASSIMO_ENV_FILE=/dev/null", "GOMAXPROCS=1")
	out, err := os.Create(filepath.Join(data, "server.log"))
	if err != nil {
		return res, err
	}
	defer out.Close()
	server.Stdout, server.Stderr = out, out
	if l, err := net.Listen("tcp", *listen); err != nil {
		return res, fmt.Errorf("the server's port: %w", err)
	} else {
		l.Close()
	}
	if err := server.Start(); err != nil {
		return res, err
	}
	// taskset execs the program: the process is the server's
	pid := server.Process.Pid
	defer func() {
		server.Process.Signal(os.Interrupt)
		server.Wait()
		if err != nil {
			b, _ := os.ReadFile(out.Name())
			err = fmt.Errorf("%w\n%s", err, b)
		}
	}()
	base := "http://" + *listen
	if err := poll("the server", func() bool { return get(base+"/healthz") == nil }); err != nil {
		return res, err
	}
	for i, sn := range serials {
		resp, err := http.Post(base+"/api/v1/cubes", "application/json", strings.NewReader(`{"serial":"`+sn+`","address":"`+addrs[i]+`"}`))
		if err != nil {
			return res, err
		}
		resp.Body.Close()
		if resp.StatusCode != http.StatusCreated {
			return res, fmt.Errorf("adding %s: %s", sn, resp.Status)
		}
	}
	for _, sn := range serials {
		if err := poll(sn, func() bool { return get(base+"/api/v1/cubes/"+sn+"/rooms") == nil }); err != nil {
			return res, err
		}
	}

	var (
		mu     sync.Mutex
		timing bool
		delays []float64
		wg     sync.WaitGroup
	)
	streams, stop := context.WithCancel(ctx)
	defer wg.Wait()
	defer stop()
	for c := range *clients {
		var paths []string
		switch l {
		case one:
			paths = []string{"/api/v1/cubes/" + serials[c%len(serials)] + "/events"}
		case each:
			for _, sn := range serials {
				paths = append(paths, "/api/v1/cubes/"+sn+"/events")
			}
		case merged:
			paths = []string{"/api/v1/events"}
		}
		for _, p := range paths {
			req, err := http.NewRequestWithContext(streams, "GET", base+p, nil)
			if err != nil {
				return res, err
			}
			resp, err := http.DefaultClient.Do(req)
			if err != nil {
				return res, err
			}
			if resp.StatusCode != http.StatusOK {
				return res, fmt.Errorf("%s: %s", p, resp.Status)
			}
			wg.Go(func() {
				defer resp.Body.Close()
				sc := bufio.NewScanner(resp.Body)
				sc.Buffer(nil, 1<<20)
				for sc.Scan() {
					data, ok := strings.CutPrefix(sc.Text(), "data: ")
					if !ok {
						continue
					}
					now := time.Now()
					var ev struct{ Time time.Time }
					if json.Unmarshal([]byte(data), &ev) != nil {
						continue
					}
					mu.Lock()
					if timing {
						delays = append(delays, float64(now.Sub(ev.Time))/float64(time.Millisecond))
					}
					mu.Unlock()
				}
			})
		}
	}
	// past the greetings and the first states
	time.Sleep(10 * time.Second)

	if res.cpuIdle, res.rssIdle, err = watch(pid, *idleFor, nil); err != nil {
		return res, err
	}

	mu.Lock()
	timing = true
	mu.Unlock()
	var reads []float64
	var changeErr error
	round, nextRead := 0, time.Now()
	change := func() {
		round++
		for _, f := range fakes {
			for rf := cube.RFAddress(0x0a0201); rf <= 0x0a0206; rf++ {
				t := 19 + float64(round%2)
				changeErr = errors.Join(changeErr, f.SetState(rf, fakecube.State{ActualTemp: &t}))
			}
		}
		// a page's first reads: each Cube's rooms and devices
		if time.Now().Before(nextRead) {
			return
		}
		nextRead = time.Now().Add(3 * time.Second)
		from := time.Now()
		for _, sn := range serials {
			changeErr = errors.Join(changeErr, get(base+"/api/v1/cubes/"+sn+"/rooms"), get(base+"/api/v1/cubes/"+sn+"/devices"))
		}
		reads = append(reads, float64(time.Since(from))/float64(time.Millisecond))
	}
	if res.cpuBusy, res.rssBusy, err = watch(pid, *busyFor, change); err != nil {
		return res, err
	}
	if changeErr != nil {
		return res, changeErr
	}
	mu.Lock()
	defer mu.Unlock()
	timing = false
	slices.Sort(delays)
	slices.Sort(reads)
	if len(delays) == 0 {
		return res, errors.New("no event reached a client")
	}
	res.delayP50, res.delayP95, res.events = median(delays), delays[len(delays)*95/100], len(delays)
	res.reads = median(reads)
	return res, nil
}

// startFakes starts the fake Cubes, each the rooms' house under a serial
// of its own.
func startFakes() (fakes []*fakecube.Server, serials, addrs []string, err error) {
	for i := range *cubes {
		greeting, err := fakecube.RoomsFixture()
		if err != nil {
			return fakes, nil, nil, err
		}
		sn := fmt.Sprintf("KEQ0000%d00", i+1)
		for j, m := range greeting {
			if m.Type == 'H' {
				_, rest, _ := strings.Cut(m.Data, ",")
				greeting[j].Data = sn + "," + rest
			}
		}
		f := &fakecube.Server{Greeting: greeting}
		addr, err := f.Start("127.0.0.1:" + strconv.Itoa(*fakePort+i))
		if err != nil {
			return fakes, nil, nil, err
		}
		fakes, serials, addrs = append(fakes, f), append(serials, sn), append(addrs, addr)
	}
	return fakes, serials, addrs, nil
}

func get(url string) error {
	resp, err := http.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if _, err := io.Copy(io.Discard, resp.Body); err != nil {
		return err
	}
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("%s: %s", url, resp.Status)
	}
	return nil
}

// poll asks ok until it says yes, for a minute.
func poll(what string, ok func() bool) error {
	for end := time.Now().Add(time.Minute); time.Now().Before(end); time.Sleep(100 * time.Millisecond) {
		if ok() {
			return nil
		}
	}
	return fmt.Errorf("%s did not answer within a minute", what)
}

// watch reads the process over d, calling change every -every: its
// processor time in ms per second, and the median of its resident memory
// in MB. Linux only, as it reads /proc.
func watch(pid int, d time.Duration, change func()) (cpu, rss float64, err error) {
	start, err := cpuTime(pid)
	if err != nil {
		return 0, 0, err
	}
	from := time.Now()
	var samples []float64
	tick := time.NewTicker(*every)
	defer tick.Stop()
	for time.Since(from) < d {
		if change != nil {
			change()
		}
		<-tick.C
		m, err := residentMB(pid)
		if err != nil {
			return 0, 0, err
		}
		samples = append(samples, m)
	}
	stop, err := cpuTime(pid)
	if err != nil {
		return 0, 0, err
	}
	slices.Sort(samples)
	return float64(stop-start) / float64(time.Millisecond) / time.Since(from).Seconds(), median(samples), nil
}

// cpuTime is the processor time the process's threads have used, from the
// scheduler's count, which is finer than /proc/<pid>/stat's ticks.
func cpuTime(pid int) (time.Duration, error) {
	tasks, err := filepath.Glob(fmt.Sprintf("/proc/%d/task/*/schedstat", pid))
	if err != nil || len(tasks) == 0 {
		return 0, fmt.Errorf("no processor time of process %d: %v", pid, err)
	}
	var sum time.Duration
	for _, t := range tasks {
		b, err := os.ReadFile(t)
		if err != nil {
			continue // a thread that ended
		}
		f := strings.Fields(string(b))
		if len(f) > 0 {
			n, _ := strconv.ParseInt(f[0], 10, 64)
			sum += time.Duration(n)
		}
	}
	return sum, nil
}

func residentMB(pid int) (float64, error) {
	b, err := os.ReadFile(fmt.Sprintf("/proc/%d/status", pid))
	if err != nil {
		return 0, err
	}
	for line := range strings.SplitSeq(string(b), "\n") {
		if v, ok := strings.CutPrefix(line, "VmRSS:"); ok {
			kb, err := strconv.ParseFloat(strings.Fields(v)[0], 64)
			return kb / 1024, err
		}
	}
	return 0, fmt.Errorf("no resident memory of process %d", pid)
}

func loadAverage() string {
	b, _ := os.ReadFile("/proc/loadavg")
	f := strings.Fields(string(b))
	if len(f) < 1 {
		return "unknown"
	}
	return f[0]
}
