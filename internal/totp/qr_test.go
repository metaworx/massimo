// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package totp

import (
	"encoding/base64"
	"encoding/xml"
	"os"
	"strconv"
	"strings"
	"testing"
)

// svgDoc is what QR draws: an SVG of rectangles.
type svgDoc struct {
	XMLName xml.Name `xml:"http://www.w3.org/2000/svg svg"`
	ViewBox string   `xml:"viewBox,attr"`
	Width   int      `xml:"width,attr"`
	Height  int      `xml:"height,attr"`
	Rects   []struct {
		X      int    `xml:"x,attr"`
		Y      int    `xml:"y,attr"`
		Width  int    `xml:"width,attr"`
		Height int    `xml:"height,attr"`
		Fill   string `xml:"fill,attr"`
	} `xml:"rect"`
}

// drawn reads a data URL of QR back into its SVG and the modules it
// draws, a row per line, "#" a dark one, without the quiet zone, which it
// checks: white and four modules wide on every side.
func drawn(t *testing.T, url string) (svgDoc, string) {
	t.Helper()
	data, ok := strings.CutPrefix(url, "data:image/svg+xml;base64,")
	if !ok {
		t.Fatalf("no SVG's data URL: %.40q", url)
	}
	raw, err := base64.StdEncoding.DecodeString(data)
	if err != nil {
		t.Fatal(err)
	}
	var doc svgDoc
	if err := xml.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("%v\n%s", err, raw)
	}
	if len(doc.Rects) < 2 {
		t.Fatalf("%d rectangles", len(doc.Rects))
	}
	side := doc.Rects[0].Width
	back := doc.Rects[0]
	if back.X != 0 || back.Y != 0 || back.Height != side || back.Fill != "#fff" {
		t.Fatalf("the first rectangle is no white background: %+v", back)
	}
	if want := "0 0 " + strconv.Itoa(side) + " " + strconv.Itoa(side); doc.ViewBox != want {
		t.Errorf("viewBox %q, want %q", doc.ViewBox, want)
	}
	dark := make([][]byte, side)
	for y := range dark {
		dark[y] = []byte(strings.Repeat(".", side))
	}
	for _, r := range doc.Rects[1:] {
		if r.X < 4 || r.Y < 4 || r.X+r.Width > side-4 || r.Y+r.Height > side-4 || r.Width < 1 || r.Height != 1 || r.Fill != "" {
			t.Fatalf("a rectangle in the quiet zone, or of another shape: %+v", r)
		}
		for x := r.X; x < r.X+r.Width; x++ {
			dark[r.Y][x] = '#'
		}
	}
	var modules strings.Builder
	for _, row := range dark[4 : side-4] {
		modules.Write(row[4 : side-4])
		modules.WriteByte('\n')
	}
	return doc, modules.String()
}

// The QR code of a known link: version 6, the smallest that holds its 96
// bytes at level M, 41 modules a side and four of quiet zone around them.
// testdata/qr_anna.txt is that link's matrix as another encoder makes it,
// the Python package qrcode, at level M and mask 0.
func TestQRKnownLink(t *testing.T) {
	t.Parallel()
	uri := URI(rfcSecret, "anna", "massimo.local")
	url, err := QR(uri)
	if err != nil {
		t.Fatal(err)
	}
	doc, modules := drawn(t, url)
	want, err := os.ReadFile("testdata/qr_anna.txt")
	if err != nil {
		t.Fatal(err)
	}
	// a checkout may end the file's lines with CRLF
	if w := strings.ReplaceAll(string(want), "\r\n", "\n"); modules != w {
		t.Errorf("the modules:\n%swant:\n%s", modules, w)
	}
	if doc.ViewBox != "0 0 49 49" || doc.Width != 196 || doc.Height != 196 {
		t.Errorf("the SVG's size: viewBox %q, %d × %d; want 49 modules of 4 pixels", doc.ViewBox, doc.Width, doc.Height)
	}
}

// A link with a name of 254 characters and a long host name is held.
func TestQRLongName(t *testing.T) {
	t.Parallel()
	url, err := QR(URI(rfcSecret, strings.Repeat("n", 242)+"@example.org", strings.Repeat("h", 63)))
	if err != nil {
		t.Fatal(err)
	}
	drawn(t, url)
}

// What no QR code holds is an error.
func TestQRTooLong(t *testing.T) {
	t.Parallel()
	if _, err := QR(strings.Repeat("a", 3000)); err == nil {
		t.Error("3000 bytes were drawn")
	}
}
