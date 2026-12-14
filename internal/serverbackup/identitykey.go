// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package serverbackup

// The key file in a restore (AP ServerTrust v1.1, Block 2, D20-D;
// docs/store.md, "The key file and the backups"). A backup holds
// identity.key only where the server that made it was started with the
// option that includes it, so a restore of users and sign-in finds its
// key file in one of four places, in this order:
//
//   - the backup's identity.key;
//   - the backup's opaque.key, a backup made before identity.key (its
//     node.key joins no record);
//   - this box's own key file, where it is the one the backup's record
//     of the keys names;
//   - the file the admin named (RestoreOptions.IdentityKey), checked
//     against the backup's record.
//
// With none a restore of users and sign-in is refused, as it was for a
// backup without opaque.key (ErrNoIdentityKey). A key that this box's
// record lists as replaced on purpose is refused from every place.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"

	"go.metaworx.ch/massimo/internal/env"
	"go.metaworx.ch/massimo/internal/store"
)

// ErrNoIdentityKey is a restore of users and sign-in that finds no key
// file: the backup holds none, and this box's is not the one its record
// names, and none was named. The store would reseal every live secret
// with a key made for the occasion and then lost. It is an
// ErrNotABackup, whose code the API gives it.
var ErrNoIdentityKey = fmt.Errorf("%w: the backup holds no key file (identity.key), which the sealed secrets of what is restored "+
	"(and, with users and sign-in, the passwords) need: this box's key file is not the one the backup's record names, and none was named (-identity-key)", ErrNotABackup)

// ErrKeyStaysLocal is a push by hand of a backup that holds the key file
// to a target that is not local, on a box that does not put the key file
// into its backups (the backup taken before a restore that changes the
// box's key holds it whatever the option says, and stays on the box).
var ErrKeyStaysLocal = errors.New("serverbackup: this backup holds the box's key file, which stays on the box: " +
	"it is not copied to a target that is not local unless the server runs with -key-in-backups")

// holdsKeyFile says whether the backup's manifest, as the catalogue
// holds it, lists the key file.
func holdsKeyFile(b store.ServerBackup) bool {
	var m struct {
		Files Files `json:"files"`
	}
	return json.Unmarshal(b.Manifest, &m) == nil && m.Files.Key
}

// KeySource is where the key file of a restore comes from.
type KeySource string

// The places of the key file.
const (
	// KeyFromBackup is the backup's identity.key.
	KeyFromBackup KeySource = "backup"
	// KeyFromOldBackup is the opaque.key of a backup made before
	// identity.key.
	KeyFromOldBackup KeySource = "backup-opaque"
	// KeyFromBox is this box's own key file, the one the backup's record
	// names.
	KeyFromBox KeySource = "box"
	// KeyFromFile is the file the admin named.
	KeyFromFile KeySource = "file"
)

// PlanKeys is what a restore says of the box's keys before it runs:
// whether the box takes a key file, from where, the fingerprints of its
// keys before and after, and what stops working.
type PlanKeys struct {
	// Taken is a restore of users and sign-in, which places the key file.
	Taken bool `json:"taken"`
	// Source is where the key file comes from; "" where none is found.
	Source KeySource `json:"source,omitempty"`
	// Before are the fingerprints of this box's keys now, After those it
	// has once the restore is done; nil where there are none.
	Before *store.KeyFingerprints `json:"before,omitempty"`
	After  *store.KeyFingerprints `json:"after,omitempty"`
	// Changes says that the box's keys differ afterwards.
	Changes bool `json:"changes"`
	// FormerAdded is how many former keys of the backup's box the restore
	// adds to this box's record of former keys (a backup that proves its
	// record, by its signature under the key file's signing key): backups
	// that those keys signed show as this box's afterwards. Never an entry
	// the record has already.
	FormerAdded int `json:"former_added,omitempty"`
	// Shared says that the key is another box's, which then shares it
	// with this one.
	Shared bool `json:"shared"`
	// Effects say in plain English what changes and what stops working.
	Effects []string `json:"effects,omitempty"`
}

// chooseKey finds the key file of a restore among the four places and
// sets the key on the opened backup, with the options to open the
// backup's store with: its key file where it holds one, else the key
// given or none.
func (c *Catalogue) chooseKey(ob *openedBackup, o RestoreOptions) (store.Options, error) {
	opts := store.Options{Version: c.Version, Logger: slog.New(slog.DiscardHandler)}
	var err error
	if ob.rec, ob.hasRec, err = store.ReadKeyRecord(ob.dir); err != nil {
		return opts, fmt.Errorf("serverbackup: the backup's store: %w", err)
	}
	if ob.m.Files.Layout == 0 {
		// A backup of the layout before the key file predates records: one
		// in it was put there, and is ignored.
		ob.rec, ob.hasRec = store.KeyRecord{}, false
	}
	for _, from := range []struct {
		role   Role
		source KeySource
	}{{RoleIdentityKey, KeyFromBackup}, {RoleOpaqueKey, KeyFromOldBackup}} {
		f, ok := ob.file(from.role)
		if !ok {
			continue
		}
		b, err := readInner(ob.dir, f.Name)
		if err != nil {
			return opts, err
		}
		if ob.key, err = store.ParseIdentityKey(b); err != nil {
			return opts, fmt.Errorf("%w: the backup's %s: %w", ErrNotABackup, f.Name, err)
		}
		ob.keySource = from.source
		// The node.key of a backup is no key of this box: it joins no
		// record. A box that restores a backup of its own, made before
		// the key file, has it in its record already; the box of another
		// backup brings its former keys in its record (mergeFormer).
		// The copy is opened with the key given, so that opening it writes
		// no record of keys into it: what its record lists is what the
		// box that made it wrote, never what this open derived from its
		// files (its node.key above all).
		opts.IdentityKey = ob.key
		return opts, nil
	}
	// A backup without a key file: this box's, where the record says so,
	// else the file named; the store checks it against the record.
	if live := c.Store.Keys(); live != nil && ob.hasRec {
		if fp, err := live.Fingerprints(); err == nil && fp == ob.rec.KeyFingerprints {
			ob.key, ob.keySource = live.Raw, KeyFromBox
		}
	}
	if ob.key == nil && o.IdentityKey != nil {
		if ob.key, err = store.ParseIdentityKey(o.IdentityKey); err != nil {
			return opts, fmt.Errorf("serverbackup: the key file named: %w", err)
		}
		if !ob.hasRec {
			// Nothing to check the key against: a backup of the layout with
			// a key file always has a record.
			ob.key = nil
			return opts, fmt.Errorf("%w: the backup holds no record of its keys, so the key file named cannot be checked against it", ErrNotABackup)
		}
		ob.keySource = KeyFromFile
	}
	if ob.key == nil {
		opts.NoKeys = true
		return opts, nil
	}
	opts.IdentityKey = ob.key
	return opts, nil
}

// proves says that the backup's manifest is signed by the signing key
// that the key file taken from it derives: its maker held that key file,
// so the record of keys it carries is the record of that key's box
// (proof of possession; nothing in the backup is believed without it).
// A backup of the layout before the key file is signed by a node.key
// that no key file derives, so it proves nothing; neither does a key of
// this box's (the box's own record is the authority) nor a key named
// where the signature is not by it.
func (ob *openedBackup) proves() bool {
	if ob.key == nil || ob.m.Files.Layout == 0 || !ob.sig.Valid || ob.keySource == KeyFromBox || ob.keySource == KeyFromOldBackup {
		return false
	}
	sign, err := store.DeriveSigningKey(ob.key)
	return err == nil && ob.sig.publicKey.Equal(sign.Public())
}

// planKeys says what the restore does to the box's keys. Whether the
// key is another box's is decided by its fingerprints: a key this box's
// record lists among its former keys was this box's.
func (c *Catalogue) planKeys(ctx context.Context, ob *openedBackup, sel Selection) PlanKeys {
	p := PlanKeys{Taken: sel.Has(ScopeUsers), Source: ob.keySource}
	if live := c.Store.Keys(); live != nil {
		if fp, err := live.Fingerprints(); err == nil {
			p.Before, p.After = &fp, &fp
		}
	}
	if !p.Taken || ob.key == nil {
		return p
	}
	ks, err := store.DeriveKeys(ob.key)
	if err != nil {
		return p
	}
	fp, err := ks.Fingerprints()
	if err != nil {
		return p
	}
	p.After = &fp
	p.Changes = p.Before == nil || *p.Before != fp
	rec, ok, err := c.Store.KeyRecord(ctx)
	if !ok || err != nil {
		rec = store.KeyRecord{}
	}
	if p.Changes && !rec.HasFormer(fp) {
		p.Shared = true
	}
	if ob.proves() && ob.hasRec {
		p.FormerAdded = len(store.FormerToAdd(rec, ob.rec, p.Before, fp, ""))
	}
	if !p.Changes {
		return p.withFormer()
	}
	p.Effects = append(p.Effects,
		"this box takes the key file of the backup: its CA key and its signing key change, so that apps and browsers that trust this box's CA trust anew",
		"the passwords and sealed secrets of this box's users are replaced with the backup's, and every sealed secret is sealed again with the new key",
		"backups this box made before are still its own: its record keeps the signing key it had")
	if p.Shared {
		p.Effects = append(p.Effects, "the backup is another box's: that box keeps the same key file, and the two boxes share their keys until one of them takes a new one")
	}
	return p.withFormer()
}

// withFormer adds the line about the former keys the restore adds, after
// the others.
func (p PlanKeys) withFormer() PlanKeys {
	if p.FormerAdded > 0 {
		p.Effects = append(p.Effects, fmt.Sprintf("the backup brings %d former key(s) of its box, which are added to this box's record of former keys: backups they signed show as this box's, and a key the backup lists as replaced on purpose is refused afterwards", p.FormerAdded))
	}
	return p
}

// keepKeyOption puts this box's line of the option that includes the key
// file into the settings file a restore takes from a backup: the
// backup's own lines of it go, and the line the box's file has now is
// appended at the end of the text: it is the only line of the option
// left in it, so that no order of lines decides. The option is the
// box's, and no restore changes it (D20-D).
func keepKeyOption(backup, box []byte) []byte {
	isOption := func(line string) bool {
		k, _, ok := strings.Cut(strings.TrimPrefix(strings.TrimSpace(line), "export "), "=")
		return ok && env.NameKey(strings.TrimSpace(k)) == env.NameKey(env.KeyInBackups)
	}
	text, bom := strings.CutPrefix(string(backup), "\xEF\xBB\xBF")
	var kept []string
	for _, line := range strings.Split(text, "\n") {
		if !isOption(line) {
			kept = append(kept, line)
		}
	}
	out := strings.Join(kept, "\n")
	boxText, _ := strings.CutPrefix(string(box), "\xEF\xBB\xBF")
	for _, line := range strings.Split(boxText, "\n") {
		if isOption(line) {
			if out != "" && !strings.HasSuffix(out, "\n") {
				out += "\n"
			}
			out += strings.TrimRight(line, "\r") + "\n"
			break
		}
	}
	if bom {
		out = "\xEF\xBB\xBF" + out
	}
	return []byte(out)
}

// asKeyMismatch wraps an error of the store that says that the key
// given is not the backup's, for the answer.
func asKeyMismatch(err error) error {
	if errors.Is(err, store.ErrKeyMismatch) {
		return fmt.Errorf("serverbackup: the key file named is not the one this backup's record names: %w", err)
	}
	return err
}
