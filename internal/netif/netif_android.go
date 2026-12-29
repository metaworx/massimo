// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

//go:build android && cgo

package netif

import (
	"net"

	"go.metaworx.ch/massimo/internal/netif/ifaddrs"
)

func interfaces() ([]net.Interface, error) {
	l, err := ifaddrs.Get()
	if err != nil {
		return nil, err
	}
	return l.Interfaces(), nil
}

func interfaceAddrs() ([]net.Addr, error) {
	l, err := ifaddrs.Get()
	if err != nil {
		return nil, err
	}
	return l.Addrs(0), nil
}

func addrs(ifi net.Interface) ([]net.Addr, error) {
	l, err := ifaddrs.Get()
	if err != nil {
		return nil, err
	}
	return l.Addrs(ifi.Index), nil
}
