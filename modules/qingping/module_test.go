package main

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

type fakeSource struct {
	latest Reading
	oldest int64
	calls  int
}

func (f *fakeSource) Latest(context.Context) (string, Reading, error) { return "mac", f.latest, nil }
func (f *fakeSource) History(_ context.Context, _ string, start, end int64) ([]Reading, error) {
	f.calls++
	var out []Reading
	for t := max((start+59)/60*60, f.oldest); t <= end; t += 60 {
		out = append(out, Reading{t, map[string]float64{"co2": 1}})
	}
	return out, nil
}

type fakeBroker struct {
	sent map[string][][]byte
	fail bool
}

func (f *fakeBroker) Publish(topic string, retained bool, payload []byte) error {
	if f.fail {
		return errors.New("down")
	}
	if retained == (topic == historyTopic) {
		return errors.New("wrong retained flag")
	}
	f.sent[topic] = append(f.sent[topic], payload)
	return nil
}

func (f *fakeBroker) history(t *testing.T) (n int) {
	for _, b := range f.sent[historyTopic] {
		var part []Reading
		if err := json.Unmarshal(b, &part); err != nil || len(part) > pageSize {
			t.Fatalf("history message with %d readings, %v", len(part), err)
		}
		n += len(part)
	}
	return
}

func start(t *testing.T, src Source, path string) (*Module, *fakeBroker) {
	t.Helper()
	b := &fakeBroker{sent: map[string][][]byte{}}
	m, err := NewModule(src, b, path)
	if err != nil {
		t.Fatal(err)
	}
	m.pace = 0
	return m, b
}

func TestMessagesMatchTheExamples(t *testing.T) {
	src := &fakeSource{latest: Reading{1798604074, map[string]float64{"temperature": 21.1, "humidity": 41, "co2": 700, "pm25": 6, "pm10": 9, "battery": 88}}}
	m, b := start(t, src, filepath.Join(t.TempDir(), "p"))
	for range 2 {
		if _, err := m.poll(context.Background()); err != nil {
			t.Fatal(err)
		}
	}
	for topic, name := range map[string]string{infoTopic: "qingping-info.json", stateTopic: "qingping-state.json"} {
		file, err := os.ReadFile("../examples/" + name)
		if err != nil {
			t.Fatal(err)
		}
		if len(b.sent[topic]) != 1 {
			t.Fatalf("%s sent %d times, want 1", topic, len(b.sent[topic]))
		}
		var want, got any
		json.Unmarshal(file, &want)
		json.Unmarshal(b.sent[topic][0], &got)
		if !reflect.DeepEqual(want, got) {
			t.Errorf("%s: got %v, want %v", name, got, want)
		}
	}
}

func TestPollFillsGapAfterRestart(t *testing.T) {
	ctx, path := context.Background(), filepath.Join(t.TempDir(), "p")
	src := &fakeSource{latest: Reading{Time: 6000}}
	m, _ := start(t, src, path)
	if _, err := m.poll(ctx); err != nil || src.calls != 0 {
		t.Fatalf("first poll: %v, %d history calls", err, src.calls)
	}
	src.latest.Time += 4 * 3600
	m, b := start(t, src, path)
	b.fail = true
	if _, err := m.poll(ctx); err == nil {
		t.Fatal("no error while the broker is down")
	}
	b.fail = false
	if _, err := m.poll(ctx); err != nil || b.history(t) != 240 {
		t.Fatalf("after downtime: %v, %d readings; want 240", err, b.history(t))
	}
}

func TestImportStopsAndIsNotRepeated(t *testing.T) {
	path := filepath.Join(t.TempDir(), "p")
	src := &fakeSource{}
	m, b := start(t, src, path)
	m.pos.Before = 10_000_000
	src.oldest = 10_000_000 - 2*window
	m.importOlder(context.Background(), "mac")
	if n := b.history(t); n != 2*window/60 || !m.pos.Done {
		t.Fatalf("imported %d readings, done %v", n, m.pos.Done)
	}
	src.calls = 0
	m, _ = start(t, src, path)
	m.importOlder(context.Background(), "mac")
	if src.calls != 0 {
		t.Fatal("imported again after a restart")
	}
}
