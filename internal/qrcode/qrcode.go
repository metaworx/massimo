// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

// Package qrcode draws a text's QR code, as an image for a page and as
// half blocks for a terminal, at error correction level M in the
// smallest version that holds the text.
package qrcode

import (
	"bytes"
	"encoding/base64"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"strings"

	"rsc.io/qr/coding"
)

const (
	// quiet is the width, in modules, of the white margin a reader of QR
	// codes needs around one.
	quiet = 4
	// modulePixels is a module's side in the image's own size.
	modulePixels = 4
)

// encode returns the code of text's bytes, at level M and mask 0.
func encode(text string) (*coding.Code, error) {
	enc := coding.String(text) // bytes: a link has lower-case letters
	version := coding.Version(coding.MinVersion)
	for enc.Bits(version) > version.DataBytes(coding.M)*8 {
		if version == coding.MaxVersion {
			return nil, errors.New("qrcode: the text is too long for a QR code")
		}
		version++
	}
	plan, err := coding.NewPlan(version, coding.M, 0)
	if err != nil {
		return nil, fmt.Errorf("qrcode: %w", err)
	}
	c, err := plan.Encode(enc)
	if err != nil {
		return nil, fmt.Errorf("qrcode: %w", err)
	}
	return c, nil
}

// DataURL returns the QR code of text as an image's address: a data URL
// of an SVG, black rectangles on white.
func DataURL(text string) (string, error) {
	c, err := encode(text)
	if err != nil {
		return "", err
	}
	side := c.Size + 2*quiet
	var svg strings.Builder
	fmt.Fprintf(&svg, `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %d %d" width="%d" height="%d" shape-rendering="crispEdges">`,
		side, side, side*modulePixels, side*modulePixels)
	fmt.Fprintf(&svg, `<rect width="%d" height="%d" fill="#fff"/>`, side, side)
	// A rectangle for each run of dark modules in a row.
	for y := range c.Size {
		for x := 0; x < c.Size; x++ {
			if !c.Black(x, y) {
				continue
			}
			from := x
			for c.Black(x+1, y) {
				x++
			}
			fmt.Fprintf(&svg, `<rect x="%d" y="%d" width="%d" height="1"/>`, from+quiet, y+quiet, x-from+1)
		}
	}
	svg.WriteString(`</svg>`)
	return "data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString([]byte(svg.String())), nil
}

// PNGURL returns the QR code of text as an image's address: a data URL of
// a PNG, black on white, a fiftieth of the SVG's length for a long text.
func PNGURL(text string) (string, error) {
	c, err := encode(text)
	if err != nil {
		return "", err
	}
	side := (c.Size + 2*quiet) * modulePixels
	img := image.NewPaletted(image.Rect(0, 0, side, side), color.Palette{color.White, color.Black})
	for y := range side {
		for x := range side {
			if c.Black(x/modulePixels-quiet, y/modulePixels-quiet) {
				img.SetColorIndex(x, y, 1)
			}
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return "", fmt.Errorf("qrcode: %w", err)
	}
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(buf.Bytes()), nil
}

// Terminal returns the QR code of text as lines of half blocks, two rows
// of modules a line, black on white by ANSI colours, so that it reads on
// a dark terminal and on a light one.
func Terminal(text string) (string, error) {
	c, err := encode(text)
	if err != nil {
		return "", err
	}
	// Black on bright white; a dark module is the foreground.
	const on, off = "\x1b[30;107m", "\x1b[0m"
	var b strings.Builder
	for y := -quiet; y < c.Size+quiet; y += 2 {
		b.WriteString(on)
		for x := -quiet; x < c.Size+quiet; x++ {
			switch top, bottom := c.Black(x, y), c.Black(x, y+1); {
			case top && bottom:
				b.WriteRune('█')
			case top:
				b.WriteRune('▀')
			case bottom:
				b.WriteRune('▄')
			default:
				b.WriteByte(' ')
			}
		}
		b.WriteString(off + "\n")
	}
	return b.String(), nil
}
