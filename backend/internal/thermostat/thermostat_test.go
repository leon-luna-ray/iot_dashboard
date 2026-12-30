package thermostat

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"iot_dashboard/internal/store"
)

func TestPoll(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	body, status := `{"configured":false,"online":false}`, http.StatusOK
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(status)
		fmt.Fprint(w, body)
	}))
	defer srv.Close()
	notified := 0
	m := New(srv.URL, st, func() { notified++ })
	rows := func() int {
		p, err := st.ThermostatSeries(ctx, 0, 60)
		if err != nil {
			t.Fatal(err)
		}
		return len(p)
	}

	if err := m.poll(ctx); err != nil || m.State().Configured || rows() != 0 || notified != 0 {
		t.Fatalf("not configured: %v, %+v, %d notifications", err, m.State(), notified)
	}
	body = `{"configured":true,"online":true,"temperature":21,"humidity":40,"heatTo":22,"coolTo":null,"mode":"heat","running":"heating"}`
	if err := m.poll(ctx); err != nil || rows() != 1 || notified != 1 {
		t.Fatalf("online: %v, %d rows, %d notifications", err, rows(), notified)
	}
	if s := m.State(); !s.Online || *s.HeatTo != 22 || s.CoolTo != nil || s.Running != "heating" || s.Time == 0 {
		t.Fatalf("online state = %+v", s)
	}
	status = http.StatusBadGateway
	if err := m.poll(ctx); err == nil || rows() != 1 || notified != 2 {
		t.Fatalf("unreachable: %v, %d rows, %d notifications", err, rows(), notified)
	}
	if s := m.State(); !s.Configured || s.Online || s.Temperature != nil || s.Running != "" {
		t.Fatalf("an unreachable thermostat must not keep old readings: %+v", s)
	}
}
