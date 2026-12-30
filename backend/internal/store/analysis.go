package store

import (
	"context"
	"database/sql"
	"sort"
	"time"
)

type Stat struct {
	Min   float64 `json:"min"`
	Max   float64 `json:"max"`
	Avg   float64 `json:"avg"`
	MinAt int64   `json:"minAt"`
	MaxAt int64   `json:"maxAt"`
}

// Stats returns the range of each metric since start, leaving out metrics without data.
func (s *Store) Stats(ctx context.Context, dev string, start int64) (map[string]Stat, error) {
	list, err := s.series(ctx, dev)
	if err != nil {
		return nil, err
	}
	out := map[string]Stat{}
	for _, x := range list {
		var min, max, avg sql.NullFloat64
		err := s.db.QueryRowContext(ctx, `SELECT min(value), max(value), avg(value) FROM samples WHERE series = ? AND time >= ?`, x.id, start).Scan(&min, &max, &avg)
		if err != nil {
			return nil, err
		}
		if !min.Valid {
			continue
		}
		st := Stat{Min: min.Float64, Max: max.Float64, Avg: avg.Float64}
		const at = `SELECT max(time) FROM samples WHERE series = ? AND time >= ? AND value = ?`
		if err := s.db.QueryRowContext(ctx, at, x.id, start, st.Min).Scan(&st.MinAt); err != nil {
			return nil, err
		}
		if err := s.db.QueryRowContext(ctx, at, x.id, start, st.Max).Scan(&st.MaxAt); err != nil {
			return nil, err
		}
		out[x.metric] = st
	}
	return out, nil
}

// Point is one chart step: the time and the value of each metric.
type Point map[string]float64

// Series returns chart steps, oldest first. Particles use the highest value so
// short spikes stay visible; everything else uses the average.
func (s *Store) Series(ctx context.Context, dev string, start, step int64) ([]Point, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT time / ?1 * ?1 AS t, metric, iif(metric IN ('pm25', 'pm10'), max(value), avg(value))
		FROM samples JOIN series ON series.id = samples.series
		WHERE device = ?2 AND time >= ?3 GROUP BY t, metric ORDER BY t`, step, dev, start)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Point{}
	for rows.Next() {
		var t int64
		var metric string
		var v float64
		if err := rows.Scan(&t, &metric, &v); err != nil {
			return nil, err
		}
		if n := len(out); n == 0 || out[n-1]["time"] != float64(t) {
			out = append(out, Point{"time": float64(t)})
		}
		out[len(out)-1][metric] = v
	}
	return out, rows.Err()
}

// Devices report every minute. A longer silence doesn't count as running.
const longestRun = 120

// RunTime returns for how many seconds since start each on/off metric was on.
func (s *Store) RunTime(ctx context.Context, dev string, start int64) (map[string]int64, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT metric, sum(iif(value = 1, min(next - time, ?), 0)) FROM (
			SELECT metric, time, value, lead(time, 1, time + 60) OVER (PARTITION BY metric ORDER BY time) AS next
			FROM samples JOIN series ON series.id = samples.series
			WHERE device = ? AND metric IN ('heating', 'cooling') AND time >= ?
		) GROUP BY metric`, longestRun, dev, start)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]int64{}
	for rows.Next() {
		var metric string
		var n int64
		if err := rows.Scan(&metric, &n); err != nil {
			return nil, err
		}
		out[metric] = n
	}
	return out, rows.Err()
}

// Spike is a stretch of time when a metric stayed above its limit.
type Spike struct {
	Metric string  `json:"metric"`
	Start  int64   `json:"start"`
	End    int64   `json:"end"`
	Peak   float64 `json:"peak"`
	PeakAt int64   `json:"peakAt"`
}

// Limits a reading must pass to count as a spike.
const (
	PM25Limit = 35
	CO2Limit  = 1000
)

// spikeGap joins spikes that dip below the limit only briefly.
const spikeGap = 15 * 60

// Spikes lists spikes since start, newest first.
func (s *Store) Spikes(ctx context.Context, dev string, start int64) ([]Spike, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT metric, time, value FROM samples JOIN series ON series.id = samples.series
		WHERE device = ? AND time >= ? AND (metric = 'pm25' AND value > ? OR metric = 'co2' AND value > ?)
		ORDER BY metric, time`, dev, start, PM25Limit, CO2Limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Spike{}
	for rows.Next() {
		var metric string
		var t int64
		var v float64
		if err := rows.Scan(&metric, &t, &v); err != nil {
			return nil, err
		}
		n := len(out)
		if n == 0 || out[n-1].Metric != metric || t-out[n-1].End > spikeGap {
			out = append(out, Spike{metric, t, t, v, t})
			continue
		}
		last := &out[n-1]
		last.End = t
		if v > last.Peak {
			last.Peak, last.PeakAt = v, t
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Start > out[j].Start })
	return out, rows.Err()
}

// DayPart averages one quarter of a day. Part 0 starts at midnight.
type DayPart struct {
	Day    string             `json:"day"`
	Part   int                `json:"part"`
	Values map[string]float64 `json:"values"`
}

// slot is the largest step that fits every time zone's offset.
const slot = 15 * 60

// DayParts averages the last days in four parts each, in the given time zone.
func (s *Store) DayParts(ctx context.Context, dev string, now time.Time, days int) ([]DayPart, error) {
	y, m, d := now.Date()
	start := time.Date(y, m, d-days+1, 0, 0, 0, 0, now.Location())
	rows, err := s.db.QueryContext(ctx, `
		SELECT time / ?1 * ?1 AS t, metric, sum(value), count(*)
		FROM samples JOIN series ON series.id = samples.series
		WHERE device = ?2 AND time >= ?3 GROUP BY t, metric ORDER BY t`, slot, dev, start.Unix())
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []DayPart{}
	counts := map[string]float64{}
	flush := func() {
		if n := len(out); n > 0 {
			for metric, c := range counts {
				out[n-1].Values[metric] /= c
			}
		}
		clear(counts)
	}
	for rows.Next() {
		var t int64
		var metric string
		var sum, count float64
		if err := rows.Scan(&t, &metric, &sum, &count); err != nil {
			return nil, err
		}
		local := time.Unix(t, 0).In(now.Location())
		day, part := local.Format("2006-01-02"), local.Hour()/6
		if n := len(out); n == 0 || out[n-1].Day != day || out[n-1].Part != part {
			flush()
			out = append(out, DayPart{Day: day, Part: part, Values: map[string]float64{}})
		}
		out[len(out)-1].Values[metric] += sum
		counts[metric] += count
	}
	flush()
	return out, rows.Err()
}
