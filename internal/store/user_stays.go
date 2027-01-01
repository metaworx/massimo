// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

// A user's own stays, past, current and coming (AP Apartments v1.4, Block
// 9, part 9d; docs/store.md section 6, "The scope of a user"): what GET
// /api/v1/me/stays lists. A stay of a removed apartment is among them,
// marked, since the user did stay there; the apartment's routes are none
// of its business.

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"
)

// UserStay is a stay of one user with what its apartment shows of it.
type UserStay struct {
	Stay
	// ApartmentName is the apartment's own name, not resolved to a label.
	ApartmentName string
	// ApartmentRemoved says the apartment was removed; its stays remain.
	ApartmentRemoved bool
	// ZoneName is the name of the zone Stay.Zone is: the apartment's own,
	// else the server's setting; "" where it is the system's.
	ZoneName string
}

// StaysOf lists the stays of the user uuid that are not deleted, of any
// date and in any apartment, a removed one included, by their start. A
// user without any has none (an empty list, not nil).
func (s *Store) StaysOf(ctx context.Context, userUUID string) ([]UserStay, error) {
	q, done, err := s.scoping(ctx)
	if err != nil {
		return nil, err
	}
	defer done()
	server, serverName := s.serverZone(ctx, q)
	rows, err := q.QueryContext(ctx, `SELECT `+stayColumns+`, a.name, a.deleted_at IS NOT NULL`+stayFrom+`WHERE s.deleted_at IS NULL AND s.user_uuid = ?`, userUUID)
	if err != nil {
		return nil, fmt.Errorf("store: stays of a user: %w", err)
	}
	defer rows.Close()
	out := []UserStay{}
	for rows.Next() {
		var us UserStay
		if us.Stay, err = s.scanStay(rows, server, &us.ApartmentName, &us.ApartmentRemoved); err != nil {
			return nil, fmt.Errorf("store: stays of a user: %w", err)
		}
		if us.ZoneName = us.zoneOwn; us.ZoneName == "" {
			us.ZoneName = serverName
		}
		out = append(out, us)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("store: stays of a user: %w", err)
	}
	slices.SortStableFunc(out, func(a, b UserStay) int {
		la, _ := a.Window()
		lb, _ := b.Window()
		if c := la.Compare(lb); c != 0 {
			return c
		}
		if c := a.CreatedAt.Compare(b.CreatedAt); c != 0 {
			return c
		}
		return strings.Compare(a.ID, b.ID)
	})
	return out, nil
}

// LocalRange is the stay's local start and end, "" for an open end; an
// end-only stay starts at its row's creation (Range).
func (st Stay) LocalRange() (start, end string) {
	lo, hi := st.Range()
	if lo == farPastLocal {
		lo = ""
	}
	if hi == farFutureLocal {
		hi = ""
	}
	return lo, hi
}

// Instants are the stay's window as instants, the zero time for an open end.
func (st Stay) Instants() (start, end time.Time) {
	lo, hi := st.Window()
	if lo.Equal(farPast) {
		lo = time.Time{}
	}
	if hi.Equal(farFuture) {
		hi = time.Time{}
	}
	return lo, hi
}
