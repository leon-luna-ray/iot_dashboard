// Package collector copies readings from Qingping into the store: new ones
// every minute, missed ones after downtime, and older ones on first run.
package collector

import (
	"context"
	"log"
	"sync"
	"time"

	"iot_dashboard/internal/store"
)

const (
	pollEvery = time.Minute
	// The sensor reports once a minute, so three hours fit in one history page.
	window = 3 * 60 * 60
	// Stop looking for older readings after this many empty windows (two days).
	emptyLimit = 16
	// Wait between history requests, to go easy on the API.
	pace = 500 * time.Millisecond

	metaBefore = "import_before"
	metaDone   = "import_done"
)

type Source interface {
	Configured() bool
	Latest(context.Context) (string, store.Reading, error)
	History(ctx context.Context, mac string, start, end int64) ([]store.Reading, error)
}

type Collector struct {
	src   Source
	store *store.Store

	mu   sync.Mutex
	subs map[chan struct{}]struct{}
}

func New(src Source, st *store.Store) *Collector {
	return &Collector{src: src, store: st, subs: map[chan struct{}]struct{}{}}
}

// Subscribe returns a channel that gets a signal when new readings are stored.
func (c *Collector) Subscribe() (<-chan struct{}, func()) {
	ch := make(chan struct{}, 1)
	c.mu.Lock()
	c.subs[ch] = struct{}{}
	c.mu.Unlock()
	return ch, func() {
		c.mu.Lock()
		delete(c.subs, ch)
		c.mu.Unlock()
	}
}

// Notify tells subscribers that there is something new to show.
func (c *Collector) Notify() {
	c.mu.Lock()
	defer c.mu.Unlock()
	for ch := range c.subs {
		select {
		case ch <- struct{}{}:
		default:
		}
	}
}

func (c *Collector) Run(ctx context.Context) {
	if !c.src.Configured() {
		log.Println("No sensor credentials set, showing zeros")
		return
	}
	importing := false
	tick := time.NewTicker(pollEvery)
	defer tick.Stop()
	for {
		mac, err := c.poll(ctx)
		if err != nil {
			log.Printf("Sensor: %v", err)
		} else if !importing {
			importing = true
			go c.importOlder(ctx, mac)
		}
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
	}
}

// poll stores the newest reading, first fetching any missed since the last one.
func (c *Collector) poll(ctx context.Context) (string, error) {
	mac, r, err := c.src.Latest(ctx)
	if err != nil {
		return "", err
	}
	last, err := c.store.Latest(ctx)
	if err != nil {
		return "", err
	}
	if last != nil && r.Time-last.Time > 90 {
		for t := last.Time + 1; t < r.Time; t += window {
			rs, err := c.src.History(ctx, mac, t, min(t+window-1, r.Time))
			if err != nil {
				return "", err
			}
			if _, err := c.store.Save(ctx, rs...); err != nil {
				return "", err
			}
			if !sleep(ctx, pace) {
				return "", ctx.Err()
			}
		}
	}
	n, err := c.store.Save(ctx, r)
	if err != nil {
		return "", err
	}
	if n > 0 {
		c.Notify()
	}
	return mac, nil
}

// importOlder walks back in time until Qingping has nothing more. Its position
// is saved, so a restart continues instead of starting over.
func (c *Collector) importOlder(ctx context.Context, mac string) {
	if done, err := c.store.Meta(ctx, metaDone); err != nil || done == 1 {
		return
	}
	before, err := c.store.Meta(ctx, metaBefore)
	if err != nil {
		log.Printf("Import: %v", err)
		return
	}
	if before == 0 {
		before = time.Now().Unix()
	}
	log.Println("Importing past readings")
	var total int64
	empty, wait := 0, pace
	for step := 1; empty < emptyLimit; step++ {
		rs, err := c.src.History(ctx, mac, before-window, before-1)
		if err == nil {
			var n int64
			n, err = c.store.Save(ctx, rs...)
			total += n
		}
		if err != nil {
			log.Printf("Import: %v", err)
			wait = min(max(wait*2, 5*time.Second), 5*time.Minute)
		} else {
			wait = pace
			before -= window
			if len(rs) == 0 {
				empty++
			} else {
				empty = 0
				if err := c.store.SetMeta(ctx, metaBefore, before); err != nil {
					log.Printf("Import: %v", err)
				}
			}
			if step%20 == 0 {
				c.Notify()
			}
		}
		if !sleep(ctx, wait) {
			return
		}
	}
	if err := c.store.SetMeta(ctx, metaDone, 1); err != nil {
		log.Printf("Import: %v", err)
	}
	c.Notify()
	log.Printf("Imported %d past readings", total)
}

func sleep(ctx context.Context, d time.Duration) bool {
	select {
	case <-ctx.Done():
		return false
	case <-time.After(d):
		return true
	}
}
