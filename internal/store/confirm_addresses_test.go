// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

import (
	"context"
	"database/sql"
	"slices"
	"testing"
	"time"
)

// confirmBox holds one user in each state an address can be in.
type confirmBox struct {
	s     *Store
	users map[string]User
}

func newConfirmBox(t *testing.T) confirmBox {
	t.Helper()
	ctx := context.Background()
	b := confirmBox{s: open(t, t.TempDir()), users: map[string]User{}}
	s := b.s
	for _, name := range []string{"ann", "bob", "carol", "dan", "eve", "fay", "gil"} {
		b.users[name] = emailUser(t, s, name)
	}
	id := func(name string) int64 { return b.users[name].ID }
	set := func(name, address string, by int64) {
		t.Helper()
		if _, err := s.SetEmail(ctx, id(name), address, s.Now(), by); err != nil {
			t.Fatal(err)
		}
	}
	// ann: verified
	verified(t, s, id("ann"), "ann@example.org")
	// bob: verified, and another waits
	verified(t, s, id("bob"), "bob@example.org")
	set("bob", "bob2@example.org", id("bob"))
	// carol: verified, and the address before runs
	verified(t, s, id("carol"), "carol@example.org")
	verified(t, s, id("carol"), "carol2@example.org")
	// dan: waits only
	set("dan", "dan@example.org", id("dan"))
	// eve: removed, with a verified address until then
	verified(t, s, id("eve"), "eve@example.org")
	if err := s.DeleteUser(ctx, "eve", 0); err != nil {
		t.Fatal(err)
	}
	// fay: a provider's; gil: a provider's, which gil then typed again
	for _, name := range []string{"fay", "gil"} {
		if took, err := s.ProviderEmail(ctx, id(name), mailIdentityOf(t, s, id(name)), name+"@example.org", s.Now()); err != nil || !took {
			t.Fatal(name, took, err)
		}
	}
	set("gil", "gil@example.org", id("gil"))
	return b
}

func (b confirmBox) email(t *testing.T, name string) UserEmail {
	t.Helper()
	var e UserEmail
	e, err := scanEmail(b.s.db.QueryRow(`SELECT `+emailColumns+` FROM users WHERE id = ?`, b.users[name].ID))
	if err != nil {
		t.Fatal(err)
	}
	return e
}

// Every verified address is set back to one that waits, in one step that
// writes its time and a count; it becomes the address before too, unless an
// older one still lasts (Mail.D49-A), an address that waited already stays,
// and what rests on a verified address goes, but the security notices to the
// address before.
func TestConfirmAddressesAgain(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	b := newConfirmBox(t)
	s := b.s
	ann, carol := b.users["ann"].ID, b.users["carol"].ID
	for _, kind := range []string{LinkReset, LinkRelease} {
		linkOf(t, s, kind, carol)
	}
	linkOf(t, s, LinkReset, ann)
	linkOf(t, s, LinkVerify, b.users["bob"].ID)
	toVerified, toOld := mailTo(t, s, carol, "carol2@example.org"), mailTo(t, s, carol, "carol@example.org")
	toAnn := mailTo(t, s, ann, "ann@example.org")
	before := b.email(t, "carol")
	var changed, version string
	if err := s.db.QueryRow(`SELECT updated_at || updated_by, version FROM users WHERE id = ?`, ann).Scan(&changed, &version); err != nil {
		t.Fatal(err)
	}

	plan, err := s.ConfirmAddressesPlan(ctx)
	if err != nil || plan.Addresses != 5 || plan.Waiting != 1 {
		t.Fatalf("plan: %+v %v", plan, err)
	}
	if e := b.email(t, "ann"); e.Verified() != "ann@example.org" || latchText(t, s, AddressesInvalidatedKey) != "" {
		t.Fatalf("the plan changed something: %+v", e)
	}
	var recorded Invalidation
	done, err := s.ConfirmAddressesAgain(ctx, func(r Invalidation) (AuditEntry, []Event) {
		recorded = r
		return AuditEntry{Remote: RemoteCLI, Action: "auth.confirm_addresses", Target: "server", Result: ResultOK}, nil
	})
	if err != nil || done.Step != StepAddresses || done.Addresses != 5 || done.Waiting != 1 || recorded.Addresses != 5 {
		t.Fatalf("done: %+v %+v %v", done, recorded, err)
	}
	if latchText(t, s, AddressesInvalidatedKey) == "" {
		t.Error("no time written")
	}

	for name, pending := range map[string]string{"ann": "ann@example.org", "bob": "bob2@example.org", "carol": "carol2@example.org",
		"dan": "dan@example.org", "eve": "", "fay": "fay@example.org", "gil": "gil@example.org"} {
		e := b.email(t, name)
		if e.Email != "" || e.Verified() != "" || !e.VerifiedAt.IsZero() || e.Pending != pending || e.Identity != 0 || e.InEffect(s.Now()) != "" {
			t.Errorf("%s: %+v", name, e)
		}
		if e.Removed != (name == "gil") {
			t.Errorf("%s: removed %v", name, e.Removed)
		}
	}
	for _, name := range []string{"ann", "fay", "gil"} {
		e := b.email(t, name)
		at := name + "@example.org"
		if e.Old != at || !e.OldOpen() || e.ReleaseDue || !e.WaitsAsBefore(s.Now()) ||
			!slices.Equal(e.Receives(s.Now()), []string{at}) || e.Owns(at) {
			t.Errorf("%s: the verified one waits and is the one before: %+v", name, e)
		}
	}
	if e := b.email(t, "dan"); e.Old != "" {
		t.Errorf("never verified: %+v", e)
	}
	bob := b.email(t, "bob")
	if bob.Old != "bob@example.org" || !bob.OldOpen() || bob.ReleaseDue ||
		!slices.Equal(bob.Receives(s.Now()), []string{"bob@example.org"}) {
		t.Errorf("the verified one beside a waiting one: %+v", bob)
	}
	after := b.email(t, "carol")
	if after.Old != "carol@example.org" || !after.OldUntil.Equal(before.OldUntil) || !after.ChangedAt.Equal(before.ChangedAt) || after.ReleaseDue != before.ReleaseDue {
		t.Errorf("the address before: %+v, was %+v", after, before)
	}
	if got := after.Receives(s.Now()); !slices.Equal(got, []string{"carol@example.org"}) {
		t.Errorf("notices go to %v", got)
	}
	if got := linkKindsOf(t, s, carol); got != LinkRelease {
		t.Errorf("carol's links: %q", got)
	}
	if got := linkKindsOf(t, s, ann) + "/" + linkKindsOf(t, s, b.users["bob"].ID); got != "/"+LinkVerify {
		t.Errorf("links: %q", got)
	}
	states := map[int64]string{}
	mails, err := s.OutboxMails(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range mails {
		states[m.ID] = m.State
	}
	if states[toVerified] != MailCancelled || states[toOld] != MailQueued || states[toAnn] != MailQueued {
		t.Errorf("mails: %v", states)
	}
	var changed2, version2 string
	if err := s.db.QueryRow(`SELECT updated_at || updated_by, version FROM users WHERE id = ?`, ann).Scan(&changed2, &version2); err != nil {
		t.Fatal(err)
	}
	if changed2 != changed || version2 == version {
		t.Errorf("updated %q -> %q, version %s -> %s", changed, changed2, version, version2)
	}

	// again: nothing is verified, and the time goes forward
	at := latchText(t, s, AddressesInvalidatedKey)
	if done, err := s.ConfirmAddressesAgain(ctx); err != nil || done.Addresses != 0 {
		t.Fatalf("again: %+v %v", done, err)
	}
	if latchText(t, s, AddressesInvalidatedKey) <= at {
		t.Errorf("the time: %s, was %s", latchText(t, s, AddressesInvalidatedKey), at)
	}
}

// The address typed over the provider's waits for the link alone also after
// it is set again, by its user or another; another address set ends that, and
// a removal still holds against the provider until an address is set.
func TestConfirmAddressesAgainKeepsTheMark(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	b := newConfirmBox(t)
	s := b.s
	gil, fay := b.users["gil"].ID, b.users["fay"].ID
	identity := mailIdentityOf(t, s, gil)
	if _, err := s.ConfirmAddressesAgain(ctx); err != nil {
		t.Fatal(err)
	}
	set := func(id int64, address string, by int64) {
		t.Helper()
		if _, err := s.SetEmail(ctx, id, address, s.Now(), by); err != nil {
			t.Fatal(err)
		}
	}
	take := func(id, identity int64, address string) bool {
		t.Helper()
		took, err := s.ProviderEmail(ctx, id, identity, address, s.Now())
		if err != nil {
			t.Fatal(err)
		}
		return took
	}
	for what, by := range map[string]int64{"its user": gil, "another": b.users["ann"].ID} {
		set(gil, "GIL@example.org", by)
		if e := b.email(t, "gil"); !e.Removed || take(gil, identity, "gil@example.org") {
			t.Errorf("set again by %s: %+v", what, e)
		}
	}
	set(gil, "other@example.org", gil)
	if e := b.email(t, "gil"); e.Removed || e.Pending != "other@example.org" {
		t.Errorf("another address: %+v", e)
	}
	if !take(gil, identity, "other@example.org") {
		t.Error("the other address is not the provider's to confirm")
	}

	// a removal (D29-A)
	identity = mailIdentityOf(t, s, fay)
	set(fay, "", fay)
	set(fay, "", fay)
	if e := b.email(t, "fay"); !e.Removed || take(fay, identity, "fay@example.org") {
		t.Errorf("removed: %+v", e)
	}
	set(fay, "fay@example.org", fay)
	if e := b.email(t, "fay"); e.Removed || !take(fay, identity, "fay@example.org") {
		t.Errorf("set after the removal: %+v", e)
	}
}

// A reset mail and a request to a manager that wait are cancelled by the
// step, a waiting address beside the verified one or not; a security notice
// stays where the address receives as the one before.
func TestConfirmAddressesAgainWaitingMails(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	b := newConfirmBox(t)
	s := b.s
	queue := func(name, kind string, class MailClass) int64 {
		t.Helper()
		now := s.Now()
		if _, err := s.NewMail(ctx, OutboxMail{MessageID: "<" + name + kind + "@example.org>", Kind: kind, Class: class,
			Recipient: name + "@example.org", UserID: b.users[name].ID, GiveUp: now.Add(time.Hour), NextTry: now, Created: now},
			"body", now, func([]OutboxMail) error { return nil }); err != nil {
			t.Fatal(err)
		}
		var id int64
		if err := s.db.QueryRow(`SELECT max(id) FROM mail_outbox`).Scan(&id); err != nil {
			t.Fatal(err)
		}
		return id
	}
	want := map[int64]string{
		queue("ann", KindResetMail, MailReset): MailCancelled,
		queue("bob", KindResetMail, MailReset): MailCancelled,
		queue("ann", "factor_ask", MailAsk):    MailCancelled,
		queue("bob", "factor_ask", MailAsk):    MailCancelled,
		queue("ann", "notice", MailNotice):     MailQueued,
		queue("bob", "notice", MailNotice):     MailQueued,
	}
	if _, err := s.ConfirmAddressesAgain(ctx); err != nil {
		t.Fatal(err)
	}
	mails, err := s.OutboxMails(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range mails {
		if m.State != want[m.ID] {
			t.Errorf("%s to %s: %s, want %s", m.Kind, m.Recipient, m.State, want[m.ID])
		}
	}
}

// Beside a waiting address the verified one gets no place where an older
// address before still lasts, which keeps its own and its days (D28-D).
func TestConfirmAddressesAgainKeepsTheOldest(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	b := newConfirmBox(t)
	s := b.s
	carol := b.users["carol"].ID
	if _, err := s.SetEmail(ctx, carol, "carol3@example.org", s.Now(), carol); err != nil {
		t.Fatal(err)
	}
	before := b.email(t, "carol")
	if _, err := s.ConfirmAddressesAgain(ctx); err != nil {
		t.Fatal(err)
	}
	e := b.email(t, "carol")
	if e.Old != "carol@example.org" || !e.OldUntil.Equal(before.OldUntil) || e.Pending != "carol3@example.org" || e.Verified() != "" {
		t.Errorf("%+v, was %+v", e, before)
	}
}

// After the step a provider confirms the address at its next sign-in, one
// its user typed over the provider's waits for the link alone, and the link
// confirms either.
func TestConfirmAddressesAgainThenConfirmed(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	b := newConfirmBox(t)
	s := b.s
	if _, err := s.ConfirmAddressesAgain(ctx); err != nil {
		t.Fatal(err)
	}
	take := func(name string) bool {
		t.Helper()
		took, err := s.ProviderEmail(ctx, b.users[name].ID, mailIdentityOf(t, s, b.users[name].ID), name+"@example.org", s.Now())
		if err != nil {
			t.Fatal(err)
		}
		return took
	}
	if !take("fay") || b.email(t, "fay").Verified() != "fay@example.org" {
		t.Errorf("the provider's: %+v", b.email(t, "fay"))
	}
	// the same address confirmed ends its entry as the one before
	if !take("ann") || b.email(t, "ann").Verified() != "ann@example.org" || b.email(t, "ann").Old != "" || b.email(t, "ann").ReleaseDue {
		t.Errorf("a typed one the provider names: %+v", b.email(t, "ann"))
	}
	if take("gil") || b.email(t, "gil").Verified() != "" {
		t.Errorf("typed over the provider's: %+v", b.email(t, "gil"))
	}
	verified(t, s, b.users["gil"].ID, "gil@example.org")
	if e := b.email(t, "gil"); e.Verified() != "gil@example.org" || e.Removed || e.Pending != "" {
		t.Errorf("by the link: %+v", e)
	}
}

// The mails an address got today do not count against the share of an
// unverified one once a restore brings it back as one to be confirmed, so
// that its verification mail goes.
func TestRestoreBeforeConfirmAddressesCountsAnew(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := open(t, t.TempDir())
	ann := emailUser(t, s, "ann")
	const address = "ann@example.org"
	verifyBy(t, s, ann.ID, address, s.Now().Add(-time.Hour))
	before := backupDir(t, s)
	sent := s.Now().Add(-30 * time.Minute)
	queue := func(admit func([]OutboxMail) error) {
		t.Helper()
		if _, err := s.NewMail(ctx, OutboxMail{MessageID: "<a@example.org>", Kind: "notice", Recipient: address, UserID: ann.ID,
			GiveUp: sent.Add(2 * time.Hour), NextTry: sent, Created: sent}, "body", sent.Add(-time.Hour), admit); err != nil {
			t.Fatal(err)
		}
	}
	queue(func([]OutboxMail) error { return nil })
	var id int64
	if err := s.db.QueryRow(`SELECT max(id) FROM mail_outbox`).Scan(&id); err != nil {
		t.Fatal(err)
	}
	if err := s.MailDelivered(ctx, id, sent); err != nil {
		t.Fatal(err)
	}
	// the address removed, so that the step itself sets nothing of ann's back
	if _, err := s.SetEmail(ctx, ann.ID, "", s.Now(), ann.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ConfirmAddressesAgain(ctx); err != nil {
		t.Fatal(err)
	}
	restoreScopes(t, s, before, ScopeUsers)
	if e := emailNow(t, s, ann.ID); e.Verified() != "" || e.Pending != address {
		t.Fatalf("restored: %+v", e)
	}
	seen := 0
	queue(func(rows []OutboxMail) error {
		for _, m := range rows {
			if m.State == MailSent && s.SentTo(m, address) {
				seen++
				if !m.Reset {
					t.Errorf("a mail from before still counts: %+v", m)
				}
			}
		}
		return nil
	})
	if seen != 1 {
		t.Errorf("%d mails sent to the address seen", seen)
	}
}

// A backup of before the step brings each verified address back as one to be
// confirmed; one of after brings it as it was. The time outlasts every
// scope, and a store that holds none takes the backup's.
func TestRestoreBeforeConfirmAddresses(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	b := newConfirmBox(t)
	s := b.s
	carol := b.email(t, "carol")
	before := backupDir(t, s)
	if rep := restoreUsers(t, s, before); rep.Invalidated != nil || b.email(t, "ann").Verified() == "" {
		t.Fatalf("a store that asked nobody: %+v", rep.Invalidated)
	}
	if _, err := s.ConfirmAddressesAgain(ctx); err != nil {
		t.Fatal(err)
	}
	at := latchText(t, s, AddressesInvalidatedKey)
	dry, err := s.Restore(ctx, RestoreSelection{Scopes: []string{ScopeUsers}, Source: before, TakeKey: true, DryRun: true})
	if err != nil || dry.Invalidated == nil || dry.Invalidated.Addresses == nil || dry.Invalidated.Passwords != nil {
		t.Fatalf("plan: %+v %v", dry.Invalidated, err)
	}
	for _, scope := range []string{ScopeSettings, ScopeIdentity, ScopeIntegrations, ScopeHistory, ScopeUsers} {
		restoreScopes(t, s, before, scope)
		if got := latchText(t, s, AddressesInvalidatedKey); got != at {
			t.Errorf("%s moved the time: %q, was %q", scope, got, at)
		}
	}
	for name, pending := range map[string]string{"ann": "ann@example.org", "bob": "bob2@example.org", "carol": "carol2@example.org", "fay": "fay@example.org"} {
		if e := b.email(t, name); e.Verified() != "" || e.Pending != pending {
			t.Errorf("%s: %+v", name, e)
		}
	}
	// restored, the one that was confirmed receives the notices (Mail.D49-A)
	for _, name := range []string{"ann", "bob"} {
		e, at := b.email(t, name), name+"@example.org"
		if !slices.Equal(e.Receives(s.Now()), []string{at}) || e.Owns(at) || e.ReleaseDue || !e.OldOpen() {
			t.Errorf("%s: %+v", name, e)
		}
	}
	// an older address before that still lasted keeps its days
	if e := b.email(t, "carol"); e.Old != "carol@example.org" || e.OldOpen() || !e.OldUntil.Equal(carol.OldUntil) {
		t.Errorf("the address before: %+v", e)
	}

	// confirmed since, then a backup of after: it stays confirmed
	verified(t, s, b.users["ann"].ID, "ann@example.org")
	after := backupDir(t, s)
	if rep := restoreUsers(t, s, after); rep.Invalidated != nil || b.email(t, "ann").Verified() != "ann@example.org" {
		t.Errorf("from after: %+v %+v", rep.Invalidated, b.email(t, "ann"))
	}

	// a store that holds no time takes the backup's, and holds to it then
	fresh := open(t, t.TempDir())
	restoreScopes(t, fresh, after, ScopeUsers)
	if got := latchText(t, fresh, AddressesInvalidatedKey); got != at {
		t.Errorf("adopted %q, want %q", got, at)
	}
	fresh = reopen(t, fresh, after)
	rep := restoreScopes(t, fresh, before, ScopeUsers)
	if rep.Invalidated == nil || rep.Invalidated.Addresses == nil || !rep.Invalidated.Addresses.Before(time.Now().Add(time.Hour)) {
		t.Errorf("then an older one: %+v", rep.Invalidated)
	}
}

// confirmAt confirms the address that waits of the user, as its link does, at
// the given time.
func (b confirmBox) confirmAt(t *testing.T, name, address string, at time.Time) {
	t.Helper()
	ctx := context.Background()
	tx, err := b.s.db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	if err := b.s.VerifyEmail(ctx, tx, MailLink{Kind: LinkVerify, UserID: b.users[name].ID, Address: address}, at); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
}

// The address set back stays the one before until the account confirms
// another or removes the address, however long that takes, and has its seven
// days from then (Mail.D50-A).
func TestConfirmAddressesAgainNoEndWhileItWaits(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	const day = 24 * time.Hour
	const old, other, third = "ann@example.org", "new@example.org", "third@example.org"
	for what, c := range map[string]func(t *testing.T, b confirmBox, set func(string, time.Time), at func(int) time.Time) (changed time.Time){
		"another confirmed on day 8": func(t *testing.T, b confirmBox, set func(string, time.Time), at func(int) time.Time) time.Time {
			set(other, at(0))
			b.confirmAt(t, "ann", other, at(8))
			return at(8)
		},
		"another typed on day 8": func(t *testing.T, b confirmBox, set func(string, time.Time), at func(int) time.Time) time.Time {
			set(other, at(8))
			b.confirmAt(t, "ann", other, at(9))
			return at(9)
		},
		"another replaced by a third": func(t *testing.T, b confirmBox, set func(string, time.Time), at func(int) time.Time) time.Time {
			set(other, at(1))
			set(third, at(10))
			b.confirmAt(t, "ann", third, at(20))
			return at(20)
		},
		"removed on day 9": func(t *testing.T, b confirmBox, set func(string, time.Time), at func(int) time.Time) time.Time {
			set("", at(9))
			return at(9)
		},
		"another dropped on day 9": func(t *testing.T, b confirmBox, set func(string, time.Time), at func(int) time.Time) time.Time {
			set(other, at(8))
			if _, err := b.s.DropPendingEmail(ctx, b.users["ann"].ID, other, at(9), b.users["ann"].ID, nil); err != nil {
				t.Fatal(err)
			}
			return at(9)
		},
	} {
		t.Run(what, func(t *testing.T) {
			t.Parallel()
			b := newConfirmBox(t)
			s := b.s
			ann := b.users["ann"].ID
			if _, err := s.ConfirmAddressesAgain(ctx); err != nil {
				t.Fatal(err)
			}
			start := s.Now()
			at := func(days int) time.Time { return start.Add(time.Duration(days) * day) }
			stands := func(days int) {
				t.Helper()
				if err := s.PruneEmailOld(ctx, at(days)); err != nil {
					t.Fatal(err)
				}
				if e := b.email(t, "ann"); !e.OldOpen() || !e.Receiving(old, at(days)) || e.Owns(old) || e.ReleaseDue {
					t.Errorf("day %d: %+v", days, e)
				}
			}
			stands(30)
			set := func(address string, when time.Time) {
				t.Helper()
				if _, err := s.SetEmail(ctx, ann, address, when, ann); err != nil {
					t.Fatal(err)
				}
				if address != "" {
					stands(30) // typing another starts no days
				}
			}
			changed := c(t, b, set, at)
			e := b.email(t, "ann")
			if e.Old != old || e.OldUntil.Sub(changed.Add(7*day)).Abs() > time.Second || !e.ReleaseDue {
				t.Fatalf("%+v, changed %v", e, changed)
			}
			if err := s.PruneEmailOld(ctx, changed.Add(7*day+time.Minute)); err != nil {
				t.Fatal(err)
			}
			if e := b.email(t, "ann"); e.Old != "" {
				t.Errorf("after its days: %+v", e)
			}
		})
	}
}

// No link that drops the address before is due while the set-back one waits.
// One mailed at a removal, the address then typed again, drops the entry: the
// address still waits and can be confirmed, and gets no notices meanwhile.
func TestConfirmAddressesAgainThenReleased(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	b := newConfirmBox(t)
	s := b.s
	ann := b.users["ann"].ID
	const address = "ann@example.org"
	if _, err := s.ConfirmAddressesAgain(ctx); err != nil {
		t.Fatal(err)
	}
	due, err := s.ReleaseDue(ctx)
	if _, ok := due[ann]; err != nil || ok {
		t.Fatalf("due at the step: %v %v", due, err)
	}
	for _, to := range []string{"", address} {
		if _, err := s.SetEmail(ctx, ann, to, s.Now(), ann); err != nil {
			t.Fatal(err)
		}
		if to != "" {
			continue
		}
		now := s.Now()
		if err := s.NewMailLink(ctx, LinkHash("a release of a test"), LinkRelease, ann, address, now.Add(time.Hour), now); err != nil {
			t.Fatal(err)
		}
	}
	now := s.Now()
	if _, ok, err := s.RedeemMailLink(ctx, LinkHash("a release of a test"), LinkRelease, now, func(tx *sql.Tx, l MailLink) error {
		return s.ReleaseOldAddress(ctx, tx, l, now)
	}); err != nil || !ok {
		t.Fatal(ok, err)
	}
	if e := b.email(t, "ann"); e.Old != "" || e.Pending != address || e.Verified() != "" || len(e.Receives(now)) != 0 {
		t.Errorf("released: %+v", e)
	}
	b.confirmAt(t, "ann", address, s.Now())
	if e := b.email(t, "ann"); e.Verified() != address || e.Old != "" {
		t.Errorf("confirmed: %+v", e)
	}
}

// A manager's write of another address for the account, 8 days after, and its
// drop again leave the entry with no end as it was: only the account's own
// confirmation or removal starts the days.
func TestConfirmAddressesAgainOpenEntryStays(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	b := newConfirmBox(t)
	s := b.s
	const old, other = "ann@example.org", "new@example.org"
	ann, manager := b.users["ann"].ID, b.users["bob"].ID
	if _, err := s.ConfirmAddressesAgain(ctx); err != nil {
		t.Fatal(err)
	}
	later := s.Now().Add(8 * 24 * time.Hour)
	open := func(what, pending string) {
		t.Helper()
		if e := b.email(t, "ann"); e.Old != old || !e.OldOpen() || e.Pending != pending || e.ReleaseDue || !e.Receiving(old, later) {
			t.Errorf("%s: %+v", what, e)
		}
	}
	if _, err := s.SetEmail(ctx, ann, other, later, manager); err != nil {
		t.Fatal(err)
	}
	open("a manager's other address", other)
	if _, err := s.DropPendingEmail(ctx, ann, other, later, manager, nil); err != nil {
		t.Fatal(err)
	}
	if e := b.email(t, "ann"); e.Pending != "" {
		t.Errorf("the other one waits still: %+v", e)
	}
}

// The prune takes nothing from a store whose only address before has no end.
func TestPruneOverAnOpenEntryAlone(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := open(t, t.TempDir())
	ann := annUser(t, s)
	verified(t, s, ann.ID, "ann@example.org")
	if _, err := s.ConfirmAddressesAgain(ctx); err != nil {
		t.Fatal(err)
	}
	if err := s.PruneEmailOld(ctx, s.Now().Add(10*365*24*time.Hour)); err != nil {
		t.Fatal(err)
	}
	if e := addressNow(t, s, ann.ID); e.Old != "ann@example.org" || !e.OldOpen() {
		t.Errorf("%+v", e)
	}
}

// A backup made after the step brings its entry with no end into another
// store, and it has none there either.
func TestRestoreBringsAnOpenEntry(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	b := newConfirmBox(t)
	if _, err := b.s.ConfirmAddressesAgain(ctx); err != nil {
		t.Fatal(err)
	}
	from := backupDir(t, b.s)
	fresh := open(t, t.TempDir())
	restoreScopes(t, fresh, from, ScopeUsers)
	if err := fresh.PruneEmailOld(ctx, fresh.Now().Add(30*24*time.Hour)); err != nil {
		t.Fatal(err)
	}
	u, ok, err := fresh.User(ctx, "ann")
	if err != nil || !ok {
		t.Fatal(ok, err)
	}
	if e := addressNow(t, fresh, u.ID); e.Old != "ann@example.org" || !e.OldOpen() || e.Verified() != "" {
		t.Errorf("%+v", e)
	}
}

// Untying the provider that confirmed an address set back takes the entry's
// tie alone, as of one with days: the entry stays, with no end.
func TestUntieOfAProviderWithAnOpenEntry(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	b := newConfirmBox(t)
	s := b.s
	fay := b.users["fay"].ID
	identity := mailIdentityOf(t, s, fay)
	if _, err := s.ConfirmAddressesAgain(ctx); err != nil {
		t.Fatal(err)
	}
	if e := b.email(t, "fay"); e.Old != "fay@example.org" || !e.OldOpen() || e.OldIdentity != identity {
		t.Fatalf("before: %+v", e)
	}
	if err := s.DeleteIdentity(ctx, fay, identity); err != nil {
		t.Fatal(err)
	}
	if e := b.email(t, "fay"); e.Old != "fay@example.org" || !e.OldOpen() || e.OldIdentity != 0 || e.ReleaseDue {
		t.Errorf("after: %+v", e)
	}
}
