// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

//go:build linux && cgo

package ifaddrs

import (
	"fmt"
	"net"
	"slices"
	"strings"
	"testing"

	"go.metaworx.ch/massimo/internal/testkit"
)

// On the Linux the test runs on, getifaddrs and package net list the same:
// every interface with its index, name, flags and MAC address, and its
// addresses with their masks. The list is read between two of net's, and
// again where those differ: an interface came or went meanwhile.
func TestGetListsWhatNetLists(t *testing.T) {
	t.Parallel()
	var got, want string
	same := testkit.Within(testkit.Wait, func() bool {
		before := netListing(t)
		l, err := Get()
		if err != nil {
			t.Fatal(err)
		}
		var lines []string
		for _, i := range l.Interfaces() {
			lines = append(lines, line(i, l.Addrs(i.Index)))
		}
		after := netListing(t)
		got, want = strings.Join(lines, "\n"), before
		return before == after && got == want
	})
	if !same {
		t.Errorf("getifaddrs:\n%s\nnet:\n%s", got, want)
	}
	// net.InterfaceAddrs holds every address, of every interface.
	l, err := Get()
	if err != nil {
		t.Fatal(err)
	}
	all, err := net.InterfaceAddrs()
	if err != nil {
		t.Fatal(err)
	}
	if g, w := sorted(l.Addrs(0)), sorted(all); g != w {
		t.Errorf("every address: %s, want %s", g, w)
	}
}

// netListing is package net's listing, a line an interface.
func netListing(t *testing.T) string {
	t.Helper()
	ifs, err := net.Interfaces()
	if err != nil {
		t.Fatal(err)
	}
	var lines []string
	for _, i := range ifs {
		a, err := i.Addrs()
		if err != nil {
			t.Fatal(err)
		}
		lines = append(lines, line(i, a))
	}
	return strings.Join(lines, "\n")
}

// line is an interface and its addresses in one line, but its MTU.
func line(i net.Interface, a []net.Addr) string {
	return fmt.Sprintf("%d %s %s %s [%s]", i.Index, i.Name, i.Flags, i.HardwareAddr, sorted(a))
}

// sorted are addresses in their text, in the text's order.
func sorted(a []net.Addr) string {
	s := make([]string, len(a))
	for i, v := range a {
		s[i] = v.String()
	}
	slices.Sort(s)
	return strings.Join(s, " ")
}
