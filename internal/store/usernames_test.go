// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

// The rule of a login name (AP Apartments v1.6, Block 14).

import (
	"bytes"
	"context"
	"errors"
	"net"
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/testkit"
)

// named is a name of n characters, the signs a name may hold among them.
func named(n int) string { return "a" + strings.Repeat("+'._@-b", n/7+1)[:n-1] }

func TestUserNameRule(t *testing.T) {
	t.Parallel()
	for _, n := range []int{1, 64, 254} {
		if !GoodName(named(n)) {
			t.Errorf("%d characters refused", n)
		}
	}
	if GoodName(named(255)) || GoodName("") {
		t.Error("255 characters or none taken")
	}
	for _, c := range []string{"o'brien", "anna+flat@example.invalid", "a'", "1@"} {
		if !GoodName(c) {
			t.Errorf("%q refused", c)
		}
	}
	for _, c := range []string{"+anna", "'anna", ".anna", "@anna", "an na", "anna:x", "Anna", "a\"b", "a%40b", "änna"} {
		if GoodName(c) {
			t.Errorf("%q taken", c)
		}
	}
}

// The page's copy of the rule and its length are the store's.
func TestPageUserName(t *testing.T) {
	t.Parallel()
	b, err := os.ReadFile("../server/ui/src/shared/username.tsx")
	if err != nil {
		t.Fatal(err)
	}
	m := regexp.MustCompile(`(?m)^export const USER_NAME = /(.+)/;$`).FindSubmatch(b)
	n := regexp.MustCompile(`(?m)^const MAX_USER_NAME = (\d+);$`).FindSubmatch(b)
	if m == nil || n == nil {
		t.Fatal("username.tsx declares no USER_NAME or MAX_USER_NAME")
	}
	if string(n[1]) != strconv.Itoa(MaxUserName) {
		t.Errorf("MAX_USER_NAME is %s, MaxUserName %d", n[1], MaxUserName)
	}
	page := regexp.MustCompile(string(m[1]))
	check := func(name string) {
		if page.MatchString(name) != GoodName(name) {
			t.Errorf("%q: the page takes it %v, the store %v", name, page.MatchString(name), GoodName(name))
		}
	}
	for c := rune(0); c < 0x250; c++ {
		check(string(c))
		check("a" + string(c))
	}
	for _, l := range []int{MaxUserName - 1, MaxUserName, MaxUserName + 1} {
		check(named(l))
	}
	// boot.js, which runs before the page's modules, holds an invitation's
	// name to the same rule.
	boot, err := os.ReadFile("../server/ui/boot.js")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(boot, []byte("!/"+string(m[1])+"/.test(user)")) {
		t.Errorf("boot.js does not hold a name to %s", m[1])
	}
}

func TestEmailName(t *testing.T) {
	t.Parallel()
	for _, n := range []string{"anna@example.invalid", "o'brien+x@sub.example.invalid", "a@xn--mnchen-3ya.example", "a@b.xn--p1ai"} {
		if !EmailName(n) {
			t.Errorf("%q is one", n)
		}
	}
	for _, n := range []string{"anna", "anna@localhost", "a@b@c.invalid", "@example.invalid", "a@.invalid", "a@example.invalid.",
		"a@-x.invalid", "a@x-.invalid", "a@x_y.invalid", "a@x'.invalid", "a@1.2.3.4", "a@münchen.example", "a@" + strings.Repeat("b", 64) + ".invalid"} {
		if EmailName(n) {
			t.Errorf("%q is none", n)
		}
	}
}

// fakeDNS answers as given, and records what it was asked.
type fakeDNS struct {
	mx    []*net.MX
	addrs []net.IPAddr
	mxErr error
	ipErr error
	asked []string
	left  time.Duration
}

func (f *fakeDNS) LookupMX(ctx context.Context, name string) ([]*net.MX, error) {
	f.asked = append(f.asked, "MX "+name)
	if d, ok := ctx.Deadline(); ok {
		f.left = time.Until(d)
	}
	return f.mx, f.mxErr
}

func (f *fakeDNS) LookupIPAddr(_ context.Context, host string) ([]net.IPAddr, error) {
	f.asked = append(f.asked, "IP "+host)
	return f.addrs, f.ipErr
}

func TestLookupNameDomain(t *testing.T) {
	t.Parallel()
	none := &net.DNSError{Err: "no such host", IsNotFound: true}
	timeout := &net.DNSError{Err: "timeout", IsTimeout: true}
	ip := []net.IPAddr{{IP: net.ParseIP("192.0.2.1")}}
	for name, c := range map[string]struct {
		dns  fakeDNS
		want error
	}{
		"an MX":                  {fakeDNS{mx: []*net.MX{{Host: "mail.example.invalid."}}}, nil},
		"no MX, an address":      {fakeDNS{mxErr: none, addrs: ip}, nil},
		"a null MX":              {fakeDNS{mx: []*net.MX{{Host: "."}}, addrs: ip}, ErrNameNoMail},
		"no such domain":         {fakeDNS{mxErr: none, ipErr: none}, ErrNameNoMail},
		"neither":                {fakeDNS{}, ErrNameNoMail},
		"no answer for the MX":   {fakeDNS{mxErr: timeout, addrs: ip}, ErrNameUnanswered},
		"no answer for the addr": {fakeDNS{mxErr: none, ipErr: timeout}, ErrNameUnanswered},
	} {
		err := LookupNameDomain(t.Context(), &c.dns, UserNamesEmailMX, "Anna@Example.invalid", nil)
		if !errors.Is(err, c.want) || c.want == nil && err != nil {
			t.Errorf("%s: %v, want %v", name, err, c.want)
		}
		if c.dns.asked[0] != "MX example.invalid." {
			t.Errorf("%s: asked %q", name, c.dns.asked)
		}
		if c.dns.left <= 0 || c.dns.left > MailLookupTimeout || MailLookupTimeout != 3*time.Second {
			t.Errorf("%s: %v left to DNS", name, c.dns.left)
		}
	}
	for _, level := range []string{UserNamesAny, UserNamesEmail} {
		var dns fakeDNS
		if err := LookupNameDomain(t.Context(), &dns, level, "anna@example.invalid", nil); err != nil || dns.asked != nil {
			t.Errorf("%s looks up: %v %v", level, dns.asked, err)
		}
	}
}

// Once the time is up, no address is asked for after the MX, and the
// answer is that DNS gave none, not that the domain takes no mail.
func TestLookupMailDomainOutOfTime(t *testing.T) {
	t.Parallel()
	late, cancel := context.WithCancel(t.Context())
	cancel()
	dns := fakeDNS{mxErr: &net.DNSError{Err: "no such host", IsNotFound: true}}
	if err := lookupMailDomain(late, &dns, "example.invalid"); !errors.Is(err, ErrNameUnanswered) || len(dns.asked) != 1 {
		t.Errorf("out of time after the MX: %v, asked %q", err, dns.asked)
	}
}

// A caller that went away gets its own end, not a word on DNS.
func TestLookupNameDomainCallerGone(t *testing.T) {
	t.Parallel()
	gone, cancel := context.WithCancel(t.Context())
	cancel()
	dns := deafDNS{make(chan struct{})}
	defer close(dns.release)
	if err := LookupNameDomain(gone, dns, UserNamesEmailMX, "anna@example.invalid", nil); !errors.Is(err, context.Canceled) || errors.Is(err, ErrNameUnanswered) {
		t.Errorf("a caller that went away: %v", err)
	}
}

// deafDNS ignores its context, as Go's LookupMX does on Windows: it
// answers when released.
type deafDNS struct{ release chan struct{} }

func (d deafDNS) LookupMX(context.Context, string) ([]*net.MX, error) {
	<-d.release
	return []*net.MX{{Host: "mail.example.invalid."}}, nil
}

func (d deafDNS) LookupIPAddr(context.Context, string) ([]net.IPAddr, error) { return nil, nil }

// The caller is answered in time also where the resolver ignores its
// context, and ended waits for the resolver.
func TestLookupNameDomainDeafResolver(t *testing.T) {
	t.Parallel()
	dns := deafDNS{make(chan struct{})}
	ended := make(chan struct{})
	// It returns while the resolver is still out: were it to wait, the
	// test would never come to release it.
	err := LookupNameDomain(t.Context(), dns, UserNamesEmailMX, "anna@example.invalid", func() { close(ended) })
	if !errors.Is(err, ErrNameUnanswered) || !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("a resolver out past its time: %v", err)
	}
	select {
	case <-ended:
		t.Error("ended before the resolver returned")
	default:
	}
	close(dns.release)
	testkit.Eventually(t, "ended, once the resolver returned", func() bool {
		select {
		case <-ended:
			return true
		default:
			return false
		}
	})
}

// The setting is read where a name is made; a value the store does not
// know refuses as email does.
func TestCheckNewName(t *testing.T) {
	t.Parallel()
	s := open(t, t.TempDir())
	ctx := t.Context()
	for set, c := range map[string]struct {
		level string
		plain error
	}{
		"": {UserNamesAny, nil}, "any": {UserNamesAny, nil}, "email": {UserNamesEmail, ErrNameNotEmail},
		"email_mx": {UserNamesEmailMX, ErrNameNotEmail}, "later": {UserNamesEmail, ErrNameNotEmail},
	} {
		if set != "" {
			if err := s.SetSetting(ctx, UserNamesKey, set); err != nil {
				t.Fatal(err)
			}
		}
		level, err := s.CheckNewName(ctx, "Anna@Example.invalid")
		if err != nil || level != c.level {
			t.Errorf("%q: %s %v", set, level, err)
		}
		if _, err := s.CheckNewName(ctx, "anna"); !errors.Is(err, c.plain) || c.plain == nil && err != nil {
			t.Errorf("%q, a plain name: %v", set, err)
		}
		if _, err := s.CheckNewName(ctx, "a b"); !errors.Is(err, ErrBadName) {
			t.Errorf("%q, a bad name: %v", set, err)
		}
		if set != "" {
			if err := s.SetSetting(ctx, UserNamesKey, "any"); err != nil {
				t.Fatal(err)
			}
		}
	}
}

// A provider's user takes its name or one with -2 where auth.user_names
// is any, the longest name among them; where it asks an address, the
// name is refused and not suffixed.
func TestAddIdentityUserNames(t *testing.T) {
	t.Parallel()
	s := open(t, t.TempDir())
	ctx := t.Context()
	p, err := s.AddProvider(ctx, AuthProvider{Key: "cloud", Issuer: "https://idp.example.invalid", ClientID: "c"}, 0)
	if err != nil {
		t.Fatal(err)
	}
	add := func(name, sub string) (User, error) {
		u, _, err := s.AddIdentityUser(ctx, User{Name: name, Role: RoleViewer}, p.ID, sub, "")
		return u, err
	}
	long := strings.Repeat("a", MaxUserName)
	for i, want := range []string{long, long[:MaxUserName-2] + "-2"} {
		u, err := add(long, "s"+strconv.Itoa(i))
		if err != nil || u.Name != want {
			t.Fatalf("%d: %d characters %v", i, len(u.Name), err)
		}
	}
	if err := s.SetSetting(ctx, UserNamesKey, UserNamesEmail); err != nil {
		t.Fatal(err)
	}
	if u, err := add("anna@example.invalid", "e1"); err != nil || u.Name != "anna@example.invalid" {
		t.Fatalf("an address: %q %v", u.Name, err)
	}
	if _, err := add("anna@example.invalid", "e2"); !errors.Is(err, ErrUserExists) {
		t.Errorf("a taken address: %v", err)
	}
	if _, ok, _ := s.User(ctx, "anna@example.invalid-2"); ok {
		t.Error("an address was suffixed")
	}
	if _, err := add("bert", "e3"); !errors.Is(err, ErrNameNotEmail) {
		t.Errorf("no address: %v", err)
	}
}

// A restore brings a name the setting would refuse today: it is taken as it
// is, and marked.
func TestRestoreBringsRefusedName(t *testing.T) {
	t.Parallel()
	s := open(t, t.TempDir())
	ctx := t.Context()
	if _, err := s.AddUser(ctx, User{Name: "anna", Role: RoleViewer}, "", 0); err != nil {
		t.Fatal(err)
	}
	from := backupDir(t, s)
	if err := s.DeleteUser(ctx, "anna", 0); err != nil {
		t.Fatal(err)
	}
	if err := s.SetSetting(ctx, UserNamesKey, UserNamesEmail); err != nil {
		t.Fatal(err)
	}
	if rep, err := s.Restore(ctx, RestoreSelection{Scopes: []string{ScopeUsers}, Source: from}); err != nil {
		t.Fatalf("restore: %v %+v", err, rep)
	}
	u, ok, err := s.User(ctx, "anna")
	if err != nil || !ok || !u.RefusedName(UserNamesEmail) {
		t.Errorf("anna after the restore: %v %v %+v", ok, err, u)
	}
}
