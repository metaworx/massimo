// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

import (
	"encoding/json"
	"fmt"
	"testing"
)

// The apartments' own alerts are settled on the row by the store's one
// mechanism (AP AlertsStored v1.3, Block 1): the shared-LAN alert, the
// server's line, by the settled line that names it, as the server writes
// it when the condition ends or a person settles it; from the rows there
// before the rules (the backfill) as from the writer's. The log's columns
// of the apartments (device_id) are no hindrance to either.
func TestSettledSharedLANAlert(t *testing.T) {
	t.Parallel()
	byLine := Settler{Rules: 1, Kinds: []string{"settled"}, Settles: func(line Event) (Settling, error) {
		var row struct {
			Summary struct{ Line int64 }
		}
		err := json.Unmarshal(line.Data, &row)
		return Settling{Line: row.Summary.Line}, err
	}}
	x := unsettling(t)
	raised := func() Event {
		return Event{Kind: "proxy_apartments", Source: "system", Level: LevelWarn, Data: json.RawMessage(`{"summary":{"occasion":"stay","listeners":1,"apartments":1}}`)}
	}
	settled := func(id int64) Event {
		return Event{Kind: "settled", Source: "system", Level: LevelInfo, Data: json.RawMessage(fmt.Sprintf(`{"summary":{"line":%d,"kind":"proxy_apartments"}}`, id))}
	}
	old := x.next()
	x.write(raised(), settled(old), raised())
	if err := x.SetSettler(t.Context(), byLine); err != nil {
		t.Fatal(err)
	}
	x.backfill()
	x.want("the backfill", map[int64]int64{old: old + 1, old + 2: 0})
	x.write(settled(old + 2))
	n := x.next()
	x.write(raised())
	x.write(settled(n))
	x.want("the writer", map[int64]int64{old: old + 1, old + 2: old + 3, n: n + 1})
}
