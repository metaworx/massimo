package backup

import (
	"context"
	"encoding/base64"
	"slices"
	"strings"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/cubelan"
	"go.metaworx.ch/massimo/internal/cubelan/fakecube"
	"go.metaworx.ch/massimo/internal/protocol/cube"
	"go.metaworx.ch/massimo/internal/testkit"
	"go.metaworx.ch/massimo/internal/testkit/cubewatch"
)

// takeRooms is a backup of the rooms fixture, with rf in no room where
// loose names it: room 1 has the wall thermostat (WT) 0a0201 and the
// radiator thermostats (RT) 0a0202 and 0a0203, room 2 the RTs 0a0204 to
// 0a0206.
func takeRooms(t *testing.T, loose cube.RFAddress) (*cubelan.Snapshot, *File) {
	t.Helper()
	greeting, err := fakecube.RoomsFixture()
	if err != nil {
		t.Fatal(err)
	}
	for i, m := range greeting {
		if m.Type != 'C' || !strings.HasPrefix(m.Data, loose.String()+",") {
			continue
		}
		raw, err := base64.StdEncoding.DecodeString(m.Data[7:])
		if err != nil {
			t.Fatal(err)
		}
		raw[5] = 0
		greeting[i].Data = m.Data[:7] + base64.StdEncoding.EncodeToString(raw)
	}
	_, addr := cubewatch.Start(t, cubewatch.WithGreeting(greeting))
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	c := cubelan.New(cubelan.Options{Addr: addr})
	go c.Run(ctx)
	testkit.Ready(t, c)
	f, err := Take(c.Snapshot(), nil, "test", time.Date(2026, 11, 4, 12, 0, 0, 0, time.UTC), nil)
	if err != nil {
		t.Fatal(err)
	}
	return c.Snapshot(), f
}

// Each move settles the masters of the two rooms: a master that left is
// not kept, and a room left without a thermostat has none.
func TestMovedListSettlesMasters(t *testing.T) {
	t.Parallel()
	snap, f := takeRooms(t, 0)
	md := snap.Metadata()
	master := func(md *cube.Metadata, room uint8) cube.RFAddress {
		i := slices.IndexFunc(md.Rooms, func(r cube.RoomMeta) bool { return r.ID == room })
		return md.Rooms[i].RFAddress
	}
	if got := master(md, 1); got != 0x0a0201 {
		t.Fatalf("master before: %v", got)
	}
	// The master first, then the others of its room.
	md, _ = MovedList(f, md, 0x0a0201, 2)
	if got := master(md, 1); got != 0x0a0202 && got != 0x0a0203 {
		t.Errorf("after the master left: %v", got)
	}
	md, _ = MovedList(f, md, 0x0a0202, 2)
	md, _ = MovedList(f, md, 0x0a0203, 2)
	if got := master(md, 1); got != 0 {
		t.Errorf("an emptied room: %v", got)
	}
}

// A room gets one state: the one most of its members had, on a tie the
// room master's; a device in no room gets its own.
func TestPlanRoomStates(t *testing.T) {
	t.Parallel()
	snap, f := takeRooms(t, 0x0a0206)
	temps := map[cube.RFAddress]float64{
		0x0a0201: 17, 0x0a0202: 18, 0x0a0203: 19, // a tie of three
		0x0a0204: 22, 0x0a0205: 22,
		0x0a0206: 16, // in no room
	}
	for i := range f.Devices {
		d := &f.Devices[i]
		if temp, ok := temps[d.RFAddress]; ok {
			d.State.Mode, d.State.Setpoint, d.State.Until = cube.ModeManual, &temp, nil
		}
		if d.RFAddress == 0x0a0206 {
			d.RoomID = 0
		}
	}
	for i := range f.Rooms {
		if f.Rooms[i].ID == 1 {
			f.Rooms[i].RFAddress = 0x0a0203
		}
	}
	check := func(want map[uint8]float64) {
		t.Helper()
		p, err := NewPlan(f, Current{Snapshot: snap}, PlanOptions{State: true, ByStep: true})
		if err != nil {
			t.Fatal(err)
		}
		got := map[uint8]float64{}
		for _, st := range p.Steps {
			if st.Kind != StepState {
				continue
			}
			if _, twice := got[st.Room]; twice {
				t.Errorf("two states for room %d", st.Room)
			}
			got[st.Room] = *st.State.Setpoint
			if st.Room == 0 && st.Device != 0x0a0206 {
				t.Errorf("the step in no room: %v", st.Device)
			}
		}
		for room, temp := range want {
			if got[room] != temp {
				t.Errorf("room %d: %v, want %v (%v)", room, got[room], temp, got)
			}
		}
	}
	check(map[uint8]float64{1: 19, 2: 22, 0: 16})
	// The majority counts over the first member and over the master.
	for i := range f.Devices {
		if f.Devices[i].RFAddress == 0x0a0201 {
			temp := 18.0
			f.Devices[i].State.Setpoint = &temp
		}
	}
	check(map[uint8]float64{1: 18})
}
