// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

// The rule of a login name, in one place (AP Apartments v1.6, Block 14,
// D21-A, D23-A): the characters and the length of every name, and the
// setting auth.user_names, which may ask for an e-mail address besides.
// The setting is read where a name is made, never at a sign-in: a name
// that exists stays as it is. The page's copy of the characters and the
// length (ui/src/shared/username.tsx) is tested against this one.

import (
	"context"
	"errors"
	"fmt"
	"net"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// MaxUserName is the most characters of a login name: an e-mail address's
// length (RFC 3696, erratum 1690).
const MaxUserName = 254

// UserNameSigns are the characters of a login name that are neither a
// letter a to z nor a digit; a name begins with none of them.
const UserNameSigns = "._@+'-"

// userName is a login name: lower case, 1 to MaxUserName of letters,
// digits and UserNameSigns, starting with a letter or digit.
var userName = regexp.MustCompile(`^[a-z0-9][a-z0-9` + regexp.QuoteMeta(UserNameSigns) + `]{0,` + strconv.Itoa(MaxUserName-1) + `}$`)

// UserNamesKey says which form a new login name must have: UserNamesAny
// (the default), UserNamesEmail or UserNamesEmailMX.
const UserNamesKey = "auth.user_names"

// The values of UserNamesKey.
const (
	UserNamesAny     = "any"
	UserNamesEmail   = "email"    // an e-mail address
	UserNamesEmailMX = "email_mx" // an e-mail address whose domain takes mail
)

// UserNamesValues are the values of UserNamesKey.
var UserNamesValues = []string{UserNamesAny, UserNamesEmail, UserNamesEmailMX}

// Errors of the rule of auth.user_names.
var (
	ErrNameNotEmail   = errors.New("store: the name is no e-mail address")
	ErrNameNoMail     = errors.New("store: the name's domain takes no mail")
	ErrNameUnanswered = errors.New("store: the name's domain could not be looked up")
)

// mailDomain is the domain of an e-mail address as a name has it: labels
// of letters, digits and inner hyphens with a dot between them, the last
// beginning with a letter, so that an IP address is none. An
// international domain is in its punycode form (xn--).
var mailDomain = regexp.MustCompile(`^(?:[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?\.)+[a-z](?:[a-z0-9-]{0,61}[a-z0-9])?$`)

// EmailName reports whether name, as NormalName gives it, is a login name
// that is an e-mail address: one @, and a domain with a dot.
func EmailName(name string) bool {
	_, domain, ok := strings.Cut(name, "@")
	return ok && userName.MatchString(name) && mailDomain.MatchString(domain)
}

// NameRefused reports whether the form of name is one the value level of
// auth.user_names refuses; nothing is looked up.
func NameRefused(level, name string) bool { return level != UserNamesAny && !EmailName(name) }

// RefusedName reports whether level, auth.user_names as it is, would
// refuse u's name were it made now: the form alone, nothing looked up. An
// integration's users and the bootstrap owner are exempt.
func (u User) RefusedName(level string) bool {
	if u.IntegrationID != 0 || u.Name == BootstrapUser && u.Role == RoleOwner {
		return false
	}
	return NameRefused(level, u.Name)
}

// UserNames is the setting auth.user_names. A value the store does not
// know counts as email, which refuses more than any.
func (s *Store) UserNames(ctx context.Context) (string, error) {
	v, err := s.SettingString(ctx, UserNamesKey)
	switch {
	case err != nil:
		return "", err
	case v == "" || v == UserNamesAny:
		return UserNamesAny, nil
	case v == UserNamesEmailMX:
		return UserNamesEmailMX, nil
	}
	return UserNamesEmail, nil
}

// CheckNewName holds name, which is to be made, to the form that
// auth.user_names asks: ErrBadName for no login name at all,
// ErrNameNotEmail where an address is asked and name is none. It returns
// the setting's value, for LookupNameDomain.
func (s *Store) CheckNewName(ctx context.Context, name string) (string, error) {
	name = NormalName(name)
	if !userName.MatchString(name) {
		return "", fmt.Errorf("%w: %q", ErrBadName, name)
	}
	level, err := s.UserNames(ctx)
	if err != nil {
		return "", err
	}
	if NameRefused(level, name) {
		return "", fmt.Errorf("%w: %q", ErrNameNotEmail, name)
	}
	return level, nil
}

// MailResolver asks DNS where a domain takes mail; *net.Resolver is one.
type MailResolver interface {
	LookupMX(ctx context.Context, name string) ([]*net.MX, error)
	LookupIPAddr(ctx context.Context, host string) ([]net.IPAddr, error)
}

// MailLookupTimeout is how long DNS has to answer for one name.
const MailLookupTimeout = 3 * time.Second

// LookupNameDomain looks up, where level asks it (email_mx), whether the
// domain of name, which CheckNewName took, takes mail: an MX record, else
// an address (RFC 5321, 5.1). ErrNameNoMail for a domain that says it
// takes none (a null MX, RFC 7505) or has neither, ErrNameUnanswered where
// DNS does not answer within MailLookupTimeout, also of a resolver that
// ignores its context (Go's on Windows), which goes on by itself. ended,
// where not nil, is called once, when the resolver has really returned,
// which may be after LookupNameDomain has. It holds no lock and no
// connection of the store: the caller calls it outside its own.
func LookupNameDomain(ctx context.Context, r MailResolver, level, name string, ended func()) error {
	if ended == nil {
		ended = func() {}
	}
	if level != UserNamesEmailMX {
		ended()
		return nil
	}
	_, domain, _ := strings.Cut(NormalName(name), "@")
	look, cancel := context.WithTimeout(ctx, MailLookupTimeout)
	defer cancel()
	answer := make(chan error, 1)
	go func() {
		err := lookupMailDomain(look, r, domain)
		ended()
		answer <- err
	}()
	var err error
	select {
	case err = <-answer:
	case <-look.Done():
		err = fmt.Errorf("%w: %s: %w", ErrNameUnanswered, domain, look.Err())
	}
	if gone := ctx.Err(); gone != nil && errors.Is(err, ErrNameUnanswered) {
		return gone // the caller went away, not DNS
	}
	return err
}

// lookupMailDomain is LookupNameDomain's asking of r, under look.
func lookupMailDomain(look context.Context, r MailResolver, domain string) error {
	// Rooted, so that no search domain of the box is tried after it.
	host := domain + "."
	absent := func(err error) bool {
		var d *net.DNSError
		return errors.As(err, &d) && d.IsNotFound
	}
	unanswered := func(err error) error {
		return fmt.Errorf("%w: %s: %w", ErrNameUnanswered, domain, err)
	}
	mxs, err := r.LookupMX(look, host)
	if len(mxs) > 0 {
		if len(mxs) == 1 && mxs[0].Host == "." {
			return fmt.Errorf("%w: %s", ErrNameNoMail, domain)
		}
		return nil
	}
	if err != nil && !absent(err) {
		return unanswered(err)
	}
	if late := look.Err(); late != nil {
		return unanswered(late)
	}
	addrs, err := r.LookupIPAddr(look, host)
	switch {
	case len(addrs) > 0:
		return nil
	case err == nil || absent(err):
		return fmt.Errorf("%w: %s", ErrNameNoMail, domain)
	}
	return unanswered(err)
}
