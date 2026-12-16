// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

// Package qrtest reads back a QR code that package qrcode drew, for the
// tests of what draws one.
package qrtest

import (
	"testing"

	"rsc.io/qr/coding"
)

// Decode is the text of the code of size modules a side at level M and
// mask 0, dark saying whether the module at x and y is dark: the data
// bits where the standard places them, unmasked, read as one segment of
// bytes. It corrects no error, since a drawn picture has none.
func Decode(t testing.TB, size int, dark func(x, y int) bool) string {
	t.Helper()
	version := coding.Version((size - 17) / 4)
	if size < 21 || (size-17)%4 != 0 || version > coding.MaxVersion {
		t.Fatalf("qrtest: %d modules a side are no version's", size)
	}
	plan, err := coding.NewPlan(version, coding.M, 0)
	if err != nil {
		t.Fatalf("qrtest: %v", err)
	}
	var stream [4000]byte
	for y, row := range plan.Pixel {
		for x, p := range row {
			switch p.Role() {
			case coding.Data:
				if dark(x, y) != (p&coding.Black != 0) {
					stream[p.Offset()/8] |= 0x80 >> (p.Offset() % 8)
				}
			case coding.Position, coding.Alignment, coding.Timing, coding.Format, coding.PVersion:
				if dark(x, y) != (p&coding.Black != 0) {
					t.Fatalf("qrtest: the %v module at %d,%d is wrong", p.Role(), x, y)
				}
			}
		}
	}
	at := 0
	bits := func(n int) int {
		v := 0
		for range n {
			v = v<<1 | int(stream[at/8]>>(7-at%8)&1)
			at++
		}
		return v
	}
	if mode := bits(4); mode != 4 {
		t.Fatalf("qrtest: mode %d, not bytes", mode)
	}
	count := 8
	if version > 9 {
		count = 16
	}
	out := make([]byte, bits(count))
	for i := range out {
		out[i] = byte(bits(8))
	}
	return string(out)
}
