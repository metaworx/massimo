// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

// The box's one key file, identity.key (AP ServerTrust v1.1, Block 2;
// docs/store.md, "The key file"): 96 bytes in one PEM block, the bytes
// that opaque.key held before it, so that a box that had one keeps its
// OPAQUE keys and its sealed secrets. Every key of the box derives from
// them, each with a label of its own:
//
//   - the OPAQUE keys are the file's own bytes (opaque.go) and the key of
//     the sealed secrets derives as it did (secret.go);
//   - the CA key, P-256, with HKDF-SHA256 and the label of caLabel;
//   - the signing key, Ed25519, with the label of signingLabel; it signs
//     the backups' manifests and takes the place of node.key.
//
// The known-answer vectors are in testdata/identity_key_vector.json,
// which the Go tests read and a later Kotlin test reads too.
//
// opaque.key and node.key stay beside it, unused, for one release, so
// that a build before this one finds its files (a rollback); both key
// files present with different bytes refuse the start. The store keeps a
// record of the keys' public parts in the setting keys.record (D14-A), a
// self-check and never a source of trust: the start refuses a key file
// the record does not name, and a store that has a record, a user of
// version 2 or a sealed secret and no key file.

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/elliptic"
	"crypto/hkdf"
	"crypto/sha256"
	"crypto/x509"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/bytemare/opaque"

	"go.metaworx.ch/massimo/internal/safefile"
)

// IdentityKeyFileName is the box's key file in the data directory.
const IdentityKeyFileName = "identity.key"

// IdentityKeyLen is the length of the key file's bytes: the OPAQUE key
// pair's private number (32) and the seed of the per-user keys (64).
const IdentityKeyLen = 96

// identityPEM is the PEM block type of identity.key.
const identityPEM = "MASSIMO IDENTITY KEY"

// The HKDF labels of the derived keys. The CA key's is tried with a
// number after it, from 1, where its 32 bytes are no P-256 scalar
// (caLabelN), a case that happens about once in 2^32 keys.
const (
	caLabel      = "massimo identity ca v1"
	signingLabel = "massimo identity signing v1"
)

// maxDeriveTries bounds the numbers tried for the CA key's label: the
// chance of a miss is about 2^-32 each, so a second try is already a
// rarity, and 64 failing is not a chance event.
const maxDeriveTries = 64

// KeyRecordKey is the setting that holds the record of the keys, in the
// identity's family of settings but never in the identity scope of a
// restore, which takes node.id and tenant.id alone (restore.go): the
// record is the box's own.
const KeyRecordKey = "keys.record"

// KeyWarningKey is the setting that holds the state of the warning that
// the key file is not in backups (keywarning.go); it is the box's own,
// too.
const KeyWarningKey = "keys.warning"

// The reasons of a former key.
const (
	// FormerNodeKey is the key of node.key, which the signing key
	// derived from identity.key replaced at the first start of Block 2.
	FormerNodeKey = "node.key"
	// FormerRestore is a key that a restore of users and sign-in
	// replaced with the backup's.
	FormerRestore = "restore"
	// FormerNewKey is a key that the box replaced on purpose, after a
	// theft (NewKey): a restore never brings it back.
	FormerNewKey = "new-key"
)

// The kinds of a former key.
const (
	// KindSigning is a former Ed25519 signing key, its public half the
	// 32 raw bytes.
	KindSigning = "signing"
	// KindCA is a former CA key, its public half the DER of its
	// SubjectPublicKeyInfo.
	KindCA = "ca"
)

// Errors of the key file.
var (
	// ErrKeyMissing is a store that holds what its key file keeps open,
	// a record of its keys, a user of version 2 or a sealed secret, and
	// no key file: the start does not make a new one, which would lose
	// every password record and sealed secret without a word.
	ErrKeyMissing = errors.New("store: no key file")
	// ErrKeyMismatch is a key file that is not the one the record of the
	// keys names.
	ErrKeyMismatch = errors.New("store: the key file is not the one the store's record names")
	// ErrKeysDiffer is both key files present, with different bytes.
	ErrKeysDiffer = errors.New("store: identity.key and opaque.key differ")
	// ErrKeyReplaced is a key file whose keys the record lists as
	// replaced on purpose (FormerNewKey): a restore refuses it.
	ErrKeyReplaced = errors.New("store: this key was replaced after a theft and is never taken again")
)

// IdentityKeyPath returns the key file in the data directory dir.
func IdentityKeyPath(dir string) string { return filepath.Join(dir, IdentityKeyFileName) }

// ParseIdentityKey reads the key file's text: a PEM block of identity.key,
// or of opaque.key, whose bytes are the same. The returned bytes are a
// copy of the 96 the file holds.
func ParseIdentityKey(b []byte) ([]byte, error) {
	blk, _ := pem.Decode(b)
	if blk == nil || (blk.Type != identityPEM && blk.Type != opaquePEM) {
		return nil, fmt.Errorf("not a PEM %s", identityPEM)
	}
	if len(blk.Bytes) != IdentityKeyLen {
		return nil, fmt.Errorf("%d bytes, want %d", len(blk.Bytes), IdentityKeyLen)
	}
	// The OPAQUE half must be a valid key, so that no file starts a box
	// that cannot sign anyone in.
	if err := setOpaqueKey(mustOpaqueServer(), blk.Bytes); err != nil {
		return nil, err
	}
	return bytes.Clone(blk.Bytes), nil
}

// EncodeIdentityKey is the key file's text for 96 bytes.
func EncodeIdentityKey(key []byte) []byte {
	return pem.EncodeToMemory(&pem.Block{Type: identityPEM, Bytes: key})
}

// EncodeOpaqueKey is the text of opaque.key, the file of the build
// before, which a restore of the key places beside identity.key.
func EncodeOpaqueKey(key []byte) []byte {
	return pem.EncodeToMemory(&pem.Block{Type: opaquePEM, Bytes: key})
}

// mustOpaqueServer is a server without keys, to check a key file's
// bytes against; the configuration is a constant, so it cannot fail.
func mustOpaqueServer() *opaque.Server {
	srv, err := opaqueConf.Server()
	if err != nil {
		panic(fmt.Sprintf("store: opaque: %v", err))
	}
	return srv
}

// NewIdentityKey makes a key file's bytes: a new OPAQUE key pair's
// private number and a new seed.
func NewIdentityKey() []byte {
	sk, _ := opaqueConf.KeyGen()
	return append(sk.Encode(), opaqueConf.GenerateOPRFSeed()...)
}

// caLabelN is the CA key's label for the nth try: the first without a
// number.
func caLabelN(n int) string {
	if n == 0 {
		return caLabel
	}
	return caLabel + " " + strconv.Itoa(n)
}

// DeriveCAKey derives the CA's P-256 key from the key file's 96 bytes:
// HKDF-SHA256 with the label caLabel, 32 bytes, taken where they are a
// number from 1 to the group's order less one, else the next try, its
// number after the label ("massimo identity ca v1 1", then 2, …).
func DeriveCAKey(key []byte) (*ecdsa.PrivateKey, error) {
	if len(key) != IdentityKeyLen {
		return nil, fmt.Errorf("store: the key file has %d bytes, want %d", len(key), IdentityKeyLen)
	}
	return deriveCA(func(label string) ([]byte, error) { return hkdf.Key(sha256.New, key, nil, label, 32) })
}

// deriveCA is DeriveCAKey's retry rule over a source of the 32 bytes of
// a label, so that a test reaches the rare case, a first try out of
// range, which no key file makes on purpose.
func deriveCA(raw func(label string) ([]byte, error)) (*ecdsa.PrivateKey, error) {
	for n := 0; n < maxDeriveTries; n++ {
		b, err := raw(caLabelN(n))
		if err != nil {
			return nil, fmt.Errorf("store: the CA key: %w", err)
		}
		if k, err := ecdsa.ParseRawPrivateKey(elliptic.P256(), b); err == nil {
			return k, nil
		}
	}
	return nil, errors.New("store: the CA key: no scalar in range")
}

// DeriveSigningKey derives the node's Ed25519 signing key from the key
// file's 96 bytes: HKDF-SHA256 with the label signingLabel, 32 bytes,
// which are the key's seed.
func DeriveSigningKey(key []byte) (ed25519.PrivateKey, error) {
	if len(key) != IdentityKeyLen {
		return nil, fmt.Errorf("store: the key file has %d bytes, want %d", len(key), IdentityKeyLen)
	}
	seed, err := hkdf.Key(sha256.New, key, nil, signingLabel, ed25519.SeedSize)
	if err != nil {
		return nil, fmt.Errorf("store: the signing key: %w", err)
	}
	return ed25519.NewKeyFromSeed(seed), nil
}

// KeySet is what derives from a key file: the keys, held in memory.
type KeySet struct {
	// Raw is the key file's 96 bytes.
	Raw []byte
	// CA and Signing are the derived keys.
	CA      *ecdsa.PrivateKey
	Signing ed25519.PrivateKey
	// opaquePublic is the OPAQUE server's public key, 32 bytes.
	opaquePublic []byte
}

// DeriveKeys derives every key of the key file's bytes.
func DeriveKeys(key []byte) (*KeySet, error) {
	ca, err := DeriveCAKey(key)
	if err != nil {
		return nil, err
	}
	sign, err := DeriveSigningKey(key)
	if err != nil {
		return nil, err
	}
	g := opaqueConf.AKE.Group()
	sk, err := opaque.DeserializeScalar(g, key[:g.ScalarLength()])
	if err != nil {
		return nil, fmt.Errorf("store: %s: %w", IdentityKeyFileName, err)
	}
	return &KeySet{Raw: bytes.Clone(key), CA: ca, Signing: sign, opaquePublic: g.Base().Multiply(sk).Encode()}, nil
}

// Fingerprint is the SHA-256 of a key's public bytes as "SHA256:" and
// unpadded base64, the form an SSH key's fingerprint and a backup's node
// fingerprint have.
func Fingerprint(public []byte) string {
	sum := sha256.Sum256(public)
	return "SHA256:" + base64.RawStdEncoding.EncodeToString(sum[:])
}

// CAPublicDER is the DER of the CA key's SubjectPublicKeyInfo.
func (k *KeySet) CAPublicDER() ([]byte, error) {
	der, err := x509.MarshalPKIXPublicKey(&k.CA.PublicKey)
	if err != nil {
		return nil, fmt.Errorf("store: the CA key: %w", err)
	}
	return der, nil
}

// SigningPublic is the signing key's public half.
func (k *KeySet) SigningPublic() ed25519.PublicKey { return k.Signing.Public().(ed25519.PublicKey) }

// KeyFingerprints are the fingerprints of the keys' public parts: of the
// CA key's SubjectPublicKeyInfo, of the signing key and of the OPAQUE
// server's public key.
type KeyFingerprints struct {
	CA      string `json:"ca"`
	Signing string `json:"signing"`
	Opaque  string `json:"opaque"`
}

// Fingerprints are the fingerprints of the key set's public parts.
func (k *KeySet) Fingerprints() (KeyFingerprints, error) {
	der, err := k.CAPublicDER()
	if err != nil {
		return KeyFingerprints{}, err
	}
	return KeyFingerprints{CA: Fingerprint(der), Signing: Fingerprint(k.SigningPublic()), Opaque: Fingerprint(k.opaquePublic)}, nil
}

// OlderBackupsNote is what the warning about the key file says of the
// backups there may be from before (D28-A): each holds the key file, and
// so the keys derived from it. The warning of a new key file
// (OccasionNewKey) does not carry it: its keys derive from the new file,
// which no backup made before holds.
const OlderBackupsNote = "any backup made before still holds the key file; the keys derived from it, the box's CA included, " +
	"are known to whoever can open one; a new key closes that (massimo store new-key, with the server stopped)"

// FormerKey is a key the box had, which its record keeps, its public
// half only: a backup signed by a former signing key is still the box's
// (Verdict), and a key that was replaced on purpose is never taken again
// (FormerNewKey).
type FormerKey struct {
	Kind        string `json:"kind"`
	PublicKey   string `json:"public_key"` // base64 of the raw Ed25519 key, or the CA's SPKI DER
	Fingerprint string `json:"fingerprint"`
	Day         string `json:"day"` // when it was replaced, YYYY-MM-DD
	Reason      string `json:"reason"`
}

// KeyRecord is the setting keys.record: the keys' public parts, the keys
// the box had before, and whether the last start put the key file into
// backups (D20-D).
type KeyRecord struct {
	Version int `json:"version"`
	KeyFingerprints
	Former       []FormerKey `json:"former,omitempty"`
	KeyInBackups bool        `json:"key_in_backups"`
	// Announce says that a new key's fingerprints are still to be logged
	// (TakeNewKeyNotice).
	Announce bool `json:"announce,omitempty"`
	// TookNewKey says that this box itself took a new key (newkey.go):
	// then no key it had before counts for a backup (D50-A). A restore
	// never writes it: former keys that another box's backup brings do
	// not make this box one that took a new key.
	TookNewKey bool `json:"took_new_key,omitempty"`
}

// The record's version.
const keyRecordVersion = 1

// formerOf makes the record's entry of a former signing key.
func formerSigning(pub ed25519.PublicKey, day, reason string) FormerKey {
	return FormerKey{Kind: KindSigning, PublicKey: base64.StdEncoding.EncodeToString(pub), Fingerprint: Fingerprint(pub), Day: day, Reason: reason}
}

// formerCA makes the record's entry of a former CA key.
func formerCA(der []byte, day, reason string) FormerKey {
	return FormerKey{Kind: KindCA, PublicKey: base64.StdEncoding.EncodeToString(der), Fingerprint: Fingerprint(der), Day: day, Reason: reason}
}

// public is the former key's public bytes, nil where the record's text
// is not base64.
func (f FormerKey) public() []byte {
	b, err := base64.StdEncoding.DecodeString(f.PublicKey)
	if err != nil {
		return nil
	}
	return b
}

// has reports whether the record lists a former key of the kind with
// the fingerprint.
func (r KeyRecord) has(kind, fingerprint string) bool {
	for _, f := range r.Former {
		if f.Kind == kind && f.Fingerprint == fingerprint {
			return true
		}
	}
	return false
}

// HasFormer reports whether the record lists a former key, of any
// reason, that is one of the keys of fp: a key this box had once.
func (r KeyRecord) HasFormer(fp KeyFingerprints) bool {
	return r.has(KindCA, fp.CA) || r.has(KindSigning, fp.Signing)
}

// replaced reports whether the record lists, as replaced on purpose, one
// of the keys the key set derives (ErrKeyReplaced).
func (r KeyRecord) replaced(fp KeyFingerprints) bool {
	for _, f := range r.Former {
		if f.Reason == FormerNewKey && (f.Kind == KindCA && f.Fingerprint == fp.CA || f.Kind == KindSigning && f.Fingerprint == fp.Signing) {
			return true
		}
	}
	return false
}

// SignerReplaced reports whether the record lists pub as a signing key
// replaced on purpose.
func (r KeyRecord) SignerReplaced(pub ed25519.PublicKey) bool {
	return slices.ContainsFunc(r.Former, func(f FormerKey) bool {
		return f.Kind == KindSigning && f.Reason == FormerNewKey && len(pub) == ed25519.PublicKeySize && pub.Equal(ed25519.PublicKey(f.public()))
	})
}

// FormerSigningKeys are the former signing keys of the record.
func (r KeyRecord) FormerSigningKeys() []ed25519.PublicKey {
	var out []ed25519.PublicKey
	for _, f := range r.Former {
		if p := f.public(); f.Kind == KindSigning && len(p) == ed25519.PublicKeySize {
			out = append(out, ed25519.PublicKey(p))
		}
	}
	return out
}

// day is a time as the record dates a replaced key.
func day(t time.Time) string { return t.UTC().Format("2006-01-02") }

// keyRecord reads the record of the keys; false where there is none.
func (s *Store) keyRecord(ctx context.Context) (KeyRecord, bool, error) {
	raw, ok, err := s.Setting(ctx, KeyRecordKey)
	if err != nil || !ok {
		return KeyRecord{}, false, err
	}
	var r KeyRecord
	if err := json.Unmarshal(raw, &r); err != nil {
		return KeyRecord{}, false, fmt.Errorf("store: %s: %w", KeyRecordKey, err)
	}
	return r, true, nil
}

// KeyRecord returns the record of the keys, and whether the store has one.
func (s *Store) KeyRecord(ctx context.Context) (KeyRecord, bool, error) { return s.keyRecord(ctx) }

// writeKeyRecord writes the record of the keys.
func (s *Store) writeKeyRecord(ctx context.Context, r KeyRecord) error {
	r.Version = keyRecordVersion
	return s.SetSetting(ctx, KeyRecordKey, r)
}

// KeyInBackups reports whether the last start put the key file into
// backups, as the record says.
func (s *Store) KeyInBackups(ctx context.Context) (bool, error) {
	r, _, err := s.keyRecord(ctx)
	return r.KeyInBackups, err
}

// NoteKeyInBackups records whether this start puts the key file into
// backups, and says what the record held before; the server calls it at
// its start, with the option it was given (the start option is never a
// setting: it is the settings file's, D20-D).
func (s *Store) NoteKeyInBackups(ctx context.Context, on bool) (was bool, err error) {
	if err := s.writable(); err != nil {
		return false, err
	}
	s.keyMu.Lock()
	defer s.keyMu.Unlock()
	r, ok, err := s.keyRecord(ctx)
	if err != nil {
		return false, err
	}
	if !ok {
		return false, fmt.Errorf("store: no record of the keys")
	}
	if r.KeyInBackups == on {
		return on, nil
	}
	r.KeyInBackups = on
	return !on, s.writeKeyRecord(ctx, r)
}

// Keys returns the keys of the store, nil in a store opened without them
// (NoKeys) and in one read-only that could not read the key file.
func (s *Store) Keys() *KeySet { return s.keys }

// CAKey returns the CA's private key, nil where the store holds no keys.
func (s *Store) CAKey() *ecdsa.PrivateKey {
	if s.keys == nil {
		return nil
	}
	return s.keys.CA
}

// IdentityKeyBytes returns the key file's 96 bytes as the store holds
// them, a copy; nil where it holds none. It is for a backup that holds
// the key file (Inputs.KeyInBackups) and a restore that places it.
func (s *Store) IdentityKeyBytes() []byte {
	if s.keys == nil {
		return nil
	}
	return bytes.Clone(s.keys.Raw)
}

// NodeKeys returns the public keys that sign for this box: the current
// signing key first, then the former ones the record lists, which a
// backup of this box made before them is signed by.
func (s *Store) NodeKeys() []ed25519.PublicKey {
	var out []ed25519.PublicKey
	if pub := s.NodePublicKey(); pub != nil {
		out = append(out, pub)
	}
	return append(out, s.former...)
}

// ReadNodeKeys returns the public keys that sign for the box whose data
// directory is dir, the current first, read without opening the store
// for writing, so that a command can tell this box's backups from
// another's. The node.key of the build before, where one is there, is
// a key of the box as well, also before the first start of this build
// has joined it to the record: the backups that build made are signed
// with it.
func ReadNodeKeys(ctx context.Context, dir string) ([]ed25519.PublicKey, error) {
	out, err := readNodeKeys(ctx, dir)
	if err != nil {
		return nil, err
	}
	pub, perr := ReadNodePublicKey(dir)
	if perr == nil && !slices.ContainsFunc(out, func(k ed25519.PublicKey) bool { return k.Equal(pub) }) {
		out = append(out, pub)
	}
	if len(out) == 0 {
		return nil, perr
	}
	return out, nil
}

// readNodeKeys is ReadNodeKeys's part that reads the key file and the
// record; none where the directory holds no key file.
func readNodeKeys(ctx context.Context, dir string) ([]ed25519.PublicKey, error) {
	var out []ed25519.PublicKey
	for _, name := range []string{IdentityKeyFileName, OpaqueKeyFileName} {
		b, err := os.ReadFile(filepath.Join(dir, name))
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("store: %w", err)
		}
		key, err := ParseIdentityKey(b)
		if err != nil {
			return nil, fmt.Errorf("store: %s: %w", filepath.Join(dir, name), err)
		}
		sign, err := DeriveSigningKey(key)
		if err != nil {
			return nil, err
		}
		out = append(out, sign.Public().(ed25519.PublicKey))
		break
	}
	if len(out) == 0 {
		return nil, nil
	}
	if _, err := os.Stat(Path(dir)); err != nil {
		return out, nil
	}
	st, err := OpenReadOnly(dir, Options{NoKeys: true, Logger: slog.New(slog.DiscardHandler)})
	if err != nil {
		return out, nil
	}
	defer st.Close()
	if r, ok, err := st.keyRecord(ctx); err == nil && ok {
		out = append(out, r.FormerSigningKeys()...)
	}
	return out, nil
}

// ReadCAKey derives the CA's private key from the key file of the data
// directory dir, read without opening the store, for a command beside a
// running server and a server without a store: identity.key, else the
// opaque.key of the build before; fs.ErrNotExist where there is neither.
func ReadCAKey(dir string) (*ecdsa.PrivateKey, error) {
	for _, name := range []string{IdentityKeyFileName, OpaqueKeyFileName} {
		p := filepath.Join(dir, name)
		b, err := os.ReadFile(p)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("store: %w", err)
		}
		key, err := ParseIdentityKey(b)
		if err != nil {
			return nil, fmt.Errorf("store: %s: %w", p, err)
		}
		return DeriveCAKey(key)
	}
	return nil, fmt.Errorf("store: no key file in %s: %w", dir, fs.ErrNotExist)
}

// ReadKeyRecord returns the record of the keys of the store in dir,
// opened read-only and without keys, and whether it has one: for a
// backup's copy, whose key file is not yet chosen.
func ReadKeyRecord(dir string) (KeyRecord, bool, error) {
	st, err := OpenReadOnly(dir, Options{NoKeys: true, Logger: slog.New(slog.DiscardHandler)})
	if err != nil {
		return KeyRecord{}, false, err
	}
	defer st.Close()
	return st.keyRecord(context.Background())
}

// readKeyFiles reads the two key files of the data directory: the bytes
// each holds, nil where it is not there.
func (s *Store) readKeyFiles() (identity, opq []byte, err error) {
	read := func(name string) ([]byte, error) {
		p := filepath.Join(s.dir, name)
		b, err := os.ReadFile(p)
		switch {
		case errors.Is(err, fs.ErrNotExist):
			return nil, nil
		case err != nil:
			return nil, fmt.Errorf("store: %w", err)
		}
		key, err := ParseIdentityKey(b)
		if err != nil {
			return nil, fmt.Errorf("store: %s: %w", p, err)
		}
		return key, nil
	}
	if identity, err = read(IdentityKeyFileName); err != nil {
		return nil, nil, err
	}
	if opq, err = read(OpaqueKeyFileName); err != nil {
		return nil, nil, err
	}
	return identity, opq, nil
}

// createKeyFile makes a key file of the data directory where there is
// none, mode 0600, whole and synced, and reports whether it did: the
// text is written to a file of its own and linked to the name, which
// fails where the name exists, so that two opens of one fresh directory
// never replace each other's key (the one that finds it made reads it).
// The new file takes the owner of the opaque.key beside it, else of the
// database, so that a command run as root right after an upgrade does
// not make a key file the service cannot read. A file system without
// hard links makes the name itself, exclusively.
func (s *Store) createKeyFile(name string, text []byte) (bool, error) {
	p := filepath.Join(s.dir, name)
	ref := OpaqueKeyPath(s.dir)
	if _, err := os.Stat(ref); err != nil {
		ref = s.path
	}
	tmp, err := os.CreateTemp(s.dir, "."+name+".new-*")
	if err != nil {
		return false, fmt.Errorf("store: %s: %w", p, err)
	}
	defer os.Remove(tmp.Name())
	_, err = tmp.Write(text)
	if err == nil {
		err = tmp.Sync()
	}
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return false, fmt.Errorf("store: %s: %w", p, err)
	}
	chownLike(tmp.Name(), ref)
	switch err := os.Link(tmp.Name(), p); {
	case err == nil:
		return true, nil
	case errors.Is(err, fs.ErrExist):
		return false, nil
	}
	f, err := os.OpenFile(p, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if errors.Is(err, fs.ErrExist) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("store: %s: %w", p, err)
	}
	_, err = f.Write(text)
	if err == nil {
		err = f.Sync()
	}
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		os.Remove(p)
		return false, fmt.Errorf("store: %s: %w", p, err)
	}
	chownLike(p, ref)
	return true, nil
}

// loadKeys reads the key file, or makes it, and derives the keys (the
// OPAQUE keys, the sealing key, the CA key and the signing key); checks
// the record of the keys; and brings the record up to date. The cases,
// for a writable store:
//
//   - both key files, equal: the one key; different: refused
//     (ErrKeysDiffer);
//   - identity.key alone: it is the key;
//   - opaque.key alone, the file of the build before: identity.key is
//     written from it;
//   - neither: a new key, written to both files, but only for a store
//     that holds nothing a key keeps open (keyed); else refused
//     (ErrKeyMissing).
//
// A store opened read-only only reads, and goes without keys where it
// cannot. With Options.IdentityKey the key is the one given and no key
// file is read or written (a backup opened beside); with NoKeys the
// store holds none.
func (s *Store) loadKeys(ctx context.Context, o Options) error {
	if o.NoKeys {
		return nil
	}
	var key []byte
	switch {
	case o.IdentityKey != nil:
		if len(o.IdentityKey) != IdentityKeyLen {
			return fmt.Errorf("store: the key given has %d bytes, want %d", len(o.IdentityKey), IdentityKeyLen)
		}
		key = o.IdentityKey
	default:
		var err error
		if key, err = s.pickKey(ctx); err != nil || key == nil {
			return err
		}
	}
	ks, err := DeriveKeys(key)
	if err != nil {
		return err
	}
	srv := mustOpaqueServer()
	if err := setOpaqueKey(srv, key); err != nil {
		return fmt.Errorf("store: opaque key: %w", err)
	}
	if err := s.checkKeyRecord(ctx, ks, o.IdentityKey != nil); err != nil {
		return err
	}
	s.keys, s.opq = ks, srv
	s.key = nodeKey{private: ks.Signing, public: ks.SigningPublic()}
	return s.setSealKey(key)
}

// pickKey finds the key file's bytes by the cases of loadKeys; nil where
// a store opened read-only has none. A file another open made meanwhile
// is the key: the cases are read again.
func (s *Store) pickKey(ctx context.Context) ([]byte, error) {
	if !s.readOnly {
		// A new key that stopped half-way is settled before the files are
		// read (newkey.go).
		finished, err := s.settleNewKey(ctx)
		if err != nil {
			return nil, err
		}
		s.newKeyFinished = s.newKeyFinished || finished
	}
	for range 3 {
		key, again, err := s.pickKeyOnce(ctx)
		if !again {
			return key, err
		}
	}
	return nil, fmt.Errorf("store: the key file in %s keeps changing under this open", s.dir)
}

// pickKeyOnce is one pass of pickKey; again says that a key file was
// made by another open between the read and the write.
func (s *Store) pickKeyOnce(ctx context.Context) (key []byte, again bool, err error) {
	if !s.readOnly {
		s.removeStaleKeyTemps()
	}
	identity, opq, err := s.readKeyFiles()
	if err != nil {
		return nil, false, err
	}
	switch {
	case identity != nil && opq != nil && !bytes.Equal(identity, opq):
		return nil, false, s.keysDiffer(ctx, identity, opq)
	case identity != nil:
		return identity, false, nil
	case opq != nil:
		if s.readOnly {
			return opq, false, nil
		}
		made, err := s.createKeyFile(IdentityKeyFileName, EncodeIdentityKey(opq))
		if err != nil || !made {
			return nil, !made && err == nil, err
		}
		s.log.Info("key file written from opaque.key", "path", IdentityKeyPath(s.dir))
		return opq, false, nil
	case s.readOnly:
		return nil, false, nil
	}
	why, err := s.keyed(ctx)
	if err != nil {
		return nil, false, err
	}
	if why != "" {
		return nil, false, fmt.Errorf("%w: %s holds %s, which only the key file of this store opens; "+
			"put its key file back as %s, or restore it from a backup that holds it (docs/store.md, \"The key file\")%s",
			ErrKeyMissing, s.path, why, IdentityKeyFileName, s.stagedKeyHint())
	}
	fresh := NewIdentityKey()
	// Both files, so that a build before this one finds its own.
	made, err := s.createKeyFile(IdentityKeyFileName, EncodeIdentityKey(fresh))
	if err != nil || !made {
		return nil, !made && err == nil, err
	}
	key, err = s.createOpaqueCopy(fresh)
	if err != nil {
		return nil, false, err
	}
	s.log.Info("key file created", "path", IdentityKeyPath(s.dir))
	return key, false, nil
}

// createOpaqueCopy makes opaque.key beside a new identity.key, the file
// a build before this one reads. Where an opaque.key was made meanwhile
// with other bytes, the first file made wins: identity.key is written
// again from it (atomically) and its key is the key, so that the two
// files never differ.
func (s *Store) createOpaqueCopy(key []byte) ([]byte, error) {
	made, err := s.createKeyFile(OpaqueKeyFileName, EncodeOpaqueKey(key))
	if err != nil || made {
		return key, err
	}
	b, err := os.ReadFile(OpaqueKeyPath(s.dir))
	if err != nil {
		return nil, fmt.Errorf("store: %w", err)
	}
	other, err := ParseIdentityKey(b)
	if err != nil {
		return nil, fmt.Errorf("store: %s: %w", OpaqueKeyPath(s.dir), err)
	}
	if bytes.Equal(other, key) {
		return key, nil
	}
	if err := safefile.Write(IdentityKeyPath(s.dir), EncodeIdentityKey(other), safefile.Options{Mode: 0o600}); err != nil {
		return nil, fmt.Errorf("store: %s: %w", IdentityKeyPath(s.dir), err)
	}
	s.log.Warn("key file written again from an opaque.key made meanwhile", "path", IdentityKeyPath(s.dir))
	return other, nil
}

// staleKeyTemp is how old a temporary key file is before a start removes
// it: a crash between writing and linking leaves one, with key bytes.
const staleKeyTemp = time.Minute

// removeStaleKeyTemps removes the temporary files of a key creation that
// a crash left in the data directory, older than staleKeyTemp.
func (s *Store) removeStaleKeyTemps() {
	// a new key writes its file, and the copy of the old one, the same way
	for _, name := range []string{IdentityKeyFileName, OpaqueKeyFileName, newKeyFileName, IdentityKeyFileName + retiredSuffix} {
		old, _ := filepath.Glob(filepath.Join(s.dir, "."+name+".new-*"))
		for _, p := range old {
			if fi, err := os.Lstat(p); err == nil && fi.Mode().IsRegular() && time.Since(fi.ModTime()) > staleKeyTemp {
				os.Remove(p)
			}
		}
	}
}

// stagedKeyHint says where a restore left a key file it could not place
// (internal/serverbackup, which stages each file beside its place and
// keeps a key file when a rename fails after the store's commit): the
// way to finish it, for the refusal a start gives; "" where there is none.
func (s *Store) stagedKeyHint() string {
	var found []string
	for _, name := range []string{IdentityKeyFileName, OpaqueKeyFileName} {
		m, _ := filepath.Glob(filepath.Join(s.dir, "."+name+".restore-*"))
		for _, p := range m {
			if !strings.Contains(filepath.Base(p), ".restore-before-") {
				found = append(found, p)
			}
		}
	}
	if len(found) == 0 {
		return ""
	}
	return fmt.Sprintf("; a restore left a key file staged beside, as %s: if the record names its keys, stop the server and rename it "+
		"to %s (a staged opaque.key to %s), then start it again", strings.Join(found, ", "), IdentityKeyFileName, OpaqueKeyFileName)
}

// keysDiffer is the refusal of two key files that differ: which of them
// the store's rows are sealed with, as far as the store tells. With a
// record of the keys that is the file whose keys it names; without one
// the store was last started by the build before, whose file is
// opaque.key. Neither file is to be deleted blind: the other is moved
// away, and kept until the store is sound.
func (s *Store) keysDiffer(ctx context.Context, identity, opq []byte) error {
	idPath, opPath := IdentityKeyPath(s.dir), OpaqueKeyPath(s.dir)
	say := func(file, other string) error {
		return fmt.Errorf("%w: %s is the file this store's rows (its OPAQUE records and sealed secrets) are sealed with; "+
			"%s is a leftover: move it out of the data directory and keep it until the store is sound, delete neither blindly%s",
			ErrKeysDiffer, file, other, s.stagedKeyHint())
	}
	rec, ok, err := s.keyRecord(ctx)
	if err != nil {
		return err
	}
	if !ok {
		return fmt.Errorf("%w: the store has no record of its keys, so it was last started by the build before, "+
			"whose file is %s: that is the file its rows are sealed with, and %s is a leftover to move out of the data directory "+
			"(keep it until the store is sound, delete neither blindly)%s", ErrKeysDiffer, opPath, idPath, s.stagedKeyHint())
	}
	match := func(key []byte) bool {
		ks, err := DeriveKeys(key)
		if err != nil {
			return false
		}
		fp, err := ks.Fingerprints()
		return err == nil && fp == rec.KeyFingerprints
	}
	switch {
	case match(identity) && !match(opq):
		return say(idPath, opPath)
	case match(opq) && !match(identity):
		return say(opPath, idPath)
	}
	return fmt.Errorf("%w: the store's record of its keys names neither of %s and %s; "+
		"find the key file this store was last run with (a backup that holds it, or a copy kept elsewhere) and put it back as %s%s",
		ErrKeysDiffer, idPath, opPath, IdentityKeyFileName, s.stagedKeyHint())
}

// keyed says what the store holds that its key file keeps open: a
// record of its keys, a user of version 2 or a sealed secret; "" for
// none, in which case a new key file loses nothing.
func (s *Store) keyed(ctx context.Context) (string, error) {
	if _, ok, err := s.keyRecord(ctx); err != nil || ok {
		if err != nil {
			return "", err
		}
		return "a record of its keys", nil
	}
	has, err := s.hasColumn(ctx, "users", "auth_version")
	if err != nil {
		return "", err
	}
	if has {
		var n int
		if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM users WHERE auth_version = 2`).Scan(&n); err != nil {
			return "", fmt.Errorf("store: users: %w", err)
		}
		if n > 0 {
			return "users whose passwords it keeps", nil
		}
	}
	found, err := s.anySealed(ctx)
	if err != nil {
		return "", err
	}
	if found {
		return "sealed secrets", nil
	}
	return "", nil
}

// hasTable reports whether the schema has a table; a store migrated
// short of one, in the tests, has not.
func (s *Store) hasTable(ctx context.Context, name string) (bool, error) {
	var n int
	if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM sqlite_master WHERE type = 'table' AND name = ?`, name).Scan(&n); err != nil {
		return false, fmt.Errorf("store: %w", err)
	}
	return n > 0, nil
}

// hasColumn reports whether a table of the schema has a column; a store
// migrated short of it, in the tests, has not.
func (s *Store) hasColumn(ctx context.Context, table, column string) (bool, error) {
	var n int
	if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM pragma_table_info(?) WHERE name = ?`, table, column).Scan(&n); err != nil {
		return false, fmt.Errorf("store: %w", err)
	}
	return n > 0, nil
}

// anySealed reports whether a column that holds sealed secrets holds
// one sealed with the key of this build (sealedPrefix). It reads the
// columns whole, as the filter on content is no query's.
func (s *Store) anySealed(ctx context.Context) (bool, error) {
	for _, c := range sealedColumns {
		if c.table == "settings" {
			continue
		}
		has, err := s.hasTable(ctx, c.table)
		if err != nil {
			return false, err
		}
		if !has {
			continue
		}
		rows, err := s.db.QueryContext(ctx, "SELECT "+c.column+" FROM "+c.table)
		if err != nil {
			return false, fmt.Errorf("store: %s: %w", c.table, err)
		}
		found := false
		for rows.Next() {
			var v sql.NullString
			if err := rows.Scan(&v); err != nil {
				rows.Close()
				return false, fmt.Errorf("store: %s: %w", c.table, err)
			}
			if strings.HasPrefix(v.String, sealedPrefix) {
				found = true
				break
			}
		}
		rows.Close()
		if found {
			return true, nil
		}
	}
	for _, k := range sealedSettings {
		raw, ok, err := s.Setting(ctx, k)
		if err != nil {
			return false, err
		}
		var v string
		if ok && json.Unmarshal(raw, &v) == nil && strings.HasPrefix(v, sealedPrefix) {
			return true, nil
		}
	}
	return false, nil
}

// checkKeyRecord compares the key set with the record of the keys: a
// mismatch is refused, naming both; a store without a record gets one,
// and the record is brought up to date with the key the box's node.key
// held (the former signing key). Nothing is written by a store opened
// read-only or beside (given).
func (s *Store) checkKeyRecord(ctx context.Context, ks *KeySet, given bool) error {
	fp, err := ks.Fingerprints()
	if err != nil {
		return err
	}
	rec, ok, err := s.keyRecord(ctx)
	if err != nil {
		return err
	}
	if ok {
		if rec.KeyFingerprints != fp {
			return fmt.Errorf("%w: the record names the CA key %s, the signing key %s and the OPAQUE key %s; "+
				"the key file holds the CA key %s, the signing key %s and the OPAQUE key %s%s",
				ErrKeyMismatch, rec.CA, rec.Signing, rec.Opaque, fp.CA, fp.Signing, fp.Opaque, s.stagedKeyHint())
		}
		s.former = rec.FormerSigningKeys()
	} else {
		rec = KeyRecord{KeyFingerprints: fp}
	}
	changed := !ok
	// node.key's public half is the former signing key of a box that had
	// one: a backup signed with it is still the box's.
	if pub, err := ReadNodePublicKey(s.dir); err == nil && !given && !pub.Equal(ks.SigningPublic()) {
		if !rec.has(KindSigning, Fingerprint(pub)) {
			rec.Former = append(rec.Former, formerSigning(pub, day(s.now()), FormerNodeKey))
			s.former = rec.FormerSigningKeys()
			changed = true
		}
	}
	if changed && !s.readOnly && !given {
		return s.writeKeyRecord(ctx, rec)
	}
	return nil
}
