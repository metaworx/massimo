// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// Notifications (docs/api-v1.md, "Notifications"): the rules of
// internal/notify run over the Cubes' events for every user who has a
// push subscription, with the user's notify preference; a browser or an
// app subscribes under /api/v1/me/push with the server's VAPID key from
// GET /api/v1/push/vapid. What a rule decides is logged, sent on the
// user's own event streams, and delivered by internal/push: by Web Push
// to the user's subscriptions, and to the deliverers an embedding app
// gives.

import (
	"context"
	"crypto/ecdh"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"go.metaworx.ch/massimo/internal/notify"
	"go.metaworx.ch/massimo/internal/protocol/cube"
	"go.metaworx.ch/massimo/internal/push"
	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/view"
)

// The limits of a subscription's fields.
const (
	maxEndpoint  = 2048
	maxPushLabel = 100
)

// vapidSetting is the VAPID key pair in the store's settings: the P-256
// private scalar and the uncompressed public point, base64url.
type vapidSetting struct {
	Private   string    `json:"private"`
	Public    string    `json:"public"`
	CreatedAt time.Time `json:"created_at"`
}

// vapidKey returns the server's VAPID key pair, made and kept sealed at
// its first use (AP SealedSecrets v1.0, Block 2). One that no longer
// opens, opaque.key lost, is made anew: the page subscribes again for
// the new key at its next visit (D36-A).
func (s *Server) vapidKey(ctx context.Context, st *store.Store) (*ecdsa.PrivateKey, []byte, error) {
	s.vapidMu.Lock()
	defer s.vapidMu.Unlock()
	raw, ok, err := st.SecretSetting(ctx, store.VAPIDKey)
	if errors.Is(err, store.ErrSecretLost) {
		s.log.Warn("api: the VAPID key does not open; a new one is made, and the browsers subscribe again", "setting", store.VAPIDKey)
		ok, err = false, nil
	}
	if err != nil {
		return nil, nil, err
	}
	if ok {
		var v vapidSetting
		if err := json.Unmarshal(raw, &v); err != nil {
			return nil, nil, fmt.Errorf("%s: %w", store.VAPIDKey, err)
		}
		d, err := base64.RawURLEncoding.DecodeString(v.Private)
		if err != nil {
			return nil, nil, fmt.Errorf("%s: %w", store.VAPIDKey, err)
		}
		key, err := ecdsa.ParseRawPrivateKey(elliptic.P256(), d)
		if err != nil {
			return nil, nil, fmt.Errorf("%s: %w", store.VAPIDKey, err)
		}
		pub, err := key.PublicKey.Bytes()
		return key, pub, err
	}
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, nil, err
	}
	d, err := key.Bytes()
	if err != nil {
		return nil, nil, err
	}
	pub, err := key.PublicKey.Bytes()
	if err != nil {
		return nil, nil, err
	}
	v := vapidSetting{Private: base64.RawURLEncoding.EncodeToString(d), Public: base64.RawURLEncoding.EncodeToString(pub), CreatedAt: time.Now().UTC()}
	if err := st.SetSecretSetting(ctx, store.VAPIDKey, v); err != nil {
		return nil, nil, err
	}
	s.log.Info("VAPID key created", "setting", store.VAPIDKey)
	return key, pub, nil
}

// parseVAPID is the key pair of a kept VAPID key.
func parseVAPID(raw []byte) (*ecdsa.PrivateKey, error) {
	var v vapidSetting
	if err := json.Unmarshal(raw, &v); err != nil {
		return nil, err
	}
	d, err := base64.RawURLEncoding.DecodeString(v.Private)
	if err != nil {
		return nil, err
	}
	return ecdsa.ParseRawPrivateKey(elliptic.P256(), d)
}

// kindPushRenew is the notification of the one message a browser gets
// with the push key a new key retired (sendLastPush): its text alone says
// what to do, and a tap opens the page.
const kindPushRenew = "push_renew"

// lastPushFor bounds the sending of the last notifications, all of them.
const lastPushFor = 5 * time.Minute

// sendLastPush sends, once, to the subscriptions a new key took out
// (store.NewKey), one notification signed with the push key retired, so
// that a browser that does not open the page hears that it must (the
// owner's decision of 2026-12-16, D48-A). The key and the subscriptions
// leave the store before the first is sent (store.TakeRetiredPush): a send
// that fails or is stopped half-way is not made again, and nothing keeps
// the old key.
func (s *Server) sendLastPush(ctx context.Context) {
	st := s.opts.Store
	log := s.partLog("push", nil)
	retired, ok, err := st.TakeRetiredPush(ctx)
	if err != nil {
		log.Warn("push: the retired push key not taken; it is tried again at the next start", "error", err)
		return
	}
	if !ok {
		return
	}
	key, err := parseVAPID(retired.VAPID)
	if err != nil {
		log.Warn("push: the retired push key does not read; the browsers are not told", "error", err)
		return
	}
	ctx, cancel := context.WithTimeout(ctx, lastPushFor)
	defer cancel()
	n := notify.Notification{Kind: kindPushRenew, Time: time.Now().UTC()}
	payload, err := json.Marshal(n)
	if err != nil {
		log.Warn("push: the last notification not encoded", "error", err)
		return
	}
	sender := push.Sender{VAPID: push.VAPID{Key: key, Subject: "urn:uuid:" + st.NodeID()}, Client: s.opts.pushClient, Retry: s.opts.pushRetry}
	sent := 0
	for _, sub := range retired.Subscriptions {
		p256dh, err1 := base64.RawURLEncoding.DecodeString(sub.P256dh)
		auth, err2 := base64.RawURLEncoding.DecodeString(sub.Auth)
		if err1 != nil || err2 != nil {
			continue
		}
		if r := sender.Send(ctx, push.Subscription{Endpoint: sub.Endpoint, P256dh: p256dh, Auth: auth}, payload, push.MessageOf(n)); r.Err == nil {
			sent++
		}
	}
	log.Info("push: the browsers told that the push key is new", "sent", sent, "of", len(retired.Subscriptions))
}

// listPushRenewals handles GET /api/v1/me/push/renewals: the digests of
// the addresses of the caller's browsers that had a subscription before
// the push key changed, with their labels, so that the page subscribes
// such a browser again by itself; none through an integration.
func (s *Server) listPushRenewals(w http.ResponseWriter, r *http.Request) error {
	st, p, err := s.prefUser(r)
	if err != nil {
		return err
	}
	var list []store.PushRenewal
	if p.actsFor == nil {
		if list, err = st.PushRenewals(r.Context(), p.user.ID); err != nil {
			return fail(http.StatusInternalServerError, "%v", err)
		}
	}
	writeJSON(w, http.StatusOK, orEmpty(list))
	return nil
}

// getVAPID handles GET /api/v1/push/vapid: the public key a browser
// subscribes with (pushManager.subscribe's applicationServerKey).
func (s *Server) getVAPID(w http.ResponseWriter, r *http.Request) error {
	st, err := s.cubeStore()
	if err != nil {
		return err
	}
	_, pub, err := s.vapidKey(r.Context(), st)
	if err != nil {
		return fail(http.StatusInternalServerError, "%v", err)
	}
	writeJSON(w, http.StatusOK, map[string]string{"key": base64.RawURLEncoding.EncodeToString(pub)})
	return nil
}

// pushView is a subscription as the API shows it, without its keys.
type pushView struct {
	ID        int64      `json:"id"`
	Endpoint  string     `json:"endpoint"`
	Label     string     `json:"label"`
	CreatedAt time.Time  `json:"created_at"`
	LastOKAt  *time.Time `json:"last_ok_at,omitempty"`
	Failures  int        `json:"failures"`
	// Current says it was made with the caller's session or key.
	Current bool `json:"current"`
}

func viewPush(p store.PushSubscription, token int64) pushView {
	v := pushView{ID: p.ID, Endpoint: p.Endpoint, Label: p.Label, CreatedAt: p.CreatedAt, Failures: p.Failures, Current: p.TokenID == token}
	if !p.LastOKAt.IsZero() {
		v.LastOKAt = &p.LastOKAt
	}
	return v
}

// pushIdentity is the integration's user the subscriptions of a call are
// made through: the one a call through an integration acts for, 0 for
// every other caller. Such a call lists and removes only the
// subscriptions made through it, the user's own browsers' endpoints
// being none of the integration's (AP IntegrationLeftovers, D3-A).
func pushIdentity(p *principal) int64 {
	if p.actsFor != nil {
		return p.actsFor.ID
	}
	return 0
}

// listPush handles GET /api/v1/me/push: the caller's subscriptions, and
// through an integration for one of its users those made through it.
func (s *Server) listPush(w http.ResponseWriter, r *http.Request) error {
	st, p, err := s.prefUser(r)
	if err != nil {
		return err
	}
	list, err := st.PushSubscriptions(r.Context(), p.user.ID)
	if err != nil {
		return fail(http.StatusInternalServerError, "%v", err)
	}
	out := []pushView{}
	for _, sub := range list {
		if id := pushIdentity(p); id != 0 && sub.IdentityID != id {
			continue
		}
		// Through an integration every row left is its identity's, so
		// current, a row of the caller's key, is one of its identity too.
		out = append(out, viewPush(sub, p.token.ID))
	}
	writeJSON(w, http.StatusOK, out)
	return nil
}

// pushRequest is a browser's PushSubscription.toJSON() with a label.
type pushRequest struct {
	Endpoint string `json:"endpoint"`
	Keys     struct {
		P256dh string `json:"p256dh"`
		Auth   string `json:"auth"`
	} `json:"keys"`
	Label string `json:"label"`
	// Replaces is the id of the renewal this subscription takes the place
	// of (GET /api/v1/me/push/renewals), which then goes.
	Replaces string `json:"replaces"`
}

// decodeKey reads a subscriber's key, base64url with or without its
// padding, of n bytes.
func decodeKey(name, v string, n int) (string, error) {
	b, err := base64.RawURLEncoding.DecodeString(strings.TrimRight(v, "="))
	if err != nil || len(b) != n {
		return "", fail(http.StatusBadRequest, "keys.%s: want %d bytes, base64url", name, n)
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

// onP256 says whether b is an uncompressed point of P-256, as a
// subscriber's key for the message's encryption is (RFC 8291).
func onP256(b []byte) bool {
	_, err := ecdh.P256().NewPublicKey(b)
	return err == nil
}

// addPush handles POST /api/v1/me/push: a subscription for the caller,
// made with the caller's session or key, and through an integration for
// one of its users with that identity and the installation id; the same
// endpoint again updates its row.
func (s *Server) addPush(w http.ResponseWriter, r *http.Request) error {
	st, p, err := s.prefUser(r)
	if err != nil {
		return err
	}
	var req pushRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16<<10)).Decode(&req); err != nil {
		return fail(http.StatusBadRequest, "bad body: %v", err)
	}
	u, err := url.Parse(req.Endpoint)
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" || len(req.Endpoint) > maxEndpoint {
		return fail(http.StatusBadRequest, "endpoint: want the push service's http or https URL, at most %d characters", maxEndpoint)
	}
	p256dh, err := decodeKey("p256dh", req.Keys.P256dh, 65)
	if err != nil {
		return err
	}
	if b, _ := base64.RawURLEncoding.DecodeString(p256dh); !onP256(b) {
		return fail(http.StatusBadRequest, "keys.p256dh: want an uncompressed point of P-256")
	}
	auth, err := decodeKey("auth", req.Keys.Auth, 16)
	if err != nil {
		return err
	}
	label := strings.TrimSpace(req.Label)
	if label == "" {
		label = strings.TrimSpace(r.UserAgent())
	}
	for utf8.RuneCountInString(label) > maxPushLabel {
		_, size := utf8.DecodeLastRuneInString(label)
		label = label[:len(label)-size]
	}
	add := store.PushSubscription{UserID: p.user.ID, TokenID: p.token.ID, Endpoint: req.Endpoint, P256dh: p256dh, Auth: auth, Label: label}
	if p.actsFor != nil {
		// A call through an integration for one of its users: the row
		// names the identity and the installation, so that the end of the
		// link removes it (AP IntegrationLeftovers, Block 1), and so that
		// it is sent to only while a call of them would be let in (Block
		// 2, admitPush).
		add.IdentityID, add.InstanceID = p.actsFor.ID, p.instance
	}
	sub, created, err := st.AddPushSubscription(r.Context(), add)
	switch {
	case errors.Is(err, store.ErrPushLinkEnded):
		// The link ended after the call was let in: the call would no
		// longer be let in as the user it acted as.
		return refuse(http.StatusForbidden, codePushLinkEnded)
	case errors.Is(err, store.ErrTooManyPushSubscriptions):
		return refuse(http.StatusConflict, codePushSubscriptionsFull, store.MaxPushSubscriptionsPerUser)
	case err != nil:
		return fail(http.StatusInternalServerError, "%v", err)
	}
	auditTarget(r, "push:"+strconv.FormatInt(sub.ID, 10))
	if req.Replaces != "" && p.actsFor == nil {
		if err := st.RemovePushRenewal(r.Context(), p.user.ID, req.Replaces); err != nil {
			s.partLog("push", nil).Warn("push: the renewal not removed", "user", p.user.ID, "error", err)
		}
	}
	s.refreshNotify()
	status := http.StatusOK
	if created {
		status = http.StatusCreated
	}
	writeJSON(w, status, viewPush(sub, p.token.ID))
	return nil
}

// deletePush handles DELETE /api/v1/me/push/{id}: one of the caller's
// subscriptions removed, through an integration for one of its users one
// made through it, with notifications or without. Without notifications
// any other caller removes only one of its own, made with its session or
// key, with the key its session was made from or with the session made
// from its key, since removing takes away only what the caller is sent
// (AP SubscriptionRemoval, D1-A; notifications where preferences was, AP
// IntegrationLeftovers, D7-C). Any other is 404, as another user's
// (D3-A).
func (s *Server) deletePush(w http.ResponseWriter, r *http.Request) error {
	st, p, err := s.prefUser(r)
	if err != nil {
		return err
	}
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		return fail(http.StatusBadRequest, "bad subscription id %q", r.PathValue("id"))
	}
	auditTarget(r, "push:"+strconv.FormatInt(id, 10))
	remove := func() error { return st.DeletePushSubscription(r.Context(), p.user.ID, pushIdentity(p), id) }
	if !p.has("notifications") && p.actsFor == nil {
		remove = func() error { return st.DeleteOwnPushSubscription(r.Context(), p.user.ID, p.token.ID, id) }
	}
	switch err := remove(); {
	case errors.Is(err, store.ErrNoPushSubscription):
		return refuse(http.StatusNotFound, codePushSubscriptionUnknown, id)
	case err != nil:
		return fail(http.StatusInternalServerError, "%v", err)
	}
	s.refreshNotify()
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
	return nil
}

// newNotify makes the rules of a server with a store.
func (s *Server) newNotify() *notify.Sink {
	return notify.New(notify.Options{Users: s.notifyUsers, Deliver: s.deliverNotification, Devices: s.notifyDevices, Clock: s.opts.notifyClock, Logger: s.partLog("push", nil)})
}

// refreshNotify tells the rules that a subscription or a notify
// preference changed.
func (s *Server) refreshNotify() {
	if s.notify != nil {
		s.notify.Refresh()
	}
}

// pushNotify hands an event to the rules, where the server has them.
func (s *Server) pushNotify(ev notify.Event) {
	if s.notify != nil {
		if ev.Time.IsZero() {
			ev.Time = time.Now()
		}
		s.notify.Push(ev)
	}
}

// notifyEvent hands a Cube's event to the rules: its connection, a
// device's state, pairing, a device forgotten.
func (s *Server) notifyEvent(rt *runtime, ev event) {
	switch ev.Kind {
	case "connected", "disconnected", "state", "battery", "paired", "device_forgotten":
	default:
		return
	}
	n := notify.Event{Kind: ev.Kind, Cube: rt.cubeSerial(), Device: ev.Device, Serial: ev.Serial, Time: ev.Time}
	if dv, ok := ev.State.(view.Device); ok {
		n.DeviceName, n.Room = dv.Name, int(dv.RoomID)
		n.RoomName = roomName(rt, dv.RoomID)
		if ev.Kind == "state" && dv.State != nil {
			st := dv.State
			n.State = &notify.State{WindowOpen: st.WindowOpen, BatteryLow: st.BatteryLow, Error: st.Error, FailedRadiogram: st.FailedRadiogram,
				LinkError: st.LinkError, ActualTemp: st.ActualTemp}
		}
	}
	if ev.Kind == "battery" {
		n.Values = map[string]any{"level": ev.Summary["level"]}
	}
	if ev.Paired != nil {
		n.Serial = ev.Paired.Serial
		n.Values = map[string]any{"type": ev.Paired.Type}
	}
	s.pushNotify(n)
}

// roomName is a room's name in the Cube's metadata, "" for none.
func roomName(rt *runtime, id uint8) string {
	if md := rt.client.Snapshot().Metadata(); md != nil {
		for _, r := range md.Rooms {
			if r.ID == id {
				return r.Name
			}
		}
	}
	return ""
}

// notifyUsers are the users with a push subscription that may be sent
// to, each with the notify preference; one that does not parse is
// logged, and the defaults apply.
func (s *Server) notifyUsers(ctx context.Context) ([]notify.User, error) {
	st := s.opts.Store
	subs, err := st.PushSubscriptions(ctx, 0)
	if err != nil {
		return nil, err
	}
	var out []notify.User
	seen := map[int64]bool{}
	for _, sub := range subs {
		if seen[sub.UserID] {
			continue
		}
		seen[sub.UserID] = true
		prefs, err := s.notifyPrefs(ctx, sub.UserID)
		if err != nil {
			return nil, err
		}
		out = append(out, notify.User{ID: sub.UserID, Prefs: prefs})
	}
	return out, nil
}

// notifyPrefs is the user's notify preference; one that does not parse is
// logged, and the defaults apply.
func (s *Server) notifyPrefs(ctx context.Context, userID int64) (notify.Prefs, error) {
	pr, ok, err := s.opts.Store.Preference(ctx, userID, notify.PrefKey)
	if err != nil || !ok {
		return notify.Defaults(), err
	}
	p, err := notify.ParsePrefs(pr.Value)
	if err != nil {
		s.log.Warn("notify preference ignored, the defaults apply", "user", userID, "error", err)
		return notify.Defaults(), nil
	}
	return p, nil
}

// notifyDevices are every Cube's devices for the stale scan.
func (s *Server) notifyDevices() []notify.Device {
	var out []notify.Device
	for _, rt := range s.runtimes() {
		snap := rt.client.Snapshot()
		for _, d := range view.Devices(snap, rt.hidden(), s.staleness()) {
			out = append(out, notify.Device{Cube: rt.cubeSerial(), Device: d.RFAddress, Serial: d.Serial, DeviceName: d.Name, Room: int(d.RoomID), RoomName: roomName(rt, d.RoomID), Stale: d.Stale})
		}
	}
	return out
}

// newWebPush makes the Web Push deliverer of a server with a store.
func (s *Server) newWebPush() *push.WebPush {
	return &push.WebPush{Store: s.opts.Store, Admit: s.admitShaped, VAPID: s.vapid, Client: s.opts.pushClient, Retry: s.opts.pushRetry, Removed: s.refreshNotify,
		Logger: s.partLog("push", nil)}
}

// admitPush reports whether the subscription sub may be sent the
// notification n now: admitShaped without the shaped notification, for the
// tests; the server's Web Push asks admitShaped (push.WebPush.Admit). Every row is held to the
// capabilities the notification needs (notifyCaps; AP
// IntegrationLeftovers, D9-A), wherever the delivery is called from. One
// made with a session or key of a user who is no integration's is sent to
// as the store's rule has it (store.PushSubscriptions) while the principal
// of its token holds them (principalFor), a limited session's lacking what
// needs its second factor. One made with a key of an integration's
// user is sent to only while a call of its principal would be let in now,
// as its event stream at a keep-alive (admittedNow, the one check of
// both), and while that principal holds them (D4-A). The principal is
// the row's: its key as it is now, and for a row made through the
// integration for one of its users, the row's user, the identity it
// names, at the level of that identity's last call, which the row does
// not keep, and the installation id of its call (D2-A). A row whose user
// is not its key's user and that names no identity, as a version before
// migration 0104 made one through an integration, is never sent to
// (D1-A). A store that cannot be read sends nothing, as it ends the
// stream.
func (s *Server) admitPush(ctx context.Context, sub store.PushSubscription, n notify.Notification) bool {
	_, ok := s.admitShaped(ctx, sub, n)
	return ok
}

// admitShaped is admitPush with the notification as the subscription is sent
// it: for a scoped caller without the Cube's serial and with the apartment's
// names, shaped by the scope that admitted it (AP Apartments v1.5, Block 11,
// item 3).
func (s *Server) admitShaped(ctx context.Context, sub store.PushSubscription, n notify.Notification) (notify.Notification, bool) {
	st := s.opts.Store
	unread := func(err error) (notify.Notification, bool) {
		if ctx.Err() == nil { // the server stopping is no error
			s.partLog("push", nil).Error("push: the caller of a subscription not read; it is passed over", "subscription", sub.ID, "error", err)
		}
		return n, false
	}
	tok, ok, err := st.TokenAlive(ctx, sub.TokenID)
	if err != nil {
		return unread(err)
	}
	if !ok || sub.UserID != tok.UserID && sub.IdentityID == 0 {
		return n, false
	}
	holder, ok, err := st.UserByID(ctx, tok.UserID)
	if err != nil {
		return unread(err)
	}
	if !ok {
		return n, false
	}
	need := notifyCaps(n.Kind)
	if holder.IntegrationID == 0 {
		// The row's user, as the check above leaves only a row of the
		// key's own user here. Its token's principal, so that a limited
		// session's subscription gets only what the session holds (AP
		// SecondFactor v1.12, Block 13).
		p, err := s.principalFor(ctx, tok, s.now())
		var fe *forbiddenError
		if errors.As(err, &fe) || errors.Is(err, errBadToken) {
			return n, false
		}
		if err != nil {
			return unread(err)
		}
		for _, c := range need {
			if !p.has(c) {
				return n, false
			}
		}
		// the scope of this call, read now: a stay that ended between two
		// sends takes the second (AP Apartments v1.5, Block 11, item 3)
		return s.shapedBy(ctx, sub.UserID, p.scope, n)
	}
	p := &principal{mode: modeUsers, user: holder, token: tok}
	if sub.IdentityID != 0 {
		id, ok, err := st.IntegrationIdentityByID(ctx, sub.IdentityID)
		if err != nil {
			return unread(err)
		}
		if !ok {
			return n, false
		}
		integ, ok, err := st.IntegrationByID(ctx, id.IntegrationID)
		if err != nil {
			return unread(err)
		}
		if !ok {
			return n, false
		}
		user, ok, err := st.UserByID(ctx, sub.UserID)
		if err != nil {
			return unread(err)
		}
		if !ok {
			return n, false
		}
		p.user, p.integration, p.actsFor, p.instance = user, &integ, &id, sub.InstanceID
	}
	q, ok := s.admittedNow(ctx, p)
	if !ok {
		return n, false
	}
	for _, c := range need {
		if !q.has(c) {
			return n, false
		}
	}
	return s.shapedBy(ctx, sub.UserID, q.scope, n)
}

// scopedKinds are the kinds of notification a scoped user is told, those that
// name a device or a room (AP Apartments v1.5, Block 11, items 3 and 5): of a
// room in its scope alone. The user's own account's second_factor is told too,
// which names no room, and a Cube offline or back (scopedCubeKinds, D63-B) for a
// Cube that holds a room of the scope. Every other kind (a device paired or
// found, a release, a backup), and any kind added later, is dropped: they name
// the house, not a room of the scope.
var scopedKinds = map[string]bool{
	notify.KindWindowOpen: true, notify.KindBatteryLow: true, notify.KindBatteryWeak: true,
	notify.KindDeviceError: true, notify.KindFrost: true, notify.KindDeviceStale: true,
}

// scopedCubeKinds are the kinds of notification that name a Cube and no room, a
// scoped user being told them for a Cube that holds a room of its scope (AP
// Apartments v1.5, Block 11, D63-B).
var scopedCubeKinds = map[string]bool{notify.KindCubeOffline: true, notify.KindCubeOnline: true}

// scopeTold reports whether a notification goes to a user with the scope
// sc: any to an unscoped one; to a scoped one only of a kind in scopedKinds
// of a room of its scope, found by its Cube's serial and the room's number or
// its device's; scopedCubeKinds of a Cube that holds a room of its scope (D63-B);
// and second_factor. It is the one place the policy lives.
func (s *Server) scopeTold(sc *store.Scope, n notify.Notification) bool {
	if sc == nil || n.Kind == notify.KindSecondFactor {
		return true
	}
	cubeLevel := scopedCubeKinds[n.Kind]
	if !scopedKinds[n.Kind] && !cubeLevel {
		return false
	}
	rt := s.runtimeOfSerial(n.Cube)
	if rt == nil {
		return false
	}
	if cubeLevel {
		return s.cubeHoldsScopeRoom(sc, rt)
	}
	room := rt.notificationRoom(n)
	if room == 0 {
		return false
	}
	return sc.Reaches(rt.roomInfo()[room].UID)
}

// cubeHoldsScopeRoom reports whether the Cube of rt holds a room that the
// scope reaches, by the rooms the store has of it and not by those the Cube has
// sent since the server started (rt.roomInfo, filled at its first connection):
// a Cube the server has not reached since it started is just the one a guest is
// to be told is out of reach (AP Apartments v1.5, Block 11, D63-B). The scope's
// own rooms, never a Cube it does not reach; a store that cannot be read tells
// nobody.
func (s *Server) cubeHoldsScopeRoom(sc *store.Scope, rt *runtime) bool {
	ctx := context.Background()
	id := rt.storeID.Load()
	if id == 0 {
		row, ok, err := s.opts.Store.Cube(ctx, rt.cubeSerial())
		if err != nil || !ok {
			return false
		}
		id = row.ID
	}
	rows, err := s.opts.Store.Rooms(ctx, id)
	if err != nil {
		return false
	}
	for _, r := range rows {
		if r.RoomID != cube.HiddenRoom && sc.Reaches(r.UUID) {
			return true
		}
	}
	return false
}

// shapedBy is scopeTold with the notification as the scoped user is sent it,
// by push: what its apartment's stream writes (scopedEvent and the labels),
// without the Cube's serial and the Cube's names; as it is for an unscoped one.
func (s *Server) shapedBy(ctx context.Context, userID int64, sc *store.Scope, n notify.Notification) (notify.Notification, bool) {
	if !s.scopeTold(sc, n) {
		return n, false
	}
	if sc == nil {
		return n, true
	}
	ev := event{Kind: "notification", Notification: &n}
	if rt := s.runtimeOfSerial(n.Cube); rt != nil {
		ev = s.newLabels(ctx, userID, "").scopedNotification(rt, ev)
	} else {
		n.DeviceName, n.RoomName = "", ""
	}
	return *scopedEvent(ev).Notification, true
}

// scopeToldTo is scopeTold for the user userID, its scope read now; a scope
// that cannot be read tells nobody.
func (s *Server) scopeToldTo(ctx context.Context, userID int64, n notify.Notification) bool {
	_, ok := s.shapedFor(ctx, userID, n)
	return ok
}

// shapedFor is shapedBy with the scope of the user userID, read now: the
// notification as the user's own deliverers are given it (AP Apartments
// v1.5, Block 11).
func (s *Server) shapedFor(ctx context.Context, userID int64, n notify.Notification) (notify.Notification, bool) {
	u, ok, err := s.opts.Store.UserByID(ctx, userID)
	if err != nil || !ok {
		return n, false
	}
	sc, err := s.scopeOf(ctx, u, s.now())
	if err != nil {
		return n, false
	}
	return s.shapedBy(ctx, userID, sc, n)
}

// vapid is how the server identifies itself to a push service: its
// VAPID key, and the box's node as the subject, there being no address
// of whoever runs it to give (RFC 8292 section 2.1).
func (s *Server) vapid(ctx context.Context) (push.VAPID, error) {
	key, _, err := s.vapidKey(ctx, s.opts.Store)
	if err != nil {
		return push.VAPID{}, err
	}
	return push.VAPID{Key: key, Subject: "urn:uuid:" + s.opts.Store.NodeID()}, nil
}

// maxDeliveries bounds the deliveries under way, each of which may wait
// a minute for a push service that asks to be tried again.
const maxDeliveries = 8

// deliverNotification takes what a rule decided, on the rules'
// goroutine: for a user it may go to (notifiable: a regular user who
// holds what it needs, an integration's user whose calls would but for
// their key and level), it logs it, sends it on the user's own event
// streams, and hands it to Web Push and to the other deliverers on
// goroutines of their own, which the server's stop ends.
func (s *Server) deliverNotification(userID int64, n notify.Notification) {
	if !s.notifiable(context.Background(), userID, n.Kind) {
		return
	}
	// a scoped user is told only of its scope, read now (AP Apartments v1.5,
	// Block 11, items 3 and 5); push asks again at each send (admitPush)
	shaped, ok := s.shapedFor(context.Background(), userID, n)
	if !ok {
		return
	}
	s.logNotification(userID, n)
	s.streamNotification(userID, n)
	// Web Push shapes it for each subscription (admitShaped); the other
	// deliverers are given it as the user's own scope shapes it, for a
	// scoped user without the Cube's serial and with the apartment's names
	if s.webPush != nil {
		s.deliverAside(func(ctx context.Context) { s.webPush.Deliver(ctx, userID, n) })
	}
	for _, d := range s.opts.Deliverers {
		s.deliverAside(func(ctx context.Context) { d.Deliver(ctx, userID, shaped) })
	}
}

// deliverAside runs a delivery on a goroutine of its own, one of
// maxDeliveries at a time, which the server's stop ends; none is started
// once it stops.
func (s *Server) deliverAside(deliver func(ctx context.Context)) {
	ctx := s.track()
	if ctx == nil {
		return
	}
	go func() {
		defer s.wg.Done()
		select {
		case s.pushSlots <- struct{}{}:
		case <-ctx.Done():
			return
		}
		defer func() { <-s.pushSlots }()
		deliver(ctx)
	}()
}

// notifiable reports whether a notification of kind goes to the user
// userID at all, before it is logged, streamed or handed to a deliverer
// (AP IntegrationLeftovers, D9-A): to a regular user who holds the
// capabilities it needs (notifyCaps, holds), so that a user without
// notifications, disabled, past their end or of a disabled role is told
// nothing, on the page neither (D37-A); to an integration's user, whom
// holds never takes, only where a call of it would hold them but for
// its key and its level (chainHolds; D33-A, D36-A), so that nothing is
// logged or handed to an app that embeds the server which no call of it
// could be told, its subscriptions and event streams being held to the
// whole chain of its calls besides (admitPush, subscriber.bound). A
// store that cannot be read tells nobody, with one Error line of the
// push's log, as admitPush passes a subscription over, none while the
// server stops.
func (s *Server) notifiable(ctx context.Context, userID int64, kind string) bool {
	st := s.opts.Store
	if st == nil {
		return false
	}
	unread := func(err error) bool {
		if ctx.Err() == nil { // the server stopping is no error
			s.partLog("push", nil).Error("push: the user of a notification not read; nobody is told", "user", userID, "kind", kind, "error", err)
		}
		return false
	}
	u, ok, err := st.UserByID(ctx, userID)
	if err != nil {
		return unread(err)
	}
	if !ok {
		return false
	}
	told := s.holds
	if u.IntegrationID != 0 {
		told = s.chainHolds
	}
	held, err := told(ctx, u, notifyCaps(kind)...)
	if err != nil {
		return unread(err)
	}
	return held
}

// toldKinds are the kinds of notification the user userID is told now
// (notifiable), for the replay of a stream not through an integration
// (subscriber.told): "" for every kind outside notifyNeeds, and each kind
// of notifyNeeds.
func (s *Server) toldKinds(ctx context.Context, userID int64) map[string]bool {
	out := map[string]bool{"": s.notifiable(ctx, userID, "")}
	for kind := range notifyNeeds {
		out[kind] = s.notifiable(ctx, userID, kind)
	}
	return out
}

// streamNotification sends a notification on the user's own event
// streams, every Cube's, whichever Cube it is about, so that an open
// page hears of one it is not showing: the notification's cube says
// which, and is empty for one of no Cube (update). Nothing else gets it,
// and the log keeps its line, not the event. deliverNotification hands
// it on only for a user who holds what it needs (notifiable); it reaches
// a stream through an integration only where its chain holds that too,
// notifications and a kind's own (subscriber.bound; AP
// IntegrationLeftovers, D4-A, D9-A).
func (s *Server) streamNotification(userID int64, n notify.Notification) {
	ev := event{Kind: "notification", Source: "system", Level: "info", Notification: &n, Time: n.Time, needs: notifyCaps(n.Kind)}
	s.publishCopies(s.runtimes(), ev, userID)
}

// logNotification writes a notification's line.
func (s *Server) logNotification(userID int64, n notify.Notification) {
	attrs := []any{"user", userID, "kind", n.Kind}
	if s.opts.Store != nil {
		if u, ok, err := s.opts.Store.UserByID(context.Background(), userID); err == nil && ok {
			attrs[1] = u.Name
		}
	}
	for _, kv := range []struct{ k, v string }{{"cube", n.Cube}, {"device", n.Device}, {"serial", n.Serial}, {"room", n.RoomName}} {
		if kv.v != "" {
			attrs = append(attrs, kv.k, kv.v)
		}
	}
	s.log.Info("notification", attrs...)
}
