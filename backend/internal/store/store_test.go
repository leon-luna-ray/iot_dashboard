package store

import (
	"context"
	"testing"
	"time"
)

func f(v float64) *float64 { return &v }

func open(t *testing.T, rs ...Reading) *Store {
	t.Helper()
	s, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	if _, err := s.Save(context.Background(), rs...); err != nil {
		t.Fatal(err)
	}
	return s
}

func TestSaveSkipsDuplicates(t *testing.T) {
	s := open(t, Reading{Time: 60, PM25: f(1)})
	n, err := s.Save(context.Background(), Reading{Time: 60, PM25: f(9)}, Reading{Time: 120, PM25: f(0)})
	if err != nil || n != 1 {
		t.Fatalf("added %d, %v; want 1", n, err)
	}
	r, _ := s.Latest(context.Background())
	if r.Time != 120 || *r.PM25 != 0 || r.CO2 != nil {
		t.Fatalf("latest = %+v; a real 0 and a missing value must stay different", r)
	}
}

func TestSpikesJoinShortDips(t *testing.T) {
	s := open(t,
		Reading{Time: 0, PM25: f(35)},
		Reading{Time: 60, PM25: f(50)},
		Reading{Time: 120, PM25: f(10)},
		Reading{Time: 600, PM25: f(86)},
		Reading{Time: 9000, PM25: f(40), CO2: f(1200)},
	)
	got, err := s.Spikes(context.Background(), 0)
	if err != nil || len(got) != 3 {
		t.Fatalf("got %+v, %v; want 3 spikes", got, err)
	}
	if o := got[2]; o.Start != 60 || o.End != 600 || o.Peak != 86 || o.PeakAt != 600 {
		t.Fatalf("oldest spike = %+v", o)
	}
}

func TestDayPartsUseLocalTime(t *testing.T) {
	loc, err := time.LoadLocation("America/Los_Angeles")
	if err != nil {
		t.Skip(err)
	}
	at := time.Date(2026, 12, 28, 23, 30, 0, 0, loc) // already Dec 29 in UTC
	s := open(t, Reading{Time: at.Unix(), PM25: f(10)}, Reading{Time: at.Unix() + 60, PM25: f(20)}, Reading{Time: at.Add(time.Hour).Unix(), PM25: f(5)})
	got, err := s.DayParts(context.Background(), at.Add(2*time.Hour), 30)
	if err != nil || len(got) != 2 {
		t.Fatalf("got %+v, %v", got, err)
	}
	if got[0].Day != "2026-12-28" || got[0].Part != 3 || *got[0].PM25 != 15 || got[1].Day != "2026-12-29" || got[1].Part != 0 {
		t.Fatalf("got %+v", got)
	}
}
