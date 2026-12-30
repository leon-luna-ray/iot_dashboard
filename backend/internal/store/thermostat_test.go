package store

import (
	"context"
	"testing"
)

func TestThermostatRunTimeSkipsGaps(t *testing.T) {
	s, ctx := open(t), context.Background()
	for _, x := range []Thermostat{
		{Time: 60, Temperature: f(20), HeatTo: f(21), Mode: "heat", Running: "heating"},
		{Time: 65, Temperature: f(20), HeatTo: f(21), Mode: "heat", Running: "heating"}, // same minute
		{Time: 120, Temperature: f(22), HeatTo: f(21), Mode: "heat", Running: "off"},
		{Time: 7200, Temperature: f(20), HeatTo: f(21), Mode: "heat", Running: "heating"}, // after two hours offline
		{Time: 7260, Temperature: f(25), CoolTo: f(24), Mode: "cool", Running: "cooling"},
	} {
		if err := s.SaveThermostat(ctx, x); err != nil {
			t.Fatal(err)
		}
	}
	h, c, err := s.RunTime(ctx, 0)
	if err != nil || h != 120 || c != 60 {
		t.Fatalf("heating %d, cooling %d, %v; want 120 and 60", h, c, err)
	}
	p, err := s.ThermostatSeries(ctx, 0, 300)
	if err != nil || len(p) != 2 || p[0].Time != 0 || *p[0].Temperature != 21 || p[0].CoolTo != nil {
		t.Fatalf("series = %+v, %v; want two steps with the gap left out", p, err)
	}
}

func TestRunTimeWithoutRows(t *testing.T) {
	if h, c, err := open(t).RunTime(context.Background(), 0); err != nil || h != 0 || c != 0 {
		t.Fatalf("got %d, %d, %v", h, c, err)
	}
}
