// Package thermostat copies the thermostat's state into the store every minute.
// The state comes from the container in /thermostat, which talks to Lennox.
package thermostat

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"

	"iot_dashboard/internal/store"
)

const (
	pollEvery = time.Minute
	// While offline, look more often so the page recovers quickly.
	retryEvery = 10 * time.Second
)

// State is the last known state. The readings are empty while offline.
type State struct {
	Configured bool `json:"configured"`
	Online     bool `json:"online"`
	store.Thermostat
}

type Monitor struct {
	url    string
	store  *store.Store
	notify func()
	http   *http.Client

	mu    sync.Mutex
	state State
}

// New returns a monitor that calls notify when there is something new to show.
func New(url string, st *store.Store, notify func()) *Monitor {
	return &Monitor{url: url, store: st, notify: notify, http: &http.Client{Timeout: 10 * time.Second}}
}

func (m *Monitor) State() State {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.state
}

func (m *Monitor) Run(ctx context.Context) {
	if m.url == "" {
		return
	}
	var last string
	for {
		problem := ""
		if err := m.poll(ctx); err != nil && ctx.Err() == nil {
			problem = err.Error()
			if problem != last {
				log.Printf("Thermostat: %v", err)
			}
		}
		last = problem
		wait := retryEvery
		if m.State().Online {
			wait = pollEvery
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(wait):
		}
	}
}

func (m *Monitor) poll(ctx context.Context) error {
	before := m.State()
	next, err := m.fetch(ctx)
	if err != nil {
		// Keep showing the section, but not the old readings
		next = State{Configured: before.Configured}
	}
	if next.Online {
		next.Time = time.Now().Unix()
		if saveErr := m.store.SaveThermostat(ctx, next.Thermostat); saveErr != nil {
			err = saveErr
		}
	} else {
		next.Thermostat = store.Thermostat{}
	}
	m.mu.Lock()
	m.state = next
	m.mu.Unlock()
	if next.Online || next != before {
		m.notify()
	}
	return err
}

func (m *Monitor) fetch(ctx context.Context) (s State, err error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, m.url+"/state", nil)
	if err != nil {
		return
	}
	resp, err := m.http.Do(req)
	if err != nil {
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return s, fmt.Errorf("status %d", resp.StatusCode)
	}
	err = json.NewDecoder(resp.Body).Decode(&s)
	return
}
