// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

//go:build !unix && !windows

package testkit

import "net"

// holdRefused is the weaker form for a platform that is neither unix nor
// Windows: the address of a listener closed at once, at a port the system
// chose. A dial to it is refused unless another program takes the port
// before the test dials, which nothing here prevents; release does
// nothing. The platforms the project ships for have the held socket.
func holdRefused() (addr string, release func(), err error) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return "", nil, err
	}
	addr = ln.Addr().String()
	if err := ln.Close(); err != nil {
		return "", nil, err
	}
	return addr, func() {}, nil
}
