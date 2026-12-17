// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

// A device's identity (AP Apartments v1.1, Block 1; docs/store.md section
// 5, migration 0300): a UUIDv8 (RFC 9562) built from three parts, each
// also a column of the devices row, so that a search uses an index and
// never a LIKE on the uuid.
//
// The layout, 128 bits:
//
//	bits 0..47   the first 48 bits of device_key:
//	             HMAC-SHA-256(tenant.id, device serial), cut to 60 bits,
//	             its bits 59..12. The same on every Cube, so one physical
//	             device is found across Cubes.
//	bits 48..51  the version (8).
//	bits 52..63  the last 12 bits of device_key, its bits 11..0.
//	bits 64..65  the variant (10).
//	bits 66..113 the Cube's keyed part: HMAC-SHA-256(tenant.id, Cube
//	             serial), cut to 48 bits, held through cube_id.
//	bits 114..127 life: 0, 1, 2, … on that Cube.
//
// The key is tenant.id, so a plain hash of a ten-character serial cannot
// be reversed by trying them all, and it is the same on every node of the
// tenant. key_tenant keeps the tenant.id a row's key was made with, so a
// restore onto a box with another tenant.id still matches: a sighting
// looks under the current tenant.id first, then under each key_tenant the
// table holds. The key hides serials from scoped and API-only users, not
// from holders of settings, who can read tenant.id.

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
)

// deviceKeyBits and cubeKeyBits are the widths of the two keyed parts;
// lifeBits the width of the life. Together with the six fixed bits they
// fill the 128 bits of a UUID.
const (
	deviceKeyBits = 60
	cubeKeyBits   = 48
	lifeBits      = 14
)

// MaxLife is the highest life number a device uuid holds, its life
// bits all set: a life above it is refused.
const MaxLife = 1<<lifeBits - 1

// deviceKey returns the 60-bit keyed part of a device's uuid, as 8 bytes
// with the low 60 bits set and the high 4 zero.
func deviceKey(tenantID, serial string) []byte {
	return keyed(tenantID, "device", serial, deviceKeyBits)
}

// cubeKey returns the 48-bit keyed part of a Cube's uuid, as 8 bytes
// with the low 48 bits set.
func cubeKey(tenantID, serial string) []byte {
	return keyed(tenantID, "cube", serial, cubeKeyBits)
}

// CubeKey is the keyed Cube part of a Cube's serial as the current tenant.id
// makes it: the 48 bits of cubeKey in 12 hexadecimal digits, which are bits
// 66..113 of the uuid of a device life keyed under the current tenant.id (a
// life matched under another key_tenant keeps the Cube part it was made
// with, DeviceByUUID). It names a Cube to a caller that is not to learn its
// serial (AP Apartments v1.4, Block 7, D13, P2). It fails where the tenant
// is not read.
func (s *Store) CubeKey(serial string) (string, error) {
	tenant, err := s.TenantID()
	if err != nil {
		return "", fmt.Errorf("store: a Cube's key part: %w", err)
	}
	if tenant == "" {
		return "", errors.New("store: a Cube's key part: no tenant.id")
	}
	return hex.EncodeToString(cubeKey(tenant, serial)[2:]), nil
}

// keyed returns the low bits of HMAC-SHA-256(tenantID, label + "\x00" +
// value), as 8 bytes. The label separates the two uses, so a device
// serial and a Cube serial that are equal do not share a key.
func keyed(tenantID, label, value string, bits int) []byte {
	mac := hmac.New(sha256.New, []byte(tenantID))
	mac.Write([]byte(label))
	mac.Write([]byte{0})
	mac.Write([]byte(strings.ToUpper(value)))
	sum := mac.Sum(nil)
	n := binary.BigEndian.Uint64(sum[:8])
	n >>= 64 - bits
	var out [8]byte
	binary.BigEndian.PutUint64(out[:], n)
	return out[:]
}

// deviceUUID builds a device's uuid from its keyed parts and its life.
// The device part's 60 bits split around the version nibble (bits 48..51),
// so every uuid of one physical device starts with the same 18 characters,
// the version digit (8) the fifteenth of them, and a life above 16383 is
// refused: 60 + 48 + 14 + 4 + 2 = 128 bits.
func deviceUUID(dev, cube []byte, life uint16) (string, error) {
	if life > 1<<lifeBits-1 {
		return "", fmt.Errorf("store: device life %d above %d", life, 1<<lifeBits-1)
	}
	d := binary.BigEndian.Uint64(dev)  // the low 60 bits
	c := binary.BigEndian.Uint64(cube) // the low 48 bits
	hi := (d>>12)<<16 | 0x8<<12 | d&0xfff
	lo := uint64(0b10)<<62 | c<<14 | uint64(life)
	var b [16]byte
	binary.BigEndian.PutUint64(b[0:8], hi)
	binary.BigEndian.PutUint64(b[8:16], lo)
	return uuidText(b), nil
}

// uuidText renders a UUID's 16 bytes in the 8-4-4-4-12 form.
func uuidText(b [16]byte) string {
	h := hex.EncodeToString(b[:])
	return fmt.Sprintf("%s-%s-%s-%s-%s", h[0:8], h[8:12], h[12:16], h[16:20], h[20:32])
}
