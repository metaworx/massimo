// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

// Package update finds Massimo releases on GitHub, verifies them and
// replaces the running binary with a newer one; it also reads what a
// box's package source, apt's index or brew's tap, has of them
// (source.go).
//
// Every release carries massimo-release.json, a manifest naming the
// version, the commit, the flavour (what the build was released as:
// alpha for v0.12.0-alpha.1, stable for v1.0.0, devel and nightly for the
// rolling builds) and the SHA-256 of every binary, and
// massimo-release.json.sig, an Ed25519 signature of the manifest's exact
// bytes made by the release workflow. Numbered releases are signed with
// a key that only tag builds can use (release-key.pem), the rolling
// builds with a second one that main can use (rolling-key.pem), which is
// accepted for the rolling flavours alone. Both public keys are compiled
// in, so a binary accepts only what they signed: a release, an asset or a
// manifest changed on GitHub or on the way fails verification.
// SHA256SUMS is published as well, for people checking a download by
// hand.
//
// A box follows a channel, one of the flavours: it takes the newest
// release whose flavour is its channel or a more stable one (Accepts).
// The rolling builds are one GitHub release each, tagged release/devel
// and release/nightly and replaced in place; their version is the one in
// their manifest.
package update

import (
	"cmp"
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"crypto/x509"
	_ "embed"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"regexp"
	"runtime"
	"runtime/debug"
	"slices"
	"strings"
	"time"

	"go.metaworx.ch/massimo/internal/cause"
)

// Repo is the GitHub repository releases come from.
const Repo = "metaworx/massimo"

// Names of the release assets beside the binaries.
const (
	ManifestName  = "massimo-release.json"
	SignatureName = ManifestName + ".sig"
)

// MaxBinarySize bounds a download; today's binaries are about 10 MB.
const MaxBinarySize = 64 << 20

const maxManifestSize = 64 << 10

// maxVerify bounds how many releases Latest fetches manifests for.
const maxVerify = 30

//go:embed release-key.pem
var releaseKeyPEM []byte

//go:embed rolling-key.pem
var rollingKeyPEM []byte

// ReleaseKey returns the compiled-in public key releases are signed with.
func ReleaseKey() ed25519.PublicKey {
	k, err := ParsePublicKey(releaseKeyPEM)
	if err != nil {
		panic("update: bad compiled-in release key: " + err.Error())
	}
	return k
}

// RollingKey returns the compiled-in public key the rolling builds are
// signed with, which is accepted for the rolling flavours alone.
func RollingKey() ed25519.PublicKey {
	k, err := ParsePublicKey(rollingKeyPEM)
	if err != nil {
		panic("update: bad compiled-in rolling key: " + err.Error())
	}
	return k
}

// Flavours are what a build is released as, from the least stable to the
// most: a box following one takes it and every one after it (Accepts).
var Flavours = []string{"devel", "nightly", "alpha", "beta", "rc", "stable"}

// RollingPrefix begins the tag of a rolling build's GitHub release, the
// flavour after it: release/devel. The release branches share it
// (release/alpha), which is why a name is never both a branch and a tag.
const RollingPrefix = "release/"

// Rolling says whether a flavour's builds are one release replaced in
// place, built from main rather than from a tag.
func Rolling(flavour string) bool { return flavour == "devel" || flavour == "nightly" }

// Accepts says whether a box following channel takes a release of this
// flavour: the same name, or a flavour at least as stable as the channel.
// A name that is not one of the Flavours (a branch's own, the phase-0 of
// the first releases) takes only itself.
func Accepts(channel, flavour string) bool {
	if channel == flavour {
		return true
	}
	c, f := slices.Index(Flavours, channel), slices.Index(Flavours, flavour)
	return c >= 0 && f >= c
}

// ParsePublicKey reads an Ed25519 public key in PEM ("BEGIN PUBLIC KEY",
// as `openssl pkey -pubout` writes it).
func ParsePublicKey(b []byte) (ed25519.PublicKey, error) {
	blk, _ := pem.Decode(b)
	if blk == nil {
		return nil, errors.New("no PEM block")
	}
	k, err := x509.ParsePKIXPublicKey(blk.Bytes)
	if err != nil {
		return nil, err
	}
	ek, ok := k.(ed25519.PublicKey)
	if !ok {
		return nil, fmt.Errorf("%T is not an Ed25519 key", k)
	}
	return ek, nil
}

// Manifest is the signed description of one release.
type Manifest struct {
	// Tag is the version: the release tag, or for a rolling build what
	// packaging/version.sh calls its commit: git describe's name,
	// v0.12.0-alpha.1-37-gabc1234, or, for a line that has no tag yet, the
	// line's own, v0.19.0-0.dev-4242-gabc1234.
	Tag string `json:"tag"`
	// Release is the tag of the GitHub release where it is not Tag:
	// release/devel.
	Release string `json:"release,omitempty"`
	Commit  string `json:"commit"`
	// Flavour is what the build was released as. Its JSON name is the
	// channel's of the binaries already out, which take a release whose
	// "channel" is the one they follow.
	Flavour    string            `json:"channel"`
	Prerelease bool              `json:"prerelease"`
	Assets     map[string]string `json:"assets"` // file name → SHA-256, hex
}

// Release is a GitHub release whose manifest verified.
type Release struct {
	Manifest
	Version Version
	URL     string            // the release page
	assets  map[string]string // file name → download URL
}

var channelRe = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._/-]{0,99}$`)

// ValidChannel reports whether s can name a channel (a git branch name of
// the plain kind).
func ValidChannel(s string) bool { return channelRe.MatchString(s) && !strings.Contains(s, "..") }

// AssetName is the release file holding a binary for this platform, as
// the Makefile names them: massimo-linux-armv6, massimo-windows-amd64.exe.
func AssetName() string {
	return assetName(runtime.GOOS, runtime.GOARCH, goarm())
}

func assetName(goos, goarch, arm string) string {
	arch := goarch
	if goarch == "arm" {
		arch = "armv" + arm
	}
	name := "massimo-" + goos + "-" + arch
	if goos == "windows" {
		name += ".exe"
	}
	return name
}

// goarm returns the ARM version this binary was built for ("6", "7"),
// from the build settings Go records; armv6 binaries run everywhere, so
// an unknown value gives 6.
func goarm() string {
	if bi, ok := debug.ReadBuildInfo(); ok {
		for _, s := range bi.Settings {
			if s.Key == "GOARM" && s.Value != "" {
				return s.Value[:1] // "7" or "7,softfloat"
			}
		}
	}
	return "6"
}

// Client talks to the GitHub releases API.
type Client struct {
	API  string // https://api.github.com
	Repo string
	HTTP *http.Client
	Key  ed25519.PublicKey
	// RollingKey, where set, also verifies a manifest, of a rolling
	// flavour only.
	RollingKey ed25519.PublicKey
	Token      string // optional, for the API only: see TokenVar
	// Idle is the longest pause in a download's data, DownloadIdle
	// when 0; the download itself has no time limit of the client's.
	Idle time.Duration
}

// DownloadIdle is how long a download may go without data: a Pi 1 on a
// slow line takes minutes for a binary, which the API's two minutes
// would cut off, while a stalled one should not wait for ever.
const DownloadIdle = time.Minute

// TokenVar names an optional GitHub token. Without one GitHub allows 60
// API requests an hour per address, which a shared address (a CI runner,
// a large NAT) can use up; a token of any kind, with no rights at all,
// raises that. With one a release's files come through the API too, as
// its list does, rather than from github.com's download pages, which on
// 2026-11-08 held requests without a token until the check gave up. It
// changes only the way: what is installed is still decided by the
// signature against the compiled-in key.
const TokenVar = "MASSIMO_GITHUB_TOKEN"

// APIVar names the API base to use instead of https://api.github.com,
// for tests only: the CI job serves its own releases there, signed with
// a test key compiled into the binaries it builds. A release still has
// to verify against the compiled-in key, so pointing it elsewhere
// installs nothing a release binary would not; the token is not sent
// there.
const APIVar = "MASSIMO_UPDATE_API"

// NewClient returns a client for Repo with the compiled-in key and the
// token from TokenVar, if set.
func NewClient() *Client {
	c := &Client{API: "https://api.github.com", Repo: Repo, HTTP: &http.Client{Timeout: 2 * time.Minute}, Key: ReleaseKey(), RollingKey: RollingKey(), Token: os.Getenv(TokenVar)}
	if api := strings.TrimRight(os.Getenv(APIVar), "/"); api != "" {
		c.API, c.Token = api, ""
	}
	return c
}

type ghRelease struct {
	TagName    string `json:"tag_name"`
	HTMLURL    string `json:"html_url"`
	Draft      bool   `json:"draft"`
	Prerelease bool   `json:"prerelease"`
	Assets     []struct {
		Name string `json:"name"`
		URL  string `json:"browser_download_url"`
		API  string `json:"url"` // the API's, which fileAccept gets the bytes of
	} `json:"assets"`
}

// fileAccept asks for a release file's bytes: of the API's asset URL,
// which answers its description in JSON otherwise; a download URL sends
// the bytes either way.
const fileAccept = "application/octet-stream"

// retryWaits are the pauses before a request is sent again, when GitHub
// answered 502, 503 or 504 or the connection failed before an answer
// (retryable): its hosts have outages of seconds, which the server's
// check would otherwise keep for checkEvery. A variable for the tests.
var retryWaits = []time.Duration{2 * time.Second, 5 * time.Second}

// answerWait is how long an attempt waits for GitHub's answer, its status
// and headers after any redirects, before it is sent again: on 2026-11-08
// github.com held requests without a token until the server's check ran
// out. The body has its own bounds, the client's Timeout or a download's
// idle time: a release list of some MiB takes a Pi on a slow line longer.
// A variable for the tests.
var answerWait = 10 * time.Second

// errNoAnswer ends an attempt whose answer did not come within answerWait.
var errNoAnswer error = noAnswer{}

// noAnswer is errNoAnswer's type: a time run out, as its Timeout says,
// which the server says as one (internal/cause).
type noAnswer struct{}

// Error is "no answer".
func (noAnswer) Error() string { return "no answer" }

// Timeout reports that a time ran out.
func (noAnswer) Timeout() bool { return true }

// retryable says whether a request that got resp or err is worth sending
// again: a gateway's or server's passing state, a connection that failed
// before an answer, or an answer that did not come within answerWait.
// Not a timeout of the client's, which gave the request its time, nor
// the end of ctx; and not GitHub's rate limits (403, 429), where seconds
// do not help and a token does (TokenVar).
func retryable(ctx context.Context, resp *http.Response, err error) bool {
	if err != nil {
		if ctx.Err() != nil {
			return false
		}
		var ne net.Error
		return errors.Is(err, errNoAnswer) || !(errors.As(err, &ne) && ne.Timeout())
	}
	switch resp.StatusCode {
	case http.StatusBadGateway, http.StatusServiceUnavailable, http.StatusGatewayTimeout:
		return true
	}
	return false
}

// do sends the request newReq makes with an attempt's context (send),
// and again after each of retryWaits while retryable says so. It returns
// the last response or error as it came, and the number of attempts; a
// wait ends with ctx.
func do(ctx context.Context, hc *http.Client, newReq func(context.Context) (*http.Request, error)) (*http.Response, int, error) {
	for attempt := 1; ; attempt++ {
		actx, end := context.WithCancelCause(ctx)
		req, err := newReq(actx)
		if err != nil {
			end(nil)
			return nil, attempt, err
		}
		resp, err := send(hc, req, end)
		if attempt > len(retryWaits) || !retryable(ctx, resp, err) {
			return resp, attempt, err
		}
		wait := time.NewTimer(retryWaits[attempt-1])
		select {
		case <-ctx.Done():
			wait.Stop()
			return resp, attempt, err
		case <-wait.C:
		}
		if resp != nil {
			io.Copy(io.Discard, io.LimitReader(resp.Body, 4<<10)) // so that the connection is reused
			resp.Body.Close()
		}
	}
}

// send sends one attempt, req made with a context that end ends: with
// errNoAnswer when no answer has come within answerWait, and otherwise
// once the response's body is closed.
func send(hc *http.Client, req *http.Request, end context.CancelCauseFunc) (*http.Response, error) {
	late := time.AfterFunc(answerWait, func() { end(errNoAnswer) })
	resp, err := hc.Do(req)
	if !late.Stop() {
		// The wait ran out, perhaps as the answer came: its body would
		// be cut off with the context.
		end(errNoAnswer)
		if err == nil {
			resp.Body.Close()
			err = req.Context().Err()
		}
		if errors.Is(context.Cause(req.Context()), errNoAnswer) {
			err = fmt.Errorf("GET %s: %w within %s", req.URL.Redacted(), errNoAnswer, answerWait)
		}
		return nil, err
	}
	if err != nil {
		end(nil)
		return nil, err
	}
	resp.Body = endingBody{resp.Body, end}
	return resp, nil
}

// endingBody ends its attempt's context when it is closed.
type endingBody struct {
	io.ReadCloser
	end context.CancelCauseFunc
}

func (b endingBody) Close() error {
	err := b.ReadCloser.Close()
	b.end(nil)
	return err
}

// statusError is the error of resp, the answer to a GET of url whose
// status is not taken, "GET <url>: <status>": a cause.HTTPStatus, so
// that the server says it by its cause, anonymous where the request that
// got resp carried no credentials, as a release's file after a redirect
// to another host carries none (request), and rate limited where resp
// says so (rateLimited).
func statusError(url string, resp *http.Response) error {
	anonymous := resp.Request == nil || resp.Request.Header.Get("Authorization") == ""
	return &cause.HTTPStatus{Code: resp.StatusCode, Status: resp.Status, Where: "GET " + url, Anonymous: anonymous, RateLimited: rateLimited(resp)}
}

// rateLimited says whether resp is a rate limit's answer: a 403 or a 429
// with X-RateLimit-Remaining: 0, as GitHub's once a token's requests are
// used up, or with Retry-After, as its limits on requests in quick
// succession.
func rateLimited(resp *http.Response) bool {
	if resp.StatusCode != http.StatusForbidden && resp.StatusCode != http.StatusTooManyRequests {
		return false
	}
	return resp.Header.Get("X-RateLimit-Remaining") == "0" || resp.Header.Get("Retry-After") != ""
}

// attempts is what an error adds after more than one attempt.
func attempts(n int) string {
	if n < 2 {
		return ""
	}
	return fmt.Sprintf(" (%d attempts)", n)
}

// request makes a GET of url for ctx, asking for accept where set. Only
// one to the API carries the token: the API answers a release file with
// a redirect to the file host, which net/http sends without it, another
// host.
func (c *Client) request(ctx context.Context, url, accept string) (*http.Request, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	if accept != "" {
		req.Header.Set("Accept", accept)
	}
	if c.Token != "" && strings.HasPrefix(url, c.API+"/") {
		req.Header.Set("Authorization", "Bearer "+c.Token)
	}
	return req, nil
}

func (c *Client) get(ctx context.Context, url string, limit int64, accept string) ([]byte, error) {
	resp, n, err := do(ctx, c.HTTP, func(actx context.Context) (*http.Request, error) {
		return c.request(actx, url, accept)
	})
	if err != nil {
		return nil, fmt.Errorf("%w%s", err, attempts(n))
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%w%s", statusError(url, resp), attempts(n))
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(b)) > limit {
		return nil, fmt.Errorf("GET %s: more than %d bytes", url, limit)
	}
	return b, nil
}

func (c *Client) list(ctx context.Context) ([]ghRelease, error) {
	b, err := c.get(ctx, c.API+"/repos/"+c.Repo+"/releases?per_page=100", 8<<20, "application/vnd.github+json")
	if err != nil {
		return nil, err
	}
	var rels []ghRelease
	if err := json.Unmarshal(b, &rels); err != nil {
		return nil, fmt.Errorf("releases: %w", err)
	}
	return rels, nil
}

// errNoManifest is a release from before the signed manifests: no
// flavour's, and no reason why a channel has no release.
var errNoManifest = errors.New("no signed manifest")

// verify fetches a release's manifest and signature and checks both.
func (c *Client) verify(ctx context.Context, gr ghRelease) (*Release, error) {
	r := &Release{URL: gr.HTMLURL, assets: map[string]string{}}
	for _, a := range gr.Assets {
		r.assets[a.Name] = a.URL
		// With a token through the API, as the list came (TokenVar); an
		// address elsewhere is not taken, since the API's alone gets it.
		if c.Token != "" && strings.HasPrefix(a.API, c.API+"/") {
			r.assets[a.Name] = a.API
		}
	}
	if r.assets[ManifestName] == "" || r.assets[SignatureName] == "" {
		return nil, fmt.Errorf("release %s has %w", gr.TagName, errNoManifest)
	}
	manifest, err := c.get(ctx, r.assets[ManifestName], maxManifestSize, fileAccept)
	if err != nil {
		return nil, err
	}
	sig, err := c.get(ctx, r.assets[SignatureName], 4<<10, fileAccept)
	if err != nil {
		return nil, err
	}
	m, err := c.verifyManifest(manifest, sig)
	if err != nil {
		return nil, fmt.Errorf("release %s: %w", gr.TagName, err)
	}
	if name := cmp.Or(m.Release, m.Tag); name != gr.TagName {
		return nil, fmt.Errorf("release %s carries the manifest of %s", gr.TagName, name)
	}
	r.Manifest = *m
	r.Version, _ = ParseVersion(m.Tag)
	return r, nil
}

// verifyManifest checks the manifest against the release key, else
// against the rolling key, which signs the rolling flavours alone.
func (c *Client) verifyManifest(manifest, sig []byte) (*Manifest, error) {
	m, err := VerifyManifest(c.Key, manifest, sig)
	if err == nil || c.RollingKey == nil {
		return m, err
	}
	m, rerr := VerifyManifest(c.RollingKey, manifest, sig)
	switch {
	case rerr != nil:
		return nil, err // the release key's reason
	case !Rolling(m.Flavour):
		return nil, fmt.Errorf("signed with the rolling key, which does not sign the flavour %q", m.Flavour)
	}
	return m, nil
}

// VerifyManifest checks the signature (base64, as openssl and base64
// write it) over the manifest's bytes and parses the manifest. Its
// version is a release tag, or for a rolling flavour a build some
// commits after one; never a modified build.
func VerifyManifest(key ed25519.PublicKey, manifest, sig []byte) (*Manifest, error) {
	raw, err := base64.StdEncoding.DecodeString(strings.TrimSpace(string(sig)))
	if err != nil {
		return nil, fmt.Errorf("signature: %w", err)
	}
	if !ed25519.Verify(key, manifest, raw) {
		return nil, errors.New("signature does not verify against the release key")
	}
	var m Manifest
	if err := json.Unmarshal(manifest, &m); err != nil {
		return nil, fmt.Errorf("manifest: %w", err)
	}
	v, ok := ParseVersion(m.Tag)
	switch {
	case !ok:
		return nil, fmt.Errorf("manifest names no version tag (%q)", m.Tag)
	case v.Dirty, !v.Tag() && !Rolling(m.Flavour):
		return nil, fmt.Errorf("manifest's version %s is no release of the flavour %q", m.Tag, m.Flavour)
	}
	return &m, nil
}

// Latest returns the newest signed release a box on the channel takes
// (Accepts), or nil when there is none. A release whose tag hints at a
// flavour the channel does not take (hintedFlavour) is left out
// unfetched. The rolling builds, whose version is in their manifest
// alone, are verified first; the numbered releases are then tried newest
// first by version, as long as one is newer than the best so far, and
// one that fails verification is skipped, its error kept for when
// nothing verifies; one without a manifest, from before the manifests, is
// skipped without an error.
func (c *Client) Latest(ctx context.Context, channel string) (*Release, error) {
	rels, err := c.list(ctx)
	if err != nil {
		return nil, err
	}
	var best *Release
	var firstErr error
	try := func(gr ghRelease) bool {
		r, err := c.verify(ctx, gr)
		if err != nil {
			if firstErr == nil && !errors.Is(err, errNoManifest) {
				firstErr = err
			}
			return false
		}
		if !Accepts(channel, r.Flavour) {
			return false
		}
		if best == nil || Compare(r.Version, best.Version) > 0 {
			best = r
		}
		return true
	}
	type cand struct {
		gr ghRelease
		v  Version
	}
	var cands []cand
	for _, gr := range rels {
		if gr.Draft {
			continue
		}
		if hint := hintedFlavour(gr); hint != "" && !Accepts(channel, hint) {
			continue
		}
		if strings.HasPrefix(gr.TagName, RollingPrefix) {
			try(gr)
		} else if v, ok := ParseVersion(gr.TagName); ok && v.Tag() {
			cands = append(cands, cand{gr, v})
		}
	}
	slices.SortStableFunc(cands, func(a, b cand) int { return Compare(b.v, a.v) })
	if len(cands) > maxVerify {
		cands = cands[:maxVerify] // a channel without a recent release has none worth installing
	}
	for _, cd := range cands {
		if best != nil && Compare(cd.v, best.Version) <= 0 {
			break
		}
		if try(cd.gr) {
			break
		}
	}
	if best != nil {
		return best, nil
	}
	return nil, firstErr
}

// labelRe is release.yml's rule for the flavour a tag names: its
// pre-release label, as alpha of v0.9.0-alpha.1, in a tag of the full
// shape vX.Y.Z-<label>.N.
var labelRe = regexp.MustCompile(`^v[0-9]+\.[0-9]+\.[0-9]+-([a-z][a-z0-9]*)\.[0-9]+$`)

// plainRe is a tag without a label, which release.yml releases as stable.
var plainRe = regexp.MustCompile(`^v[0-9]+\.[0-9]+\.[0-9]+$`)

// hintedFlavour is the flavour a release names before its manifest is
// fetched, "" where it names none: release.yml makes a tag's label its
// flavour, stable without one, and tags a rolling build's release with
// the flavour after RollingPrefix. Neither is signed, so the hint only
// spares the requests for releases the channel does not take; the
// manifest decides. The two releases before v0.1.0-alpha.12 are on
// phase-0 under alpha's label and are no longer found there.
func hintedFlavour(gr ghRelease) string {
	if f, ok := strings.CutPrefix(gr.TagName, RollingPrefix); ok {
		return f
	}
	if m := labelRe.FindStringSubmatch(gr.TagName); m != nil {
		return m[1]
	}
	if plainRe.MatchString(gr.TagName) {
		return "stable"
	}
	return ""
}

// ByTag returns the signed release with this tag (release/devel for a
// rolling build), of whatever flavour.
func (c *Client) ByTag(ctx context.Context, tag string) (*Release, error) {
	rels, err := c.list(ctx)
	if err != nil {
		return nil, err
	}
	for _, gr := range rels {
		if gr.TagName == tag && !gr.Draft {
			return c.verify(ctx, gr)
		}
	}
	return nil, fmt.Errorf("no release %s", tag)
}

// Download writes the named binary of the release to w and fails unless
// its SHA-256 is the one the manifest states; w then holds unverified
// bytes and must be discarded.
func (c *Client) Download(ctx context.Context, r *Release, name string, w io.Writer) error {
	want, ok := r.Assets[name]
	if !ok {
		return fmt.Errorf("release %s has no %s", r.Tag, name)
	}
	url := r.assets[name]
	if url == "" {
		return fmt.Errorf("release %s lists %s in its manifest but has no such file", r.Tag, name)
	}
	// Bounded by ctx and by a pause in the data, not by the client's
	// Timeout, which counts the whole body.
	idle := c.Idle
	if idle <= 0 {
		idle = DownloadIdle
	}
	ctx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)
	stall := time.AfterFunc(idle, func() { cancel(fmt.Errorf("GET %s: no data for %s", url, idle)) })
	defer stall.Stop()
	stalled := func(err error) error {
		if cause := context.Cause(ctx); cause != nil && !errors.Is(cause, context.Canceled) && !errors.Is(cause, context.DeadlineExceeded) {
			return cause
		}
		return err
	}
	var hc http.Client
	if c.HTTP != nil {
		hc = *c.HTTP
	}
	hc.Timeout = 0
	// Sent again as do says until the body starts: from then on w holds
	// its bytes, and a failure ends the download. The idle time counts
	// from each attempt; the answer wait, shorter, ends a start that
	// hangs first.
	resp, tries, err := do(ctx, &hc, func(actx context.Context) (*http.Request, error) {
		stall.Reset(idle)
		return c.request(actx, url, fileAccept)
	})
	if err != nil {
		return stalled(fmt.Errorf("%w%s", err, attempts(tries)))
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("%w%s", statusError(url, resp), attempts(tries))
	}
	h := sha256.New()
	n, err := io.Copy(io.MultiWriter(w, h), io.LimitReader(idleReader{resp.Body, stall, idle}, MaxBinarySize+1))
	if err != nil {
		return stalled(err)
	}
	if n > MaxBinarySize {
		return fmt.Errorf("%s is larger than %d bytes", name, MaxBinarySize)
	}
	if got := hex.EncodeToString(h.Sum(nil)); !strings.EqualFold(got, want) {
		return fmt.Errorf("%s: SHA-256 %s, the signed manifest says %s", name, got, want)
	}
	return nil
}

// idleReader moves a download's stall timer on with every read that
// brings data.
type idleReader struct {
	r     io.Reader
	stall *time.Timer
	idle  time.Duration
}

func (r idleReader) Read(p []byte) (int, error) {
	n, err := r.r.Read(p)
	if n > 0 {
		r.stall.Reset(r.idle)
	}
	return n, err
}
