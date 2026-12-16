// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package certs

// The hand-over from a pinned self-signed certificate to the box's CA
// (AP ServerTrust v1.1, D18-A; docs/api-v1.md, "Key statements"). At the
// first start with the CA the key of the last self-signed certificate
// signs one statement that names the node id and the CA key, so that an
// app that pins that certificate can come to pin the CA without a
// question. The statement and the certificate are kept in
// tls/handover.json and served; only then is the old key deleted, with
// its copies. A crash leaves either the key, with which the next start
// signs, or the statement, after which it deletes the key. The statements
// form a chain that a new key extends (SignNewKeyStatement): a statement
// of the kind "ca", signed by the CA key before, which names the new one. A server's backups hold
// the file, which is public, and a restore puts it on a box of the same
// node that has none.

import (
	"crypto"
	"crypto/ecdsa"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"go.metaworx.ch/massimo/internal/safefile"
)

const (
	handoverFile = "handover.json"
	// statementLabel is the first line of a statement, which no
	// certificate's signed part can read as.
	statementLabel = "massimo key statement v1"
	// StatementCertificate is the statement the last self-signed
	// certificate's key signs, StatementCA the one the CA key signs for
	// the key that takes its place (a new key, AP ServerTrust, D21-D).
	StatementCertificate = "certificate"
	StatementCA          = "ca"
	// maxStatements bounds the statements kept: each upgrade after a
	// rollback to a build before the CA adds one.
	maxStatements = 16
)

// Statement is one signed key statement.
type Statement struct {
	// Text is what is signed: the label, the kind, the node id, the
	// SHA-256 the app has pinned (of the certificate, or of the CA key
	// before as KeyFingerprint gives it), the new CA's public key
	// (SubjectPublicKeyInfo) in base64 and the day, each a line, the
	// last without a newline.
	Text string `json:"text"`
	// Signature is the ECDSA signature of Text's SHA-256, ASN.1 DER, in
	// base64.
	Signature string `json:"signature"`
	// Certificate is, for the kind "certificate", the certificate whose
	// key signed, DER in base64.
	Certificate string `json:"certificate,omitempty"`
	// Key is, for the kind "ca", the CA key that signed,
	// SubjectPublicKeyInfo in base64: an app holds it, and a restore
	// checks the statement with it.
	Key string `json:"key,omitempty"`
}

// StatementText is the text a statement signs.
func StatementText(kind, nodeID, pinned string, caPublic []byte, day string) string {
	return strings.Join([]string{statementLabel, kind, nodeID, pinned, base64.StdEncoding.EncodeToString(caPublic), day}, "\n")
}

// HandoverPath is the file of the statements under the data directory.
func HandoverPath(dataDir string) string {
	return filepath.Join(dataDir, SelfSignedDir, handoverFile)
}

// errStatementsDamaged is a statements file that does not parse.
var errStatementsDamaged = errors.New("tls: the hand-over statements file does not parse")

// Statements are the statements kept in the data directory, none where
// there is no file.
func Statements(dataDir string) ([]Statement, error) {
	p := HandoverPath(dataDir)
	b, err := os.ReadFile(p)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("tls: %w", err)
	}
	list, err := parseStatements(b)
	if err != nil {
		return nil, fmt.Errorf("%w: %s: %w", errStatementsDamaged, p, err)
	}
	return list, nil
}

// statementsFile is what tls/handover.json holds.
type statementsFile struct {
	Statements []Statement `json:"statements"`
}

func parseStatements(b []byte) ([]Statement, error) {
	var f statementsFile
	if err := json.Unmarshal(b, &f); err != nil {
		return nil, err
	}
	return f.Statements, nil
}

func marshalStatements(list []Statement) ([]byte, error) {
	b, err := json.MarshalIndent(statementsFile{list}, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("tls: the hand-over statement: %w", err)
	}
	return append(b, '\n'), nil
}

// StatementsOfNode are the statements of a statements file, such as a
// server backup holds, that name the node and hold (holdsFor), as the
// file they would be kept in; false where the file holds none or does not
// parse.
func StatementsOfNode(b []byte, nodeID string) ([]byte, bool) {
	list, err := parseStatements(b)
	if err != nil || nodeID == "" {
		return nil, false
	}
	list = slices.DeleteFunc(list, func(s Statement) bool { return !holdsFor(s, nodeID) })
	if len(list) == 0 {
		return nil, false
	}
	if len(list) > maxStatements {
		list = list[len(list)-maxStatements:]
	}
	out, err := marshalStatements(list)
	if err != nil {
		return nil, false
	}
	return out, true
}

// holdsFor reports whether the statement is one of the node's that an app
// could follow: of a kind known here, with that kind's lines, pinning the
// certificate or the CA key it carries, whose key signed it. A kind added
// later is checked here before a restore takes it.
func holdsFor(s Statement, nodeID string) bool {
	lines := strings.Split(s.Text, "\n")
	if len(lines) != 6 || lines[0] != statementLabel || lines[2] != nodeID {
		return false
	}
	switch lines[1] {
	case StatementCertificate:
		der, err := base64.StdEncoding.DecodeString(s.Certificate)
		if err != nil {
			return false
		}
		cert, err := x509.ParseCertificate(der)
		return err == nil && lines[3] == Fingerprint(cert.Raw) && verifyStatement(s, cert.PublicKey)
	case StatementCA:
		der, err := base64.StdEncoding.DecodeString(s.Key)
		if err != nil {
			return false
		}
		pub, err := x509.ParsePKIXPublicKey(der)
		return err == nil && lines[3] == KeyFingerprint(der) && verifyStatement(s, pub)
	}
	return false
}

// SignNewKeyStatement adds the statement of the kind "ca" that leads an
// app from the CA key old to the CA key caPublic, a SubjectPublicKeyInfo,
// signed with old, unless it is there already. A statement the same key
// signed for another, which the box did not keep, is taken out. A
// statements file that does not parse is moved aside first.
func SignNewKeyStatement(dataDir, nodeID string, old *ecdsa.PrivateKey, caPublic []byte, log *slog.Logger, now time.Time) error {
	if log == nil {
		log = slog.Default()
	}
	unlock, err := lockBox(dataDir)
	if err != nil {
		return err
	}
	defer unlock()
	if err := setDamagedAside(dataDir, log); err != nil {
		return err
	}
	list, err := Statements(dataDir)
	if err != nil {
		return err
	}
	signer, err := x509.MarshalPKIXPublicKey(&old.PublicKey)
	if err != nil {
		return fmt.Errorf("tls: the CA key: %w", err)
	}
	pinned := KeyFingerprint(signer)
	var kept []Statement
	for _, s := range list {
		lines := strings.Split(s.Text, "\n")
		if len(lines) != 6 || lines[1] != StatementCA || lines[2] != nodeID || lines[3] != pinned {
			kept = append(kept, s)
			continue
		}
		if s.Text == StatementText(StatementCA, nodeID, pinned, caPublic, lines[5]) && verifyStatement(s, &old.PublicKey) {
			return nil
		}
	}
	text := StatementText(StatementCA, nodeID, pinned, caPublic, now.UTC().Format("2006-01-02"))
	sum := sha256.Sum256([]byte(text))
	sig, err := ecdsa.SignASN1(rand.Reader, old, sum[:])
	if err != nil {
		return fmt.Errorf("tls: the key statement: %w", err)
	}
	kept = append(kept, Statement{Text: text, Signature: base64.StdEncoding.EncodeToString(sig), Key: base64.StdEncoding.EncodeToString(signer)})
	if err := keepStatements(dataDir, kept); err != nil {
		return err
	}
	log.Info("tls: key statement signed with the CA key that is replaced", "old_key", pinned, "new_key", KeyFingerprint(caPublic))
	return nil
}

// keepStatements writes the newest maxStatements of list to the
// statements file.
func keepStatements(dataDir string, list []Statement) error {
	if n := len(list); n > maxStatements {
		list = list[n-maxStatements:]
	}
	b, err := marshalStatements(list)
	if err != nil {
		return err
	}
	p := HandoverPath(dataDir)
	if err := mkdirData(filepath.Dir(p)); err != nil {
		return err
	}
	if err := writeStatements(p, b, safefile.Options{Mode: 0o600}); err != nil {
		return fmt.Errorf("tls: the key statement: %w", err)
	}
	return nil
}

// setDamagedAside moves a statements file that does not parse out of the
// way, as <name>.damaged: it can serve no app, and a start that kept it
// would fail at every try.
func setDamagedAside(dataDir string, log *slog.Logger) error {
	_, err := Statements(dataDir)
	if !errors.Is(err, errStatementsDamaged) {
		return nil // none, or one that reads; another error is the signing's
	}
	p := HandoverPath(dataDir)
	if rerr := safefile.Rename(p, p+".damaged", 0); rerr != nil {
		return fmt.Errorf("tls: %w", rerr)
	}
	log.Error("tls: the hand-over statements did not parse and are moved aside; apps that pinned an old certificate, whose key is gone, ask once more", "error", err, "moved_to", p+".damaged")
	return nil
}

// writeStatements is safefile.Write; a test makes it fail.
var writeStatements = safefile.Write

// HandOver signs a statement for every self-signed certificate of the
// box whose key is still there: the self-signed pair's, whose key it then
// deletes with its copies, and one a restore of an older backup put where
// the box certificate is, whose files the server certificate then
// replaces. A pair that does not load or is not ECDSA signs nothing and
// stays, and the app asks its trust question, as at a renewal. A
// statements file that does not parse is moved aside first.
func HandOver(dataDir, nodeID string, caPublic []byte, log *slog.Logger, now time.Time) error {
	if err := setDamagedAside(dataDir, log); err != nil {
		return err
	}
	selfCert, selfKey := SelfSignedPaths(dataDir)
	boxCert, boxKey := BoxPaths(dataDir)
	for _, pair := range []struct {
		cert, key string
		remove    bool
	}{{selfCert, selfKey, true}, {boxCert, boxKey, false}} {
		if _, err := os.Stat(pair.key); errors.Is(err, fs.ErrNotExist) {
			if pair.remove {
				// The key is gone; a copy a restore left is no less the key.
				if err := removeKey(pair.key); err != nil {
					return err
				}
			}
			continue
		} else if err != nil {
			return fmt.Errorf("tls: %w", err)
		}
		loaded, err := tls.LoadX509KeyPair(pair.cert, pair.key)
		if err != nil {
			if pair.remove {
				log.Warn("tls: no hand-over statement signed: the self-signed pair does not load; apps that pinned it ask once more", "cert", pair.cert, "error", err)
			}
			continue
		}
		leaf, err := x509.ParseCertificate(loaded.Certificate[0])
		if err != nil {
			return fmt.Errorf("tls: %s: %w", pair.cert, err)
		}
		if !pair.remove && leaf.CheckSignature(leaf.SignatureAlgorithm, leaf.RawTBSCertificate, leaf.Signature) != nil {
			continue // a certificate the CA signed
		}
		key, ok := loaded.PrivateKey.(*ecdsa.PrivateKey)
		if !ok {
			log.Warn("tls: no hand-over statement signed: the key of the self-signed certificate is not ECDSA", "cert", pair.cert)
			continue
		}
		if err := signStatement(dataDir, nodeID, caPublic, leaf, key, log, now); err != nil {
			return err
		}
		if pair.remove {
			if err := removeKey(pair.key); err != nil {
				return err
			}
			log.Info("tls: the self-signed certificate's key is deleted", "path", pair.key)
		}
	}
	return nil
}

// signStatement adds the statement of the certificate to the kept ones,
// unless one that holds is there already.
func signStatement(dataDir, nodeID string, caPublic []byte, leaf *x509.Certificate, key *ecdsa.PrivateKey, log *slog.Logger, now time.Time) error {
	list, err := Statements(dataDir)
	if err != nil {
		return fmt.Errorf("%w (the self-signed certificate's key stays until the statement is kept)", err)
	}
	pinned := Fingerprint(leaf.Raw)
	cert := base64.StdEncoding.EncodeToString(leaf.Raw)
	var kept []Statement
	for _, s := range list {
		if s.Certificate != cert {
			kept = append(kept, s)
			continue
		}
		day := s.Text[strings.LastIndexByte(s.Text, '\n')+1:]
		if s.Text == StatementText(StatementCertificate, nodeID, pinned, caPublic, day) && verifyStatement(s, leaf.PublicKey) {
			return nil
		}
	}
	text := StatementText(StatementCertificate, nodeID, pinned, caPublic, now.UTC().Format("2006-01-02"))
	sum := sha256.Sum256([]byte(text))
	sig, err := ecdsa.SignASN1(rand.Reader, key, sum[:])
	if err != nil {
		return fmt.Errorf("tls: the hand-over statement: %w", err)
	}
	kept = append(kept, Statement{Text: text, Signature: base64.StdEncoding.EncodeToString(sig), Certificate: cert})
	if err := keepStatements(dataDir, kept); err != nil {
		return err
	}
	log.Info("tls: hand-over statement signed with the self-signed certificate's key", "certificate", pinned, "ca", KeyFingerprint(caPublic))
	return nil
}

// verifyStatement reports whether the statement's signature is public's.
func verifyStatement(s Statement, public crypto.PublicKey) bool {
	pub, ok := public.(*ecdsa.PublicKey)
	sig, err := base64.StdEncoding.DecodeString(s.Signature)
	if !ok || err != nil {
		return false
	}
	sum := sha256.Sum256([]byte(s.Text))
	return ecdsa.VerifyASN1(pub, sum[:], sig)
}

// removeKey deletes a private key file and every copy of it beside it:
// what a restore replaced (<name>.before-restore and its dated forms),
// <name>.tmp and what an interrupted write left (.<name>.…). It syncs the
// directory, so that the key does not come back after a crash. A missing
// directory holds none.
func removeKey(path string) error {
	dir, name := filepath.Split(path)
	entries, err := os.ReadDir(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("tls: the old key: %w", err)
	}
	removed := false
	for _, e := range entries {
		n := e.Name()
		if n != name && n != name+".tmp" && !strings.HasPrefix(n, name+".before-restore") && !strings.HasPrefix(n, "."+name+".") {
			continue
		}
		if err := os.Remove(filepath.Join(dir, n)); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return fmt.Errorf("tls: the old key: %w", err)
		}
		removed = true
	}
	if !removed {
		return nil
	}
	// Not every system syncs a directory (Windows refuses); the removal
	// stands, and a key that came back is deleted again at the next start.
	if d, err := os.Open(dir); err == nil {
		_ = d.Sync()
		d.Close()
	}
	return nil
}
