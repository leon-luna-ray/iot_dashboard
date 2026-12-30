package store

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"
	"time"

	"iot_dashboard/internal/device"
)

var ctx = context.Background()

type vals = map[string]float64

func at(t int64, v vals) device.Sample { return device.Sample{Time: t, Values: v} }

func open(t *testing.T, list ...device.Sample) *Store {
	t.Helper()
	s, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	if _, err := s.Save(ctx, "a", list...); err != nil {
		t.Fatal(err)
	}
	return s
}

func TestSaveSkipsDuplicates(t *testing.T) {
	s := open(t, at(60, vals{"pm25": 1, "co2": 500}))
	n, err := s.Save(ctx, "a", at(60, vals{"pm25": 9}), at(120, vals{"pm25": 0}))
	if err != nil || n != 1 {
		t.Fatalf("added %d, %v; want 1", n, err)
	}
	r, err := s.Latest(ctx, "a")
	if err != nil || r.Time != 120 {
		t.Fatalf("latest = %+v, %v", r, err)
	}
	if v, ok := r.Values["pm25"]; !ok || v != 0 {
		t.Fatal("a real 0 must be kept")
	}
	if _, ok := r.Values["co2"]; ok {
		t.Fatal("a missing value must stay missing")
	}
}

func TestDevicesAreSeparate(t *testing.T) {
	s := open(t, at(60, vals{"temperature": 20}))
	if _, err := s.Save(ctx, "b", at(60, vals{"temperature": 30, "radon": 12})); err != nil {
		t.Fatal(err)
	}
	a, _ := s.Stats(ctx, "a", 0)
	b, _ := s.Stats(ctx, "b", 0)
	if len(a) != 1 || a["temperature"].Max != 20 || len(b) != 2 || b["temperature"].Min != 30 {
		t.Fatalf("a = %+v, b = %+v", a, b)
	}
	p, err := s.Series(ctx, "b", 0, 300)
	if err != nil || len(p) != 1 || p[0]["radon"] != 12 || p[0]["temperature"] != 30 {
		t.Fatalf("series = %+v, %v", p, err)
	}
	if r, err := s.Latest(ctx, "none"); r != nil || err != nil {
		t.Fatalf("unknown device: %+v, %v", r, err)
	}
	n := 0
	s.Each(ctx, "b", func(x device.Sample) error { n += len(x.Values); return nil })
	if n != 2 {
		t.Fatalf("each gave %d values, want 2", n)
	}
}

func TestSpikesJoinShortDips(t *testing.T) {
	s := open(t,
		at(1, vals{"pm25": 35}),
		at(60, vals{"pm25": 50}),
		at(120, vals{"pm25": 10}),
		at(600, vals{"pm25": 86}),
		at(9000, vals{"pm25": 40, "co2": 1200}),
	)
	got, err := s.Spikes(ctx, "a", 0)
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
	d := time.Date(2026, 12, 28, 23, 30, 0, 0, loc) // already Dec 29 in UTC
	s := open(t, at(d.Unix(), vals{"pm25": 10}), at(d.Unix()+1200, vals{"pm25": 20}), at(d.Add(time.Hour).Unix(), vals{"pm25": 5}))
	got, err := s.DayParts(ctx, "a", d.Add(2*time.Hour), 30)
	if err != nil || len(got) != 2 {
		t.Fatalf("got %+v, %v", got, err)
	}
	if got[0].Day != "2026-12-28" || got[0].Part != 3 || got[0].Values["pm25"] != 15 || got[1].Day != "2026-12-29" || got[1].Part != 0 {
		t.Fatalf("got %+v", got)
	}
}

func TestRunTimeSkipsSilence(t *testing.T) {
	s := open(t,
		at(60, vals{"heating": 1, "cooling": 0}),
		at(120, vals{"heating": 0, "cooling": 0}),
		at(180, vals{"heating": 1, "cooling": 0}), // then silent for hours
		at(9000, vals{"heating": 0, "cooling": 1}),
	)
	got, err := s.RunTime(ctx, "a", 0)
	if err != nil || got["heating"] != 60+longestRun || got["cooling"] != 60 {
		t.Fatalf("got %v, %v", got, err)
	}
}

func TestMoveHistory(t *testing.T) {
	dir := t.TempDir()
	old, err := sql.Open("sqlite", filepath.Join(dir, "readings.db"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := old.Exec(`
		CREATE TABLE readings (time INTEGER PRIMARY KEY, temperature REAL, humidity REAL, co2 REAL, pm25 REAL, pm10 REAL, battery REAL);
		CREATE TABLE meta (key TEXT PRIMARY KEY, value INTEGER NOT NULL);
		CREATE TABLE thermostat (time INTEGER PRIMARY KEY, temperature REAL, humidity REAL, heat_to REAL, cool_to REAL, mode TEXT NOT NULL, running TEXT NOT NULL);
		INSERT INTO readings VALUES (60, 21, 40, 0, 5, 6, 90), (120, 22, NULL, 700, 5, 6, 90);
		INSERT INTO thermostat VALUES (60, 20, 40, 21, NULL, 'heat', 'heating'), (120, 21, 40, 21, NULL, 'heat', 'off');`); err != nil {
		t.Fatal(err)
	}
	old.Close()
	for range 2 {
		s, err := Open(dir)
		if err != nil {
			t.Fatal(err)
		}
		q, _ := s.Stats(ctx, "qingping", 0)
		if q["temperature"].Avg != 21.5 || q["co2"].Min != 0 || q["humidity"].Avg != 40 {
			t.Fatalf("qingping = %+v", q)
		}
		run, _ := s.RunTime(ctx, "lennox", 0)
		l, _ := s.Stats(ctx, "lennox", 0)
		if run["heating"] != 60 || run["cooling"] != 0 || l["heat_to"].Avg != 21 {
			t.Fatalf("lennox = %+v, run time %v", l, run)
		}
		if _, ok := l["cool_to"]; ok {
			t.Fatal("an empty column must not become values")
		}
		devs, err := s.Devices(ctx)
		if err != nil || len(devs) != 2 {
			t.Fatalf("devices = %+v, %v", devs, err)
		}
		// Later samples must survive the second start
		s.Save(ctx, "qingping", at(180, vals{"temperature": 21.5}))
		var n int
		s.db.QueryRow(`SELECT count(*) FROM readings`).Scan(&n)
		if n != 2 {
			t.Fatalf("old table has %d rows, want 2", n)
		}
		s.Close()
	}
}

func TestNewDatabaseHasNoDevices(t *testing.T) {
	if d, err := open(t).Devices(ctx); err != nil || len(d) != 0 {
		t.Fatalf("got %+v, %v", d, err)
	}
}
