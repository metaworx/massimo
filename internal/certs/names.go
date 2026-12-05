// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package certs

import (
	"errors"
	"fmt"
)

// The refusals of the names and the hook of ACME that CheckACMENames and
// CheckDNS01 give, so that a reload of the settings can say each by a
// code (cmd/massimo).
var (
	// ErrNoNames is ACME without names.
	ErrNoNames = errors.New("tls: -tls acme needs the names of -tls-names")
	// ErrHookNotExecutable is a DNS hook the system would not run.
	ErrHookNotExecutable = errors.New("is not executable")
	// ErrNameAddress is a name that is an IP address.
	ErrNameAddress = errors.New("an address gets no certificate")
	// ErrNameWildcard is a wildcard name without the DNS-01 challenge.
	ErrNameWildcard = errors.New("a wildcard needs the DNS-01 challenge")
	// ErrNameNotPublic is a name without a dot, no public DNS name.
	ErrNameNotPublic = errors.New("no public DNS name")
)

// NameError is a name, Name, no certificate is ordered for: Why is one
// of ErrNameAddress, ErrNameWildcard and ErrNameNotPublic, which
// errors.Is finds.
type NameError struct {
	Name string
	Why  error
	text string
}

// Error is the refusal's text, as the challenge words it.
func (e *NameError) Error() string { return e.text }

// Unwrap is Why.
func (e *NameError) Unwrap() error { return e.Why }

// nameError is the NameError of name for why, its text format with name
// as format's verb takes it.
func nameError(name string, why error, format string) error {
	return &NameError{Name: name, Why: why, text: fmt.Sprintf(format, name)}
}
