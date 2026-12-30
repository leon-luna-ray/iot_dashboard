// Package ingest takes the messages of the sensor modules, saves their samples
// and tells open pages about them. It knows the format, not the brands.
package ingest

import (
	"context"
	"fmt"
	"log"
	"sort"
	"strings"
	"sync"
	"time"

	"iot_dashboard/internal/device"
	"iot_dashboard/internal/store"
)

// historyNotify limits how often a long import refreshes open pages.
const historyNotify = 10 * time.Second

type Hub struct {
	store *store.Store
	now   func() time.Time

	mu      sync.Mutex
	modules map[string]bool
	infos   map[string]device.Info
	states  map[string]device.State
	subs    map[chan struct{}]struct{}
	pending bool
}

// New returns a hub that starts with the devices seen before.
func New(ctx context.Context, st *store.Store) (*Hub, error) {
	infos, err := st.Devices(ctx)
	if err != nil {
		return nil, err
	}
	return &Hub{
		store: st, now: time.Now, infos: infos,
		modules: map[string]bool{}, states: map[string]device.State{}, subs: map[chan struct{}]struct{}{},
	}, nil
}

// Device is what the page needs to know about one device.
type Device struct {
	ID          string             `json:"id"`
	Name        string             `json:"name"`
	Metrics     []device.Metric    `json:"metrics"`
	ExpireAfter int64              `json:"expireAfter"`
	Online      bool               `json:"online"`
	Time        int64              `json:"time"`
	Values      map[string]float64 `json:"values"`
	Text        map[string]string  `json:"text"`
}

// Devices lists the devices by id. One that is offline has its last saved values.
func (h *Hub) Devices(ctx context.Context) ([]Device, error) {
	h.mu.Lock()
	out := []Device{}
	for id, info := range h.infos {
		s := h.states[id]
		out = append(out, Device{
			ID: id, Name: info.Name, Metrics: info.Metrics, ExpireAfter: info.ExpireAfter,
			Online: h.modules[info.Module] && s.Online && h.now().Unix()-s.Time < info.ExpireAfter,
			Time:   s.Time, Values: s.Values, Text: s.Text,
		})
	}
	h.mu.Unlock()
	for i := range out {
		if !out[i].Online {
			out[i].Text = nil
			out[i].Time, out[i].Values = 0, nil
			last, err := h.store.Latest(ctx, out[i].ID)
			if err != nil {
				return nil, err
			}
			if last != nil {
				out[i].Time, out[i].Values = last.Time, last.Values
			}
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}

func (h *Hub) Has(id string) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	_, ok := h.infos[id]
	return ok
}

// Subscribe returns a channel that gets a signal when there is something new to show.
func (h *Hub) Subscribe() (<-chan struct{}, func()) {
	ch := make(chan struct{}, 1)
	h.mu.Lock()
	h.subs[ch] = struct{}{}
	h.mu.Unlock()
	return ch, func() {
		h.mu.Lock()
		delete(h.subs, ch)
		h.mu.Unlock()
	}
}

func (h *Hub) notify() {
	h.mu.Lock()
	defer h.mu.Unlock()
	for ch := range h.subs {
		select {
		case ch <- struct{}{}:
		default:
		}
	}
}

func (h *Hub) notifyLater() {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.pending {
		return
	}
	h.pending = true
	time.AfterFunc(historyNotify, func() {
		h.mu.Lock()
		h.pending = false
		h.mu.Unlock()
		h.notify()
	})
}

// handle takes one message. Errors mean the message was skipped.
func (h *Hub) handle(ctx context.Context, topic string, payload []byte) error {
	parts := strings.Split(topic, "/")
	if len(parts) != 4 || parts[0] != "home" || !device.ValidID(parts[2]) {
		return fmt.Errorf("unknown topic")
	}
	id := parts[2]
	switch parts[1] + "/" + parts[3] {
	case "modules/status":
		h.mu.Lock()
		h.modules[id] = string(payload) == "online"
		h.mu.Unlock()
		h.notify()
		return nil
	case "devices/info":
		return h.info(ctx, id, payload)
	case "devices/state":
		return h.state(ctx, id, payload)
	case "devices/history":
		list, err := device.ParseHistory(payload, h.now())
		if err != nil {
			return err
		}
		n, err := h.store.Save(ctx, id, list...)
		if n > 0 {
			h.notifyLater()
		}
		return err
	}
	return fmt.Errorf("unknown topic")
}

func (h *Hub) info(ctx context.Context, id string, payload []byte) error {
	// An empty message is how MQTT removes a retained one
	if len(payload) == 0 {
		if err := h.store.ForgetDevice(ctx, id); err != nil {
			return err
		}
		h.mu.Lock()
		delete(h.infos, id)
		h.mu.Unlock()
		h.notify()
		return nil
	}
	info, err := device.ParseInfo(payload)
	if err != nil {
		return err
	}
	if err := h.store.SaveDevice(ctx, id, info); err != nil {
		return err
	}
	h.mu.Lock()
	h.infos[id] = info
	h.mu.Unlock()
	h.notify()
	return nil
}

func (h *Hub) state(ctx context.Context, id string, payload []byte) error {
	if len(payload) == 0 {
		h.mu.Lock()
		delete(h.states, id)
		h.mu.Unlock()
		return nil
	}
	s, err := device.ParseState(payload, h.now())
	if err != nil {
		return err
	}
	if s.Online {
		if _, err := h.store.Save(ctx, id, s.Sample); err != nil {
			return err
		}
	}
	h.mu.Lock()
	// The broker can hand over queued messages after a newer retained one
	current := h.states[id].Time <= s.Time
	if current {
		h.states[id] = s
	}
	h.mu.Unlock()
	if current {
		h.notify()
	}
	return nil
}

func (h *Hub) receive(ctx context.Context, topic string, payload []byte) {
	if err := h.handle(ctx, topic, payload); err != nil && ctx.Err() == nil {
		log.Printf("Skipped a message on %s: %v", topic, err)
	}
}
