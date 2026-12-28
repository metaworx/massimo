// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package engine

import (
	"context"
	"time"

	"go.metaworx.ch/massimo/internal/protocol/cube"
)

// RadioBurst radio lines, s: and r:, go at once, and one comes back each
// RadioEvery: what Massimo's LAN proxy takes from one address (AP
// ProxyLimits, D4-A). A queue keeps to it, so that a proxy standing for
// the Cube does not answer the queue's lines as discarded.
const (
	RadioBurst = 30
	RadioEvery = 2 * time.Second
)

// holdForRate waits until one more radio line is within the rate.
func (q *Queue) holdForRate(ctx context.Context) error {
	// Compared before it is subtracted: for a radioFull never set, Sub
	// gives the shortest duration there is, which would wrap around.
	if d, slack := q.radioFull.Sub(q.opts.Now()), time.Duration(q.opts.RadioBurst-1)*q.opts.RadioEvery; d > slack {
		q.sleep(ctx, d-slack)
	}
	return ctx.Err()
}

// sendRadio sends the radio line m once it is within the rate, holding it
// back where hold says so, and counts it. A line of a LAN proxy's client
// is counted and not held: the proxy has limited its sender.
//
// The line is counted when its answer is in, which is after a proxy in
// front of the Cube counted it: the queue's count is never ahead of the
// proxy's, however long the line took on its way. Only Run's goroutine
// comes here.
func (q *Queue) sendRadio(ctx context.Context, m cube.Message, hold bool) (*cube.SendResult, error) {
	if hold {
		if err := q.holdForRate(ctx); err != nil {
			return nil, err
		}
	}
	r, err := q.gw.SendRadio(ctx, m)
	now := q.opts.Now()
	if q.radioFull.Before(now) {
		q.radioFull = now
	}
	q.radioFull = q.radioFull.Add(q.opts.RadioEvery)
	// A proxy's bucket is never more than empty.
	if most := now.Add(time.Duration(q.opts.RadioBurst) * q.opts.RadioEvery); q.radioFull.After(most) {
		q.radioFull = most
	}
	return r, err
}
