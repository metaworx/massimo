// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

//go:build !android || !cgo

package netif

import "net"

func interfaces() ([]net.Interface, error) { return net.Interfaces() }

func interfaceAddrs() ([]net.Addr, error) { return net.InterfaceAddrs() }

func addrs(ifi net.Interface) ([]net.Addr, error) { return ifi.Addrs() }
