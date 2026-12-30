package ingest

import (
	"context"
	"os"
	"testing"
	"time"

	"iot_dashboard/internal/store"
)

func example(t *testing.T, name string) []byte {
	t.Helper()
	b, err := os.ReadFile("../../../modules/examples/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestDeviceLife(t *testing.T) {
	ctx, dir := context.Background(), t.TempDir()
	st, err := store.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	h, err := New(ctx, st)
	if err != nil {
		t.Fatal(err)
	}
	now := int64(1798604080)
	h.now = func() time.Time { return time.Unix(now, 0) }
	send := func(topic string, payload []byte) {
		t.Helper()
		if err := h.handle(ctx, topic, payload); err != nil {
			t.Fatalf("%s: %v", topic, err)
		}
	}
	first := func() Device {
		t.Helper()
		d, err := h.Devices(ctx)
		if err != nil || len(d) != 1 {
			t.Fatalf("devices = %+v, %v", d, err)
		}
		return d[0]
	}

	// Retained messages come in any order
	send("home/devices/lennox/state", example(t, "lennox-state.json"))
	if d, _ := h.Devices(ctx); len(d) != 0 {
		t.Fatal("a device without info must not be listed")
	}
	send("home/devices/lennox/info", example(t, "lennox-info.json"))
	if first().Online {
		t.Fatal("online without its module")
	}
	send("home/modules/lennox/status", []byte("online"))
	if d := first(); !d.Online || d.Values["heat_to"] != 25 || d.Text["mode"] != "heat" {
		t.Fatalf("online device = %+v", d)
	}

	now += 400
	if d := first(); d.Online || d.Text != nil || d.Values["temperature"] != 20 {
		t.Fatalf("expired device = %+v", d)
	}
	now -= 400
	send("home/modules/lennox/status", []byte("offline"))
	if first().Online {
		t.Fatal("online after its module died")
	}

	send("home/modules/lennox/status", []byte("online"))
	send("home/devices/lennox/state", []byte(`{"time":1798604000,"online":true,"values":{"temperature":10}}`))
	if d := first(); d.Values["temperature"] != 20 {
		t.Fatalf("an older message replaced the newer state: %+v", d)
	}
	send("home/devices/lennox/state", []byte(`{"time":1798604079,"online":false}`))
	if d := first(); d.Online || d.Time != 1798604074 {
		t.Fatalf("offline device = %+v", d)
	}

	send("home/devices/lennox/history", example(t, "history.json"))
	if s, _ := st.Series(ctx, "lennox", 0, 1); len(s) != 4 {
		t.Fatalf("%d saved times, want 4", len(s))
	}

	again, err := New(ctx, st)
	if err != nil || !again.Has("lennox") {
		t.Fatalf("device forgotten after a restart: %v", err)
	}
	send("home/devices/lennox/info", nil)
	if h.Has("lennox") {
		t.Fatal("device still listed after removal")
	}
}

func TestSkipsBadMessages(t *testing.T) {
	st, err := store.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	h, _ := New(context.Background(), st)
	for topic, body := range map[string]string{
		"home/devices/a/state":   "{",
		"home/devices/a/info":    "{}",
		"home/devices/a/history": `{"time":1}`,
		"home/devices/a/other":   "1",
		"home/devices/A b/state": `{"time":1}`,
		"elsewhere":              "1",
	} {
		if h.handle(context.Background(), topic, []byte(body)) == nil {
			t.Errorf("accepted %s %s", topic, body)
		}
	}
}
