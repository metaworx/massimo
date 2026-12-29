// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package core

import (
	"bytes"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"time"

	"go.metaworx.ch/massimo/internal/serve"
	"go.metaworx.ch/massimo/internal/server"
)

// options is what Start's optionsJSON may hold; the package comment says
// what each key does. A key left out is nil or empty and takes the
// default.
type options struct {
	Version          string   `json:"version"`
	Proxy            []string `json:"proxy"`
	Announce         bool     `json:"announce"`
	Name             string   `json:"name"`
	PlainHTTP        string   `json:"plain_http"`
	PollInterval     *string  `json:"poll_interval"`
	RefreshInterval  *string  `json:"refresh_interval"`
	DiscoverInterval *string  `json:"discover_interval"`
}

// optionKeys are the keys of options, spelled as the JSON has them:
// encoding/json reads a key in any case, which a refusal of unknown keys
// must not let through.
var optionKeys = []string{"version", "proxy", "announce", "name", "plain_http", "poll_interval", "refresh_interval", "discover_interval"}

// parseOptions reads optionsJSON: empty and null are no options; a key
// that is not one of optionKeys, a value of the wrong kind and anything
// after the object are refused, naming what.
func parseOptions(optionsJSON string) (options, error) {
	var o options
	if strings.TrimSpace(optionsJSON) == "" {
		return o, nil
	}
	var keys map[string]json.RawMessage
	if err := json.Unmarshal([]byte(optionsJSON), &keys); err != nil {
		return options{}, fmt.Errorf("core: options: %w", err)
	}
	for k := range keys {
		if !slices.Contains(optionKeys, k) {
			return options{}, fmt.Errorf("core: options: unknown key %q (the keys are %s)", k, strings.Join(optionKeys, ", "))
		}
	}
	dec := json.NewDecoder(bytes.NewReader([]byte(optionsJSON)))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&o); err != nil {
		return options{}, fmt.Errorf("core: options: %w", err)
	}
	for _, d := range []struct {
		key string
		v   *string
	}{{"poll_interval", o.PollInterval}, {"refresh_interval", o.RefreshInterval}, {"discover_interval", o.DiscoverInterval}} {
		if _, err := duration(d.key, d.v); err != nil {
			return options{}, err
		}
	}
	if _, err := server.ParsePlainHTTP(o.PlainHTTP); err != nil {
		return options{}, fmt.Errorf("core: options: plain_http: %w", err)
	}
	return o, nil
}

// duration is an interval option: nil where it is not given, else a Go
// duration, 0 and "0" included, which is not negative.
func duration(key string, v *string) (*time.Duration, error) {
	if v == nil {
		return nil, nil
	}
	d, err := time.ParseDuration(*v)
	if err != nil {
		return nil, fmt.Errorf("core: options: %s: %w", key, err)
	}
	if d < 0 {
		return nil, fmt.Errorf("core: options: %s: %q is negative", key, *v)
	}
	return &d, nil
}

// version is the version the options give, else the default.
func (o options) version() string {
	if o.Version != "" {
		return o.Version
	}
	return defaultVersion
}

// fixedByApp is what the settings name as having decided a value that the
// app's options give (fixed_by).
const fixedByApp = "the app"

// config is the server's configuration for the options, over dataDir and
// listen: no proxy and no announcement unless the options ask, and the
// store's settings and the server's defaults for what they leave out. The
// certificate is renewed for a new address of the LAN, at a start and while
// the server runs (serve.TLS's RenewForAddress), which no option turns
// off: no command makes one on a phone. The page offers no switch for the
// maintenance mode: the app's App settings switch it, on and off
// (SetMaintenance). parseOptions has checked the options, so none of its
// parses fails.
func (o options) config(dataDir, listen string) serve.Config {
	cfg := serve.Config{
		Listen:  listen,
		DataDir: dataDir,
		Version: versionString(o.version()),
		Proxies: o.Proxy,
		Announce: serve.Announce{
			On:      o.Announce,
			Name:    o.Name,
			Version: o.version(),
			// The options decide, not the store's setting: the settings
			// show the announcement as fixed, instead of a choice that no
			// start of the core reads.
			FixedBy: fixedByApp,
		},
		TLS: serve.TLS{RenewForAddress: true},
		// the app's App settings end the maintenance mode, not the page: a
		// phone has no command line to switch it off
		NoMaintenanceSwitch: true,
	}
	if len(cfg.Proxies) == 0 {
		cfg.Proxies = []string{"off"}
	}
	cfg.PlainHTTP, _ = server.ParsePlainHTTP(o.PlainHTTP)
	cfg.PollInterval, _ = duration("poll_interval", o.PollInterval)
	cfg.RefreshInterval, _ = duration("refresh_interval", o.RefreshInterval)
	cfg.DiscoverInterval, _ = duration("discover_interval", o.DiscoverInterval)
	return cfg
}
