// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package apphost

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"io/fs"
	"math/big"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"sort"
	"strings"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/applink"
)

const hostName = "app.massimo.metaworx.ch"

// playFP is a fingerprint that is none of the project's: made for the tests,
// the bytes of no certificate. It is built from its hex digits, since a
// colon form in a source file reads as a MAC address (tools/identifiers).
var playFP = colons("1B2C3D4E5F60718293A4B5C6D7E8F9011223344556677889900AABBCCDDEEFF0"[:64])

// colons writes hex digits as Android writes a fingerprint, in pairs.
func colons(hex string) string {
	var parts []string
	for i := 0; i < len(hex); i += 2 {
		parts = append(parts, hex[i:i+2])
	}
	return strings.Join(parts, ":")
}

// published is the files of the host, as build.sh puts them.
var published = []string{
	".nojekyll",
	".well-known/assetlinks.json",
	"CNAME",
	"add.html",
	"add.js",
	"app-host.css",
	"index.html",
	"privacy.html",
}

func read(t *testing.T, path ...string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(path...))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// bash is the shell build.sh needs, with bash 4's arrays, openssl and
// coreutils; the test skips where the platform lacks them, which CI's Linux
// runners have.
func bash(t *testing.T) string {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("CI runs build.sh on Linux")
	}
	sh, err := exec.LookPath("bash")
	if err != nil {
		t.Skip("no bash")
	}
	if _, err := exec.LookPath("openssl"); err != nil {
		t.Skip("no openssl")
	}
	if err := exec.Command(sh, "-c", "declare -A a").Run(); err != nil {
		t.Skip("bash without associative arrays")
	}
	return sh
}

// build runs build.sh with args into dir/out; it returns that folder, the
// output and the exit code.
func build(t *testing.T, dir string, args ...string) (out, output string, code int) {
	t.Helper()
	out = filepath.Join(dir, "out")
	script, err := filepath.Abs("build.sh")
	if err != nil {
		t.Fatal(err)
	}
	// run in dir, so that a file a value made build.sh write is found there
	cmd := exec.Command(bash(t), append([]string{script, "--out", out}, args...)...)
	cmd.Dir = dir
	var b bytes.Buffer
	cmd.Stdout, cmd.Stderr = &b, &b
	err = cmd.Run()
	var ee *exec.ExitError
	switch {
	case err == nil:
	case errors.As(err, &ee):
		code = ee.ExitCode()
	default:
		t.Fatal(err)
	}
	return out, b.String(), code
}

// makeCert writes a certificate made for the test as dir/name and returns
// its SHA-256 fingerprint as Android writes it.
func makeCert(t *testing.T, dir, name string) string {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	serial, err := rand.Int(rand.Reader, big.NewInt(1<<62))
	if err != nil {
		t.Fatal(err)
	}
	tmpl := &x509.Certificate{
		SerialNumber: serial,
		Subject:      pkix.Name{CommonName: "apphost test " + name},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(time.Hour),
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	pemBytes := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
	if err := os.WriteFile(filepath.Join(dir, name), pemBytes, 0o600); err != nil {
		t.Fatal(err)
	}
	return fingerprint(der)
}

func fingerprint(der []byte) string {
	sum := sha256.Sum256(der)
	parts := make([]string, len(sum))
	for i, b := range sum {
		parts[i] = fmt.Sprintf("%02X", b)
	}
	return strings.Join(parts, ":")
}

// certFP is the fingerprint of the certificate dir/name holds.
func certFP(t *testing.T, dir, name string) string {
	t.Helper()
	block, _ := pem.Decode([]byte(read(t, dir, name)))
	if block == nil {
		t.Fatalf("%s is no PEM", name)
	}
	return fingerprint(block.Bytes)
}

// signing makes a folder with an app, a rolling and an upload certificate,
// and returns it with the fingerprints of the app's and the rolling one.
func signing(t *testing.T) (dir, app, rolling string) {
	t.Helper()
	dir = t.TempDir()
	app = makeCert(t, dir, "app-cert.pem")
	rolling = makeCert(t, dir, "rolling-cert.pem")
	makeCert(t, dir, "upload-cert.pem")
	return dir, app, rolling
}

type statement struct {
	Relation []string `json:"relation"`
	Target   struct {
		Namespace    string   `json:"namespace"`
		Package      string   `json:"package_name"`
		Fingerprints []string `json:"sha256_cert_fingerprints"`
	} `json:"target"`
}

// links parses a built folder's assetlinks.json, as a package's fingerprints.
func links(t *testing.T, out string) map[string][]string {
	t.Helper()
	var all []statement
	if err := json.Unmarshal([]byte(read(t, out, ".well-known", "assetlinks.json")), &all); err != nil {
		t.Fatal(err)
	}
	got := map[string][]string{}
	for _, s := range all {
		if !slices.Equal(s.Relation, []string{"delegate_permission/common.handle_all_urls"}) || s.Target.Namespace != "android_app" {
			t.Errorf("statement %+v: not the app's links relation", s)
		}
		if _, dup := got[s.Target.Package]; dup {
			t.Errorf("package %s has two statements", s.Target.Package)
		}
		got[s.Target.Package] = s.Target.Fingerprints
	}
	return got
}

func TestAssetLinksNamesTheCertificatesGiven(t *testing.T) {
	dir, app, rolling := signing(t)
	out, output, code := build(t, dir, "--signing", dir, "--fingerprints", filepath.Join(dir, "none"), "--fingerprint", "play="+playFP)
	if code != 0 {
		t.Fatalf("exit %d: %s", code, output)
	}
	want := map[string][]string{
		"ch.metaworx.massimo":         {app, playFP},
		"ch.metaworx.massimo.nightly": {rolling},
	}
	got := links(t, out)
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("assetlinks.json names %v, want %v", got, want)
	}
	// the upload key is no phone's: it is in the folder and not in the file
	upload := certFP(t, dir, "upload-cert.pem")
	if strings.Contains(read(t, out, ".well-known", "assetlinks.json"), upload) {
		t.Error("assetlinks.json names the upload key")
	}
}

func TestAssetLinksNormalisesAndLeavesFDroidOut(t *testing.T) {
	dir, app, _ := signing(t)
	lower := strings.ToLower(strings.ReplaceAll(playFP, ":", ""))
	out, output, code := build(t, dir, "--signing", dir, "--fingerprints", filepath.Join(dir, "none"), "--fingerprint", "play="+lower)
	if code != 0 {
		t.Fatalf("exit %d: %s", code, output)
	}
	if got := links(t, out)["ch.metaworx.massimo"]; fmt.Sprint(got) != fmt.Sprint([]string{app, playFP}) {
		t.Errorf("the release package's fingerprints are %v", got)
	}

	// F-Droid's key, where it is given, is one more of the release's
	fd := strings.Repeat("0123456789ABCDEF", 4)
	dir2, _, _ := signing(t)
	out2, output, code := build(t, dir2, "--signing", dir2, "--fingerprints", filepath.Join(dir2, "none"),
		"--fingerprint", "play="+playFP, "--fingerprint", "fdroid="+fd)
	if code != 0 {
		t.Fatalf("exit %d: %s", code, output)
	}
	if got := links(t, out2)["ch.metaworx.massimo"]; len(got) != 3 || got[2] != colons(fd) {
		t.Errorf("with F-Droid's key the release package has %v", got)
	}
}

func TestFingerprintsFileAndFlag(t *testing.T) {
	dir, _, _ := signing(t)
	file := filepath.Join(dir, "fingerprints.txt")
	other := strings.Repeat("A1B2C3D4E5F60718", 4)
	if err := os.WriteFile(file, []byte("# a comment\n\nplay   "+playFP+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	out, output, code := build(t, dir, "--signing", dir, "--fingerprints", file)
	if code != 0 {
		t.Fatalf("the file's entry: exit %d: %s", code, output)
	}
	if got := links(t, out)["ch.metaworx.massimo"]; got[len(got)-1] != playFP {
		t.Errorf("the file's play entry is not in %v", got)
	}
	// the flag takes the file's place
	if err := os.RemoveAll(out); err != nil {
		t.Fatal(err)
	}
	out, output, code = build(t, dir, "--signing", dir, "--fingerprints", file, "--fingerprint", "play="+other)
	if code != 0 {
		t.Fatalf("the flag: exit %d: %s", code, output)
	}
	if got := links(t, out)["ch.metaworx.massimo"]; got[len(got)-1] != colons(other) {
		t.Errorf("the flag's play value is not in %v", got)
	}
}

func TestNoPlayFingerprintNoBuild(t *testing.T) {
	dir, _, _ := signing(t)
	out, output, code := build(t, dir, "--signing", dir, "--fingerprints", filepath.Join(dir, "none"))
	if code != 1 || !strings.Contains(output, "Google Play") {
		t.Errorf("without Play's fingerprint: exit %d, %q; want 1 saying Google Play", code, output)
	}
	if _, err := os.Stat(out); err == nil {
		t.Error("a failed build left its folder")
	}
	// leaving Play out is a choice that is made out loud
	dir2, app, _ := signing(t)
	out2, output, code := build(t, dir2, "--signing", dir2, "--fingerprints", filepath.Join(dir2, "none"), "--without", "play")
	if code != 0 {
		t.Fatalf("--without play: exit %d: %s", code, output)
	}
	if got := links(t, out2)["ch.metaworx.massimo"]; fmt.Sprint(got) != fmt.Sprint([]string{app}) {
		t.Errorf("without Play the release package has %v", got)
	}
}

func TestPlaceholderFingerprintsAreRefused(t *testing.T) {
	cases := map[string]string{
		"a word":              "TODO",
		"a marker":            "<sha256>",
		"a name":              "REPLACE_ME",
		"zeros":               strings.Repeat("00:", 31) + "00",
		"ones":                strings.Repeat("FF", 32),
		"one byte repeated":   strings.Repeat("AB:", 31) + "AB",
		"two bytes repeated":  strings.Repeat("DE:AD:", 15) + "DE:AD",
		"four bytes repeated": strings.Repeat("DEADBEEF", 8),
		"a sha-1":             colons(strings.Repeat("ABCDEF0123456789", 2) + "ABCDEF01"),
		"too short":           playFP[:len(playFP)-3],
		"too long":            playFP + ":AA",
		"not hex":             strings.Repeat("XY", 32),
		"a dollar sign":       "$(touch pwned)",
		"quotes":              `"` + playFP + `"`,
		"a newline inside":    playFP[:20] + "\n" + playFP[21:],
	}
	for name, fp := range cases {
		t.Run(name, func(t *testing.T) {
			dir, _, _ := signing(t)
			out, output, code := build(t, dir, "--signing", dir, "--fingerprints", filepath.Join(dir, "none"), "--fingerprint", "play="+fp)
			if code != 1 {
				t.Fatalf("exit %d, want 1: %s", code, output)
			}
			if _, err := os.Stat(out); err == nil {
				t.Error("a refused build left its folder")
			}
			if _, err := os.Stat(filepath.Join(dir, "pwned")); err == nil {
				t.Error("the value was run as a command")
			}
		})
	}
}

func TestPlaceholderInTheEntriesFile(t *testing.T) {
	for _, line := range []string{"play TODO", "play", "fdroid " + strings.Repeat("0", 64), "other " + playFP, "play " + playFP + " extra"} {
		dir, _, _ := signing(t)
		file := filepath.Join(dir, "fingerprints.txt")
		if err := os.WriteFile(file, []byte(line+"\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		args := []string{"--signing", dir, "--fingerprints", file}
		if strings.HasPrefix(line, "fdroid") || strings.HasPrefix(line, "other") {
			args = append(args, "--fingerprint", "play="+playFP)
		}
		if _, output, code := build(t, dir, args...); code != 1 {
			t.Errorf("entry %q: exit %d, want 1: %s", line, code, output)
		}
	}
}

func TestMissingCertificate(t *testing.T) {
	for _, missing := range []string{"app-cert.pem", "rolling-cert.pem"} {
		dir, _, _ := signing(t)
		if err := os.Remove(filepath.Join(dir, missing)); err != nil {
			t.Fatal(err)
		}
		out, output, code := build(t, dir, "--signing", dir, "--fingerprints", filepath.Join(dir, "none"), "--fingerprint", "play="+playFP)
		if code != 1 || !strings.Contains(output, missing) {
			t.Errorf("without %s: exit %d, %q", missing, code, output)
		}
		if _, err := os.Stat(out); err == nil {
			t.Errorf("without %s: a failed build left its folder", missing)
		}
	}
	// a file that is no certificate names no key
	dir, _, _ := signing(t)
	if err := os.WriteFile(filepath.Join(dir, "app-cert.pem"), []byte("not a certificate\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, output, code := build(t, dir, "--signing", dir, "--fingerprints", filepath.Join(dir, "none"), "--fingerprint", "play="+playFP); code != 1 {
		t.Errorf("a file that is no certificate: exit %d: %s", code, output)
	}
}

// TestUploadKeyIsNoPhonesKey: a fingerprint of Play or F-Droid that is the
// upload key's, a likely slip in the Play Console, is refused, where the
// upload certificate is at hand.
func TestUploadKeyIsNoPhonesKey(t *testing.T) {
	dir, _, _ := signing(t)
	upload := certFP(t, dir, "upload-cert.pem")
	for _, name := range []string{"play", "fdroid"} {
		args := []string{"--signing", dir, "--fingerprints", filepath.Join(dir, "none"), "--fingerprint", name + "=" + strings.ToLower(upload)}
		if name == "fdroid" {
			args = append(args, "--fingerprint", "play="+playFP)
		}
		out, output, code := build(t, dir, args...)
		if code != 1 || !strings.Contains(output, "upload") {
			t.Errorf("%s as the upload key: exit %d, %q", name, code, output)
		}
		if _, err := os.Stat(out); err == nil {
			t.Errorf("%s as the upload key: a refused build left its folder", name)
		}
	}
	// the same value in the entries file is refused alike, and without the
	// upload certificate there is nothing to compare with
	file := filepath.Join(dir, "fingerprints.txt")
	if err := os.WriteFile(file, []byte("play "+upload+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, output, code := build(t, dir, "--signing", dir, "--fingerprints", file); code != 1 || !strings.Contains(output, "upload") {
		t.Errorf("the entries file: exit %d, %q", code, output)
	}
	if err := os.Remove(filepath.Join(dir, "upload-cert.pem")); err != nil {
		t.Fatal(err)
	}
	if _, output, code := build(t, dir, "--signing", dir, "--fingerprints", file); code != 0 {
		t.Errorf("without the upload certificate: exit %d, %q", code, output)
	}
}

func TestUsage(t *testing.T) {
	dir, _, _ := signing(t)
	if err := os.MkdirAll(filepath.Join(dir, "out"), 0o755); err != nil {
		t.Fatal(err)
	}
	for name, args := range map[string][]string{
		"an existing folder": {"--signing", dir},
		"a word":             {"--signing", dir, "--without", "upload"},
		"no value":           {"--fingerprint", "play"},
	} {
		if _, output, code := build(t, dir, args...); code != 2 {
			t.Errorf("%s: exit %d, want 2: %s", name, code, output)
		}
	}
}

// TestCommittedEntries is the test that fails where a placeholder would be
// published: the publishing build, as the workflow runs it, with the entries
// this repository holds and its own certificates. Play's fingerprint is the
// owner's and may still be missing; then the build refuses, which is the
// other half of the same promise, and the rest is built without it.
func TestCommittedEntries(t *testing.T) {
	signingDir, err := filepath.Abs(filepath.Join("..", "..", "app", "android", "signing"))
	if err != nil {
		t.Fatal(err)
	}
	app, rolling := certFP(t, signingDir, "app-cert.pem"), certFP(t, signingDir, "rolling-cert.pem")
	hasPlay := regexp.MustCompile(`(?m)^play\s`).MatchString(read(t, "fingerprints.txt"))

	args := []string{"--signing", signingDir}
	if !hasPlay {
		out, output, code := build(t, t.TempDir(), args...)
		if code != 1 || !strings.Contains(output, "Google Play") {
			t.Errorf("fingerprints.txt has no play entry, and the publishing build gives exit %d: %s", code, output)
		}
		if _, err := os.Stat(out); err == nil {
			t.Error("the refused build left its folder")
		}
		args = append(args, "--without", "play")
	}
	out, output, code := build(t, t.TempDir(), args...)
	if code != 0 {
		t.Fatalf("the committed entries do not build: exit %d: %s", code, output)
	}
	got := links(t, out)
	if r := got["ch.metaworx.massimo"]; len(r) == 0 || r[0] != app {
		t.Errorf("the release package has %v, want the app key %s first", r, app)
	}
	if n := got["ch.metaworx.massimo.nightly"]; fmt.Sprint(n) != fmt.Sprint([]string{rolling}) {
		t.Errorf("the nightly package has %v, want the rolling key %s", n, rolling)
	}
	if hasPlay && len(got["ch.metaworx.massimo"]) < 2 {
		t.Error("fingerprints.txt has Play's key, and the release package does not name it")
	}
	valid := regexp.MustCompile(`^([0-9A-F]{2}:){31}[0-9A-F]{2}$`)
	for pkg, fps := range got {
		for _, fp := range fps {
			if !valid.MatchString(fp) || len(distinct(fp)) < 8 {
				t.Errorf("%s: %q is no fingerprint of a certificate", pkg, fp)
			}
		}
	}
}

func distinct(fp string) map[byte]bool {
	m := map[byte]bool{}
	for _, p := range strings.Split(fp, ":") {
		if len(p) == 2 {
			m[p[0]<<4|p[1]] = true
		}
	}
	return m
}

func TestOnlyTheHostsFilesArePublished(t *testing.T) {
	dir, _, _ := signing(t)
	out, output, code := build(t, dir, "--signing", dir, "--fingerprints", filepath.Join(dir, "none"), "--fingerprint", "play="+playFP)
	if code != 0 {
		t.Fatalf("exit %d: %s", code, output)
	}
	var got []string
	err := filepath.WalkDir(out, func(path string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			rel, _ := filepath.Rel(out, path)
			got = append(got, filepath.ToSlash(rel))
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	sort.Strings(got)
	if !slices.Equal(got, published) {
		t.Errorf("published %v, want %v", got, published)
	}
	if b := read(t, out, ".nojekyll"); b != "" {
		t.Errorf(".nojekyll holds %q", b)
	}
	// the files are the directory's, byte for byte
	for _, f := range []string{"index.html", "add.html", "add.js", "app-host.css", "privacy.html", "CNAME"} {
		if read(t, out, f) != read(t, f) {
			t.Errorf("%s was changed on its way", f)
		}
	}
}

func TestTheHostIsTheOneTheAppDeclares(t *testing.T) {
	if got := read(t, "CNAME"); got != hostName+"\n" {
		t.Errorf("CNAME holds %q, want the host and a newline", got)
	}
	if want := "https://" + hostName + "/add"; applink.Base != want {
		t.Errorf("the server's link is %q, the host serves %q", applink.Base, want)
	}
	manifest := read(t, "..", "..", "app", "android", "app", "src", "main", "AndroidManifest.xml")
	if !strings.Contains(manifest, `android:host="`+hostName+`"`) || !strings.Contains(manifest, `android:autoVerify="true"`) {
		t.Errorf("the manifest does not declare %s with autoVerify", hostName)
	}
	if !strings.Contains(manifest, `<data android:scheme="massimo" />`) {
		t.Error("the manifest does not take the scheme massimo:")
	}
	if !strings.Contains(read(t, "..", "..", "app", "android", "app", "src", "main", "kotlin", "ch", "metaworx", "massimo", "Link.kt"), `HOST = "`+hostName+`"`) {
		t.Error("Link.kt names another host")
	}
	gradle := read(t, "..", "..", "app", "android", "app", "build.gradle.kts")
	if !strings.Contains(gradle, `applicationId = "ch.metaworx.massimo"`) || !strings.Contains(gradle, `applicationIdSuffix = ".nightly"`) {
		t.Error("the app's packages are not the ones assetlinks.json names")
	}
	if !strings.Contains(read(t, "add.js"), "const PACKAGE = 'ch.metaworx.massimo';") {
		t.Error("the button names another package than the release's")
	}
	if !strings.HasPrefix(read(t, "add.html"), "<!DOCTYPE html>") || !strings.Contains(read(t, "add.html"), `src="/add.js"`) {
		t.Error("add.html is not the page of add.js")
	}
}

var tag = regexp.MustCompile(`(?s)<([a-zA-Z][a-zA-Z0-9]*)\b([^>]*)>`)

func TestAddPageIsStatic(t *testing.T) {
	page := read(t, "add.html")
	if n := strings.Count(page, "<script"); n != 1 || !strings.Contains(page, `<script src="/add.js"></script>`) {
		t.Errorf("the page has %d scripts, want the one /add.js and no inline code", n)
	}
	forbidden := []string{"iframe", "frame", "img", "picture", "source", "video", "audio", "track", "object", "embed", "form", "input", "button", "base", "style", "svg", "canvas"}
	absolute := regexp.MustCompile(`(?i)\b(src|href|action|data|poster|srcset|formaction)\s*=\s*"\s*(?:[a-z][a-z0-9+.-]*:)?//`)
	handler := regexp.MustCompile(`(?i)\s(on[a-z]+|style|srcdoc)\s*=`)
	for _, m := range tag.FindAllStringSubmatch(page, -1) {
		name, attrs := strings.ToLower(m[1]), m[2]
		if slices.Contains(forbidden, name) {
			t.Errorf("<%s> is no part of a page that loads nothing", name)
		}
		if handler.MatchString(attrs) {
			t.Errorf("<%s%s>: an inline handler or style", name, attrs)
		}
		switch name {
		case "a":
			// a link the reader follows is no resource, and sends no referrer
			if absolute.MatchString(attrs) && !strings.Contains(attrs, `rel="noreferrer"`) {
				t.Errorf("<a%s> leaves the page and sends a referrer", attrs)
			}
		case "link":
			if absolute.MatchString(attrs) || !strings.Contains(attrs, `href="/app-host.css"`) {
				t.Errorf("<link%s> is no request to the page's own style", attrs)
			}
		case "script":
			if absolute.MatchString(attrs) {
				t.Errorf("<script%s> loads from another host", attrs)
			}
		default:
			if absolute.MatchString(attrs) {
				t.Errorf("<%s%s> names another host", name, attrs)
			}
		}
	}
	for _, want := range []string{
		`<meta name="referrer" content="no-referrer">`,
		`<meta name="robots" content="noindex, nofollow">`,
		`<html lang="en">`,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("the page lacks %s", want)
		}
	}
	csp := regexp.MustCompile(`http-equiv="Content-Security-Policy" content="([^"]*)"`).FindStringSubmatch(page)
	if csp == nil {
		t.Fatal("the page has no content security policy")
	}
	for _, want := range []string{"default-src 'none'", "script-src 'self'", "style-src 'self'", "base-uri 'none'", "form-action 'none'"} {
		if !strings.Contains(csp[1], want) {
			t.Errorf("the policy %q lacks %s", csp[1], want)
		}
	}
	for _, bad := range []string{"unsafe", "connect-src", "img-src", "http", "*", "data:"} {
		if strings.Contains(csp[1], bad) {
			t.Errorf("the policy %q has %s", csp[1], bad)
		}
	}
	// every text is twice, in the two languages
	en := strings.Count(page, `lang="en"`) - 1 // the root element's
	if de := strings.Count(page, `lang="de"`); en != de {
		t.Errorf("%d English texts and %d German ones", en, de)
	}
}

// comments strips the // and /* */ comments of a script, which hold the
// words the checks look for as well.
func comments(src string) string {
	src = regexp.MustCompile(`(?s)/\*.*?\*/`).ReplaceAllString(src, "")
	return regexp.MustCompile(`(?m)^\s*//.*$`).ReplaceAllString(src, "")
}

func TestScriptHasNoWayOut(t *testing.T) {
	code := comments(read(t, "add.js"))
	for _, bad := range []string{
		"innerHTML", "outerHTML", "insertAdjacentHTML", "document.write", "eval(", "new Function", "srcdoc", ".src ", ".src=",
		"fetch", "XMLHttpRequest", "sendBeacon", "WebSocket", "EventSource", "importScripts", "import(", "Worker", "Image(",
		"localStorage", "sessionStorage", "indexedDB", "document.cookie", "caches",
		"window.open", "location.assign", "location.replace", "location.href =", "location =", "history.",
		"setTimeout", "setInterval", "postMessage", "addEventListener",
	} {
		if strings.Contains(code, bad) {
			t.Errorf("add.js uses %s", bad)
		}
	}
	for _, m := range regexp.MustCompile(`createElement\(([^)]*)\)`).FindAllStringSubmatch(code, -1) {
		if m[1] != "'li'" {
			t.Errorf("add.js makes an element of %s: only the list's items", m[1])
		}
	}
	if !strings.Contains(read(t, "add.js"), "'use strict';") {
		t.Error("add.js is not strict")
	}
}

func TestPrivacyNote(t *testing.T) {
	note := read(t, "privacy.html")
	if strings.Contains(note, "<script") {
		t.Error("the privacy note runs a script")
	}
	for _, want := range []string{`id="en"`, `id="de"`, `<section id="de" lang="de">`, "assetlinks.json", "https://massimo.metaworx.ch/privacy.html", hostName} {
		if !strings.Contains(note, want) {
			t.Errorf("the privacy note lacks %s", want)
		}
	}
	en := regexp.MustCompile(`As of (\d+) ([A-Z][a-z]+) (\d{4})`).FindStringSubmatch(note)
	de := regexp.MustCompile(`Stand: (\d+)\. ([A-Z][a-zä]+) (\d{4})`).FindStringSubmatch(note)
	if en == nil || de == nil {
		t.Fatal("the note does not state its date in both languages")
	}
	months := map[string]string{"December": "Dezember", "November": "November", "January": "Januar", "February": "Februar", "March": "März", "April": "April",
		"May": "Mai", "June": "Juni", "July": "Juli", "August": "August", "September": "September", "October": "Oktober"}
	if en[1] != de[1] || months[en[2]] != de[2] || en[3] != de[3] {
		t.Errorf("the dates differ: %v and %v", en[1:], de[1:])
	}
	// the page's own account is true to what it is: the same words as the page's
	for _, f := range []string{"privacy.html", "add.html", "index.html"} {
		page := read(t, f)
		for _, m := range tag.FindAllStringSubmatch(page, -1) {
			if strings.EqualFold(m[1], "img") || strings.EqualFold(m[1], "iframe") {
				t.Errorf("%s has <%s>", f, m[1])
			}
		}
		if !strings.Contains(page, `GENERATED PARTIAL docs/fragments/_trademark.md`) {
			t.Errorf("%s lacks the trademark notice", f)
		}
	}
}

// TestIndexPage keeps the home of the host to what it is: a page that says
// what the app is and where to get it, in both languages, with no script and
// nothing loaded; a source that is not published is "planned" and has no
// link, so that no address of a listing that does not exist is written down;
// and it promises no notifications while the app has none.
func TestIndexPage(t *testing.T) {
	page := read(t, "index.html")
	if strings.Contains(page, "<script") {
		t.Error("the home page runs a script")
	}
	csp := regexp.MustCompile(`http-equiv="Content-Security-Policy" content="([^"]*)"`).FindStringSubmatch(page)
	if csp == nil || strings.Contains(csp[1], "script-src") || !strings.Contains(csp[1], "default-src 'none'") {
		t.Errorf("the home page's policy is %v, want default-src 'none' and no script-src", csp)
	}
	for _, want := range []string{`<section id="en">`, `<section id="de" lang="de">`, `name="referrer" content="no-referrer"`,
		"several servers", "biometrics", "mehrere Server", "Biometrie"} {
		if !strings.Contains(page, want) {
			t.Errorf("the home page lacks %q", want)
		}
	}
	if strings.Contains(page, "noindex") {
		t.Error("the home page is kept out of search engines")
	}
	for _, not := range []string{"notification", "Benachrichtigung"} {
		if strings.Contains(page, not) {
			t.Errorf("the home page speaks of %q, which the app does not have", not)
		}
	}
	// each source, once in each language: the two listings that do not exist
	// yet as planned and without a link, the project's repository linked
	for _, src := range []string{"Google Play", "F-Droid's own catalogue", "own F-Droid repository", "Katalog von F-Droid", "eigene F-Droid-Repository"} {
		if !strings.Contains(page, src) {
			t.Errorf("the home page does not name %s", src)
		}
	}
	if n := strings.Count(page, ": planned.") + strings.Count(page, ": geplant."); n != 4 {
		t.Errorf("%d sources are marked planned, want the two in each language", n)
	}
	// the project's own repository is said to be live, in each language
	for _, want := range []string{": live, for F-Droid's app;", ": verfügbar, für die F-Droid-App;"} {
		if !strings.Contains(page, want) {
			t.Errorf("the home page lacks %q", want)
		}
	}
	// only these addresses are linked; a listing's address is added with its release
	allowed := []string{"https://github.com/metaworx/massimo/releases", "https://massimo.metaworx.ch/fdroid/", "https://massimo.metaworx.ch/", "https://github.com/metaworx/massimo", "/privacy.html", "/app-host.css", "#en", "#de"}
	for _, m := range regexp.MustCompile(`(?i)\b(?:href|src)="([^"]*)"`).FindAllStringSubmatch(page, -1) {
		if !slices.Contains(allowed, m[1]) {
			t.Errorf("the home page links %s", m[1])
		}
	}
	if !strings.Contains(read(t, "add.html"), `<a href="/">`) {
		t.Error("/add does not link to the home page for the app")
	}
}

// TestScript runs add_test.js, the page's behaviour in a fake page, with
// node's own runner; the test skips where there is no node, which CI's Linux
// runners have.
func TestScript(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("no node")
	}
	out, err := exec.Command(node, "--test", "add_test.js").CombinedOutput()
	if err != nil {
		t.Fatalf("add_test.js failed: %v\n%s", err, out)
	}
}
