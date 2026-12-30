package api

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"time"

	"iot_dashboard/internal/collector"
	"iot_dashboard/internal/store"
	"iot_dashboard/internal/thermostat"
)

type API struct {
	Store      *store.Store
	Collector  *collector.Collector
	Thermostat *thermostat.Monitor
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
	mux.HandleFunc("GET /api/v1/now", a.now)
	mux.HandleFunc("GET /api/v1/history", a.history)
	mux.HandleFunc("GET /api/v1/spikes", a.spikes)
	mux.HandleFunc("GET /api/v1/dayparts", a.dayParts)
	mux.HandleFunc("GET /api/v1/thermostat", a.thermostat)
	mux.HandleFunc("GET /api/v1/export.csv", a.export)
	mux.HandleFunc("GET /api/v1/stream", a.stream)
	return mux
}

func (a *API) now(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	t := time.Now()
	latest, err := a.Store.Latest(ctx)
	if fail(w, err) {
		return
	}
	stats, err := a.Store.Stats(ctx, t.Add(-day).Unix())
	if fail(w, err) {
		return
	}
	yesterday, err := a.Store.Near(ctx, t.Add(-day).Unix(), 15*time.Minute)
	if fail(w, err) {
		return
	}
	send(w, map[string]any{
		"reading": latest, "stats": stats, "yesterday": yesterday,
	})
}

func (a *API) history(w http.ResponseWriter, r *http.Request) {
	rg, ok := ranges[r.URL.Query().Get("range")]
	if !ok {
		http.Error(w, "range must be 24h, 7d or 30d", http.StatusBadRequest)
		return
	}
	end := time.Now()
	start := end.Add(-rg.length)
	points, err := a.Store.Series(r.Context(), start.Unix(), int64(rg.step.Seconds()))
	if fail(w, err) {
		return
	}
	stats, err := a.Store.Stats(r.Context(), start.Unix())
	if fail(w, err) {
		return
	}
	send(w, map[string]any{
		"start": start.Unix(), "end": end.Unix(), "step": int64(rg.step.Seconds()), "points": points, "stats": stats,
	})
}

func (a *API) spikes(w http.ResponseWriter, r *http.Request) {
	rg, ok := ranges[r.URL.Query().Get("range")]
	if !ok {
		http.Error(w, "range must be 24h, 7d or 30d", http.StatusBadRequest)
		return
	}
	list, err := a.Store.Spikes(r.Context(), time.Now().Add(-rg.length).Unix())
	if fail(w, err) {
		return
	}
	send(w, list)
}

func (a *API) dayParts(w http.ResponseWriter, r *http.Request) {
	loc, err := time.LoadLocation(r.URL.Query().Get("tz"))
	if err != nil {
		http.Error(w, "unknown time zone", http.StatusBadRequest)
		return
	}
	list, err := a.Store.DayParts(r.Context(), time.Now().In(loc), 30)
	if fail(w, err) {
		return
	}
	send(w, list)
}

func (a *API) thermostat(w http.ResponseWriter, r *http.Request) {
	rg, ok := ranges[r.URL.Query().Get("range")]
	if !ok {
		http.Error(w, "range must be 24h, 7d or 30d", http.StatusBadRequest)
		return
	}
	end := time.Now()
	start := end.Add(-rg.length)
	step := int64(rg.step.Seconds())
	points, err := a.Store.ThermostatSeries(r.Context(), start.Unix(), step)
	if fail(w, err) {
		return
	}
	heating, cooling, err := a.Store.RunTime(r.Context(), start.Unix())
	if fail(w, err) {
		return
	}
	send(w, map[string]any{
		"now": a.Thermostat.State(), "start": start.Unix(), "end": end.Unix(), "step": step,
		"points": points, "heating": heating, "cooling": cooling,
	})
}

func (a *API) export(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="home-air.csv"`)
	c := csv.NewWriter(w)
	c.Write([]string{"time_utc", "temperature_c", "humidity_percent", "co2_ppm", "pm25_ug_m3", "pm10_ug_m3", "battery_percent"})
	f := func(v *float64) string {
		if v == nil {
			return ""
		}
		return strconv.FormatFloat(*v, 'f', -1, 64)
	}
	err := a.Store.Each(r.Context(), 0, func(x store.Reading) error {
		return c.Write([]string{time.Unix(x.Time, 0).UTC().Format(time.RFC3339),
			f(x.Temperature), f(x.Humidity), f(x.CO2), f(x.PM25), f(x.PM10), f(x.Battery)})
	})
	c.Flush()
	if err != nil {
		log.Printf("Export: %v", err)
	}
}

// stream tells the page when new readings arrive, using server-sent events.
func (a *API) stream(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming not supported", http.StatusInternalServerError)
		return
	}
	updates, stop := a.Collector.Subscribe()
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
			fmt.Fprint(w, "event: reading\ndata: {}\n\n")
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
