package collector

import (
	"context"
	"testing"
	"time"

	"iot_dashboard/internal/store"
)

type fake struct {
	latest int64
	calls  int
}

func (f *fake) Configured() bool { return true }
func (f *fake) Latest(context.Context) (string, store.Reading, error) {
	return "mac", store.Reading{Time: f.latest}, nil
}
func (f *fake) History(_ context.Context, _ string, start, end int64) ([]store.Reading, error) {
	f.calls++
	var out []store.Reading
	for t := (start + 59) / 60 * 60; t <= end; t += 60 {
		out = append(out, store.Reading{Time: t})
	}
	return out, nil
}

func TestPollFillsGapAndNotifies(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	src := &fake{latest: 6000}
	c := New(src, st)
	ch, stop := c.Subscribe()
	defer stop()
	if _, err := c.poll(ctx); err != nil || src.calls != 0 {
		t.Fatalf("first poll: %v, %d history calls", err, src.calls)
	}
	src.latest = 6000 + 4*3600
	if _, err := c.poll(ctx); err != nil || src.calls != 2 {
		t.Fatalf("after downtime: %v, %d history calls; want 2", err, src.calls)
	}
	n := 0
	st.Each(ctx, 0, func(store.Reading) error { n++; return nil })
	if n != 241 {
		t.Fatalf("stored %d readings, want 241", n)
	}
	select {
	case <-ch:
	case <-time.After(time.Second):
		t.Fatal("no notification")
	}
}
