package store

import (
	"context"
	"time"
)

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
func (s *Store) Spikes(ctx context.Context, start int64) ([]Spike, error) {
	out := []Spike{}
	open := map[string]int{}
	add := func(metric string, limit float64, t int64, v *float64) {
		if v == nil || *v <= limit {
			return
		}
		i, ok := open[metric]
		if !ok || t-out[i].End > spikeGap {
			open[metric] = len(out)
			out = append(out, Spike{metric, t, t, *v, t})
			return
		}
		out[i].End = t
		if *v > out[i].Peak {
			out[i].Peak, out[i].PeakAt = *v, t
		}
	}
	err := s.Each(ctx, start, func(r Reading) error {
		add("pm25", PM25Limit, r.Time, r.PM25)
		add("co2", CO2Limit, r.Time, r.CO2)
		return nil
	})
	for i, j := 0, len(out)-1; i < j; i, j = i+1, j-1 {
		out[i], out[j] = out[j], out[i]
	}
	return out, err
}

// DayPart averages the readings of one quarter of a day. Part 0 starts at midnight.
type DayPart struct {
	Day         string   `json:"day"`
	Part        int      `json:"part"`
	Temperature *float64 `json:"temperature"`
	Humidity    *float64 `json:"humidity"`
	CO2         *float64 `json:"co2"`
	PM25        *float64 `json:"pm25"`
	PM10        *float64 `json:"pm10"`
}

type mean struct {
	sum float64
	n   int
}

func (m *mean) add(v *float64) {
	if v != nil {
		m.sum += *v
		m.n++
	}
}

func (m mean) value() *float64 {
	if m.n == 0 {
		return nil
	}
	v := m.sum / float64(m.n)
	return &v
}

// DayParts averages the last days in four parts each, in the given time zone.
func (s *Store) DayParts(ctx context.Context, now time.Time, days int) ([]DayPart, error) {
	y, m, d := now.Date()
	start := time.Date(y, m, d-days+1, 0, 0, 0, 0, now.Location())
	out := []DayPart{}
	var cur [5]mean
	flush := func() {
		if n := len(out); n > 0 {
			p := &out[n-1]
			p.Temperature, p.Humidity, p.CO2, p.PM25, p.PM10 = cur[0].value(), cur[1].value(), cur[2].value(), cur[3].value(), cur[4].value()
		}
		cur = [5]mean{}
	}
	err := s.Each(ctx, start.Unix(), func(r Reading) error {
		t := time.Unix(r.Time, 0).In(now.Location())
		day, part := t.Format("2006-01-02"), t.Hour()/6
		if n := len(out); n == 0 || out[n-1].Day != day || out[n-1].Part != part {
			flush()
			out = append(out, DayPart{Day: day, Part: part})
		}
		for i, v := range []*float64{r.Temperature, r.Humidity, r.CO2, r.PM25, r.PM10} {
			cur[i].add(v)
		}
		return nil
	})
	flush()
	return out, err
}
