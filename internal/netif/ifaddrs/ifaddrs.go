// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

// Package ifaddrs reads this host's network interfaces and their addresses
// by the C library's getifaddrs (Get, with cgo on Linux and Android) and
// gives them in the forms of package net. netif uses it on Android, where
// an app may not list them as net does; bionic's getifaddrs asks without
// binding a netlink socket (b/155595000). From Android 11 it lists, for an
// app, the interfaces that have an address, and none of their MAC
// addresses.
package ifaddrs

import (
	"cmp"
	"net"
	"slices"
)

// Entry is one entry of getifaddrs' list: an interface itself, or one
// address of one.
type Entry struct {
	// Name is the interface's, without the ":<n>" of an IPv4 alias.
	Name  string
	Index int
	Flags net.Flags
	// HardwareAddr is in an entry of an interface itself alone.
	HardwareAddr net.HardwareAddr
	// Addr is the address of an entry of an address, nil in any other.
	Addr *net.IPNet
}

// List is getifaddrs' list.
type List []Entry

// Interfaces are the interfaces the entries name, each once, in the order
// of their indices, as net.Interfaces gives them but without an MTU.
func (l List) Interfaces() []net.Interface {
	at := map[int]int{}
	var out []net.Interface
	for _, e := range l {
		i, ok := at[e.Index]
		if !ok {
			i = len(out)
			at[e.Index] = i
			out = append(out, net.Interface{Index: e.Index, Name: e.Name, Flags: e.Flags})
		}
		if e.HardwareAddr != nil {
			out[i].HardwareAddr = e.HardwareAddr
		}
	}
	slices.SortFunc(out, func(a, b net.Interface) int { return cmp.Compare(a.Index, b.Index) })
	return out
}

// Addrs are the addresses of the interface with index, of every interface
// where index is 0, each a *net.IPNet, as (*net.Interface).Addrs and
// net.InterfaceAddrs give them.
func (l List) Addrs(index int) []net.Addr {
	var out []net.Addr
	for _, e := range l {
		if e.Addr != nil && (index == 0 || e.Index == index) {
			out = append(out, e.Addr)
		}
	}
	return out
}
