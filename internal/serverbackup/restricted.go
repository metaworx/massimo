// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package serverbackup

// Which backups are restricted (docs/store.md, "A backup from before the
// box's key"; the owner's decision of 2026-12-16, D50-A): one that names
// this box and is not signed with its current key. A backup names this box
// by its node id, by a fingerprint of a key the box has or had, in its
// record of the keys, its key file or its manifest, or by being signed
// with one. After a new key every former key counts for nothing; a key of
// anybody's own never did. On a box that never took a new key itself
// (KeyRecord.TookNewKey), a backup signed with a key the box had before
// (the node.key of a build before the key file, the key a restore
// replaced) restores as it did, but for a key that its record, from
// another box's backup, lists as replaced on purpose.

import (
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"fmt"
	"slices"

	"go.metaworx.ch/massimo/internal/store"
)

// restrictedBackup says whether the opened backup is restricted.
func (c *Catalogue) restrictedBackup(ctx context.Context, ob *openedBackup) (bool, error) {
	current := c.Store.NodePublicKey()
	signed := func(k ed25519.PublicKey) bool { return k != nil && ob.sig.Valid && ob.sig.publicKey.Equal(k) }
	if signed(current) {
		return false, nil
	}
	rec, _, err := c.Store.KeyRecord(ctx)
	if err != nil {
		return false, fmt.Errorf("serverbackup: the record of this box's keys: %w", err)
	}
	// the fingerprints of the keys the box has and had
	mine := []string{rec.CA, rec.Signing, rec.Opaque}
	for _, k := range c.Store.NodeKeys() {
		mine = append(mine, store.Fingerprint(k))
	}
	for _, f := range rec.Former {
		mine = append(mine, f.Fingerprint)
	}
	mine = slices.DeleteFunc(mine, func(s string) bool { return s == "" })
	// what the backup says of its box
	theirs := []string{ob.rec.CA, ob.rec.Signing, ob.rec.Opaque}
	if pub, err := base64.StdEncoding.DecodeString(ob.m.Node.PublicKey); err == nil && len(pub) == ed25519.PublicKeySize {
		theirs = append(theirs, store.Fingerprint(pub))
	}
	if ob.sig.publicKey != nil {
		theirs = append(theirs, store.Fingerprint(ob.sig.publicKey))
	}
	if ob.key != nil {
		if ks, err := store.DeriveKeys(ob.key); err == nil {
			if fp, err := ks.Fingerprints(); err == nil {
				theirs = append(theirs, fp.CA, fp.Signing, fp.Opaque)
			}
		}
	}
	names := ob.nodeID == c.Store.NodeID() || slices.ContainsFunc(theirs, func(f string) bool { return f != "" && slices.Contains(mine, f) })
	switch {
	case !names:
		return false, nil
	case !rec.TookNewKey && !rec.SignerReplaced(ob.sig.publicKey) && slices.ContainsFunc(c.Store.NodeKeys(), signed):
		return false, nil
	}
	return true, nil
}
