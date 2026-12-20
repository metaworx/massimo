// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package qrcode_test

import (
	"encoding/base64"
	"encoding/xml"
	"image/png"
	"strings"
	"testing"

	"go.metaworx.ch/massimo/internal/applink"
	"go.metaworx.ch/massimo/internal/qrcode"
	"go.metaworx.ch/massimo/internal/qrcode/qrtest"
)

// A link of a server, its CA and three addresses, which the pictures of
// the tests hold.
var link = applink.Link{Node: "01999999-0000-7000-8000-000000000001", CA: "SHA256:47DEQpj8HBSa+/TImW+5JCeuQeRkm5NMpJWZG3hSuFU",
	Addresses: []string{"https://heating.example.invalid/", "https://192.0.2.7:62910/", "https://massimo-00000001.local:62910/"}, Name: "box one"}.String()

// decodeSVG is the text of the code that an SVG of this package draws: its
// first rectangle is the white background, four modules of margin a side,
// and each of the others is a run of dark modules in one row.
func decodeSVG(t testing.TB, svg []byte) string {
	t.Helper()
	var doc struct {
		Rects []struct {
			X     int `xml:"x,attr"`
			Y     int `xml:"y,attr"`
			Width int `xml:"width,attr"`
		} `xml:"rect"`
	}
	if err := xml.Unmarshal(svg, &doc); err != nil || len(doc.Rects) < 2 {
		t.Fatalf("%v: %d rectangles", err, len(doc.Rects))
	}
	side := doc.Rects[0].Width // the white background, four modules of margin a side
	dark := map[[2]int]bool{}
	for _, r := range doc.Rects[1:] {
		for x := r.X; x < r.X+r.Width; x++ {
			dark[[2]int{x - 4, r.Y - 4}] = true
		}
	}
	return qrtest.Decode(t, side-8, func(x, y int) bool { return dark[[2]int{x, y}] })
}

// The image of a link's code reads back as the link: its modules, as the
// SVG's rectangles draw them, decode to the link's bytes.
func TestDataURLDecodes(t *testing.T) {
	t.Parallel()
	url, err := qrcode.DataURL(link)
	if err != nil {
		t.Fatal(err)
	}
	data, ok := strings.CutPrefix(url, "data:image/svg+xml;base64,")
	if !ok {
		t.Fatalf("no SVG's data URL: %.40q", url)
	}
	raw, err := base64.StdEncoding.DecodeString(data)
	if err != nil {
		t.Fatal(err)
	}
	got := decodeSVG(t, raw)
	if got != link {
		t.Errorf("the code holds %q, want %q", got, link)
	}
}

// The PNG of a link's code reads back as the link, and is short enough for
// an answer the app reads whole (64 KiB), the longest link included.
func TestPNGURLDecodes(t *testing.T) {
	t.Parallel()
	url, err := qrcode.PNGURL(link)
	if err != nil {
		t.Fatal(err)
	}
	data, ok := strings.CutPrefix(url, "data:image/png;base64,")
	if !ok {
		t.Fatalf("no PNG's data URL: %.40q", url)
	}
	img, err := png.Decode(base64.NewDecoder(base64.StdEncoding, strings.NewReader(data)))
	if err != nil {
		t.Fatal(err)
	}
	// four pixels a module, four modules of margin a side
	got := qrtest.Decode(t, img.Bounds().Dx()/4-8, func(x, y int) bool {
		r, _, _, _ := img.At((x+4)*4+1, (y+4)*4+1).RGBA()
		return r == 0
	})
	if got != link {
		t.Errorf("the code holds %q, want %q", got, link)
	}
	long := applink.Link{Node: strings.Repeat("a", 64), CA: "SHA256:47DEQpj8HBSa+/TImW+5JCeuQeRkm5NMpJWZG3hSuFU", Name: strings.Repeat("\u00e4", 80)}
	for range 6 {
		long.Addresses = append(long.Addresses, "https://[2001:db8:aaaa:bbbb:cccc:dddd:eeee:ffff]:62910/")
	}
	if url, err = qrcode.PNGURL(long.String()); err != nil || len(url) > 16<<10 {
		t.Errorf("the longest link: %d bytes, %v", len(url), err)
	}
}

// The terminal's half blocks read back as the link, black on white, with
// four modules of margin.
func TestTerminalDecodes(t *testing.T) {
	t.Parallel()
	text, err := qrcode.Terminal(link)
	if err != nil {
		t.Fatal(err)
	}
	var rows [][]rune
	for _, line := range strings.Split(strings.TrimSuffix(text, "\n"), "\n") {
		body, ok := strings.CutPrefix(line, "\x1b[30;107m")
		body, ok2 := strings.CutSuffix(body, "\x1b[0m")
		if !ok || !ok2 {
			t.Fatalf("a line without its colours: %q", line)
		}
		rows = append(rows, []rune(body))
	}
	side := len(rows[0])
	dark := func(x, y int) bool {
		x, y = x+4, y+4
		switch rows[y/2][x] {
		case '█':
			return true
		case '▀':
			return y%2 == 0
		case '▄':
			return y%2 == 1
		}
		return false
	}
	for x := -4; x < side-4; x++ {
		if dark(x, -4) || dark(x, -1) {
			t.Fatalf("a dark module in the margin, column %d", x)
		}
	}
	if got := qrtest.Decode(t, side-8, dark); got != link {
		t.Errorf("the code holds %q, want %q", got, link)
	}
}

func TestTooLong(t *testing.T) {
	t.Parallel()
	if _, err := qrcode.DataURL(strings.Repeat("a", 3000)); err == nil {
		t.Error("3000 bytes were drawn")
	}
	if _, err := qrcode.Terminal(strings.Repeat("a", 3000)); err == nil {
		t.Error("3000 bytes were drawn")
	}
}
