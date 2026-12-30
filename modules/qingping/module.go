package main

import (
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"log"
	"os"
	"slices"
	"time"
)

const (
	moduleID = "qingping"
	// History is stored under this id, so it must never change
	deviceID = "qingping"

	statusTopic  = "home/modules/" + moduleID + "/status"
	infoTopic    = "home/devices/" + deviceID + "/info"
	stateTopic   = "home/devices/" + deviceID + "/state"
	historyTopic = "home/devices/" + deviceID + "/history"

	pollEvery = time.Minute
	// The sensor reports once a minute, so three hours fit in one history page.
	window = 3 * 60 * 60
	// Stop looking for older readings after this many empty windows (two days).
	emptyLimit = 16
	// Wait between history requests, to go easy on the API.
	pace = 500 * time.Millisecond
)

type Reading struct {
	Time   int64              `json:"time"`
	Values map[string]float64 `json:"values"`
}

type Source interface {
	Latest(context.Context) (string, Reading, error)
	History(ctx context.Context, mac string, start, end int64) ([]Reading, error)
}

// Publisher returns once the broker has the message.
type Publisher interface {
	Publish(topic string, retained bool, payload []byte) error
}

// position is what the module has to remember between runs.
type position struct {
	Last   int64 `json:"last"`   // newest reading sent
	Before int64 `json:"before"` // the import continues before this time
	Done   bool  `json:"done"`   // the import is finished
}

type Module struct {
	src     Source
	pub     Publisher
	path    string
	pace    time.Duration
	metrics []string

	// Only the poll changes last, and only the import changes the rest
	pos  position
	lock chan struct{}
}

func NewModule(src Source, pub Publisher, path string) (*Module, error) {
	m := &Module{src: src, pub: pub, path: path, pace: pace, lock: make(chan struct{}, 1)}
	b, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return m, nil
	}
	if err != nil {
		return nil, err
	}
	return m, json.Unmarshal(b, &m.pos)
}

func (m *Module) update(change func(*position)) error {
	m.lock <- struct{}{}
	defer func() { <-m.lock }()
	change(&m.pos)
	b, err := json.Marshal(m.pos)
	if err != nil {
		return err
	}
	// Replacing the file in one step keeps it whole if the power goes out
	if err := os.WriteFile(m.path+".new", b, 0o644); err != nil {
		return err
	}
	return os.Rename(m.path+".new", m.path)
}

func (m *Module) Run(ctx context.Context) {
	importing := false
	tick := time.NewTicker(pollEvery)
	defer tick.Stop()
	for {
		mac, err := m.poll(ctx)
		if err != nil {
			log.Printf("Sensor: %v", err)
		} else if !importing {
			importing = true
			go m.importOlder(ctx, mac)
		}
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
	}
}

// poll sends the newest reading, first sending any missed since the last one.
func (m *Module) poll(ctx context.Context) (string, error) {
	mac, r, err := m.src.Latest(ctx)
	if err != nil {
		return "", err
	}
	if err := m.sendInfo(r); err != nil {
		return "", err
	}
	if last := m.pos.Last; last != 0 && r.Time-last > 90 {
		for t := last + 1; t < r.Time; t += window {
			rs, err := m.src.History(ctx, mac, t, min(t+window-1, r.Time))
			if err != nil {
				return "", err
			}
			if err := m.sendHistory(rs); err != nil {
				return "", err
			}
			if !sleep(ctx, m.pace) {
				return "", ctx.Err()
			}
		}
	}
	if r.Time == m.pos.Last {
		return mac, nil
	}
	b, err := json.Marshal(struct {
		Reading
		Online bool `json:"online"`
	}{r, true})
	if err != nil {
		return "", err
	}
	if err := m.pub.Publish(stateTopic, true, b); err != nil {
		return "", err
	}
	return mac, m.update(func(p *position) { p.Last = r.Time })
}

// sendInfo describes the sensor, and again when it measures something new.
func (m *Module) sendInfo(r Reading) error {
	metrics := slices.Clone(m.metrics)
	for _, key := range []string{"temperature", "humidity", "co2", "pm25", "pm10", "battery"} {
		if _, ok := r.Values[key]; ok && !slices.Contains(metrics, key) {
			metrics = append(metrics, key)
		}
	}
	if len(metrics) == len(m.metrics) {
		return nil
	}
	b, err := json.Marshal(map[string]any{
		"version": 1, "module": moduleID, "name": "Air sensor", "expireAfter": 300, "metrics": metrics,
	})
	if err != nil {
		return err
	}
	if err := m.pub.Publish(infoTopic, true, b); err != nil {
		return err
	}
	m.metrics = metrics
	return nil
}

func (m *Module) sendHistory(rs []Reading) error {
	for part := range slices.Chunk(rs, pageSize) {
		b, err := json.Marshal(part)
		if err != nil {
			return err
		}
		if err := m.pub.Publish(historyTopic, false, b); err != nil {
			return err
		}
	}
	return nil
}

// importOlder walks back in time until Qingping has nothing more. Its position
// is saved, so a restart continues instead of starting over.
func (m *Module) importOlder(ctx context.Context, mac string) {
	if m.pos.Done {
		return
	}
	before := m.pos.Before
	if before == 0 {
		before = time.Now().Unix()
	}
	log.Println("Importing past readings")
	total, empty, wait := 0, 0, m.pace
	for empty < emptyLimit {
		rs, err := m.src.History(ctx, mac, before-window, before-1)
		if err == nil {
			err = m.sendHistory(rs)
		}
		if err != nil {
			log.Printf("Import: %v", err)
			wait = min(max(wait*2, 5*time.Second), 5*time.Minute)
		} else {
			wait = m.pace
			total += len(rs)
			before -= window
			if len(rs) == 0 {
				empty++
			} else {
				empty = 0
				if err := m.update(func(p *position) { p.Before = before }); err != nil {
					log.Printf("Import: %v", err)
				}
			}
		}
		if !sleep(ctx, wait) {
			return
		}
	}
	if err := m.update(func(p *position) { p.Done = true }); err != nil {
		log.Printf("Import: %v", err)
	}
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
