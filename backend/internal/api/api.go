package api

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"time"

	"iot_dashboard/internal/device"
	"iot_dashboard/internal/ingest"
	"iot_dashboard/internal/store"
)

type API struct {
	Store *store.Store
	Hub   *ingest.Hub
}

const day = 24 * time.Hour

// How far back each range goes, and the size of its chart steps.
var ranges = map[string]struct{ length, step time.Duration }{
	"24h": {day, 5 * time.Minute},
	"7d":  {7 * day, 30 * time.Minute},
	"30d": {30 * day, 2 * time.Hour},
}

func (a *API) Router() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v1/devices", a.devices)
	mux.HandleFunc("GET /api/v1/now", a.now)
	mux.HandleFunc("GET /api/v1/history", a.history)
	mux.HandleFunc("GET /api/v1/spikes", a.spikes)
	mux.HandleFunc("GET /api/v1/dayparts", a.dayParts)
	mux.HandleFunc("GET /api/v1/export.csv", a.export)
	mux.HandleFunc("GET /api/v1/stream", a.stream)
	return mux
}

func (a *API) devices(w http.ResponseWriter, r *http.Request) {
	list, err := a.Hub.Devices(r.Context())
	if fail(w, err) {
		return
	}
	send(w, list)
}

// now returns the last day's figures of a device, next to its live values in /devices.
func (a *API) now(w http.ResponseWriter, r *http.Request) {
	dev, ok := a.device(w, r)
	if !ok {
		return
	}
	since := time.Now().Add(-day).Unix()
	stats, err := a.Store.Stats(r.Context(), dev, since)
	if fail(w, err) {
		return
	}
	yesterday, err := a.Store.Near(r.Context(), dev, since, 15*time.Minute)
	if fail(w, err) {
		return
	}
	send(w, map[string]any{"stats": stats, "yesterday": yesterday})
}

func (a *API) history(w http.ResponseWriter, r *http.Request) {
	dev, ok := a.device(w, r)
	if !ok {
		return
	}
	rg, ok := ranges[r.URL.Query().Get("range")]
	if !ok {
		http.Error(w, "range must be 24h, 7d or 30d", http.StatusBadRequest)
		return
	}
	end := time.Now()
	start := end.Add(-rg.length)
	step := int64(rg.step.Seconds())
	points, err := a.Store.Series(r.Context(), dev, start.Unix(), step)
	if fail(w, err) {
		return
	}
	stats, err := a.Store.Stats(r.Context(), dev, start.Unix())
	if fail(w, err) {
		return
	}
	run, err := a.Store.RunTime(r.Context(), dev, start.Unix())
	if fail(w, err) {
		return
	}
	send(w, map[string]any{
		"start": start.Unix(), "end": end.Unix(), "step": step, "points": points, "stats": stats, "runTime": run,
	})
}

func (a *API) spikes(w http.ResponseWriter, r *http.Request) {
	dev, ok := a.device(w, r)
	if !ok {
		return
	}
	rg, ok := ranges[r.URL.Query().Get("range")]
	if !ok {
		http.Error(w, "range must be 24h, 7d or 30d", http.StatusBadRequest)
		return
	}
	list, err := a.Store.Spikes(r.Context(), dev, time.Now().Add(-rg.length).Unix())
	if fail(w, err) {
		return
	}
	send(w, list)
}

func (a *API) dayParts(w http.ResponseWriter, r *http.Request) {
	dev, ok := a.device(w, r)
	if !ok {
		return
	}
	loc, err := time.LoadLocation(r.URL.Query().Get("tz"))
	if err != nil {
		http.Error(w, "unknown time zone", http.StatusBadRequest)
		return
	}
	list, err := a.Store.DayParts(r.Context(), dev, time.Now().In(loc), 30)
	if fail(w, err) {
		return
	}
	send(w, list)
}

func (a *API) export(w http.ResponseWriter, r *http.Request) {
	dev, ok := a.device(w, r)
	if !ok {
		return
	}
	metrics, err := a.Store.Metrics(r.Context(), dev)
	if fail(w, err) {
		return
	}
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s.csv"`, dev))
	c := csv.NewWriter(w)
	c.Write(append([]string{"time_utc"}, metrics...))
	err = a.Store.Each(r.Context(), dev, func(x device.Sample) error {
		row := []string{time.Unix(x.Time, 0).UTC().Format(time.RFC3339)}
		for _, m := range metrics {
			cell := ""
			if v, ok := x.Values[m]; ok {
				cell = strconv.FormatFloat(v, 'f', -1, 64)
			}
			row = append(row, cell)
		}
		return c.Write(row)
	})
	c.Flush()
	if err != nil {
		log.Printf("Export: %v", err)
	}
}

// device returns the device that a request asks for, or answers with an error.
func (a *API) device(w http.ResponseWriter, r *http.Request) (string, bool) {
	id := r.URL.Query().Get("device")
	if !a.Hub.Has(id) {
		http.Error(w, "unknown device", http.StatusNotFound)
		return "", false
	}
	return id, true
}

// stream tells the page when there is something new, using server-sent events.
func (a *API) stream(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming not supported", http.StatusInternalServerError)
		return
	}
	updates, stop := a.Hub.Subscribe()
	defer stop()
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-store")
	fmt.Fprint(w, ": connected\n\n")
	flusher.Flush()
	ping := time.NewTicker(30 * time.Second)
	defer ping.Stop()
	for {
		select {
		case <-r.Context().Done():
			return
		case <-updates:
			fmt.Fprint(w, "event: update\ndata: {}\n\n")
		case <-ping.C:
			fmt.Fprint(w, ": ping\n\n")
		}
		flusher.Flush()
	}
}

func send(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("Response: %v", err)
	}
}

func fail(w http.ResponseWriter, err error) bool {
	if err == nil {
		return false
	}
	log.Printf("Database: %v", err)
	http.Error(w, "database error", http.StatusInternalServerError)
	return true
}
