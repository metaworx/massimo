// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package totp

import (
	"encoding/base64"
	"errors"
	"fmt"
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

// QR returns the QR code of uri as an image's address: a data URL of an
// SVG, black rectangles on white, at error correction level M in the
// smallest version that holds the text.
func QR(uri string) (string, error) {
	text := coding.String(uri) // bytes: a link has lower-case letters
	version := coding.Version(coding.MinVersion)
	for text.Bits(version) > version.DataBytes(coding.M)*8 {
		if version == coding.MaxVersion {
			return "", errors.New("totp: the link is too long for a QR code")
		}
		version++
	}
	plan, err := coding.NewPlan(version, coding.M, 0)
	if err != nil {
		return "", fmt.Errorf("totp: QR code: %w", err)
	}
	c, err := plan.Encode(text)
	if err != nil {
		return "", fmt.Errorf("totp: QR code: %w", err)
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
