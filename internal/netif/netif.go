// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

// Package netif lists this host's network interfaces and their addresses
// for every part of the server that asks: nothing else lists them
// (TestListingGoesThroughNetif). From Android 11 an app may not bind a
// netlink route socket (b/155595000, golang/go#40569), so net.Interfaces,
// net.InterfaceAddrs and (*net.Interface).Addrs fail there. On Android the
// listing is the C library's getifaddrs (netif/ifaddrs), which asks without
// binding one; on every other system, and in an Android build without cgo,
// it is package net's own.
package netif

import "net"

// Interfaces are this host's network interfaces, as net.Interfaces gives
// them.
func Interfaces() ([]net.Interface, error) { return interfaces() }

// InterfaceAddrs are the unicast addresses of every interface, as
// net.InterfaceAddrs gives them.
func InterfaceAddrs() ([]net.Addr, error) { return interfaceAddrs() }

// Addrs are the addresses of ifi, as (*net.Interface).Addrs gives them.
func Addrs(ifi net.Interface) ([]net.Addr, error) { return addrs(ifi) }
