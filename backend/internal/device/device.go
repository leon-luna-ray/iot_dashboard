// Package device defines the format that sensor modules use. The format is
// described in /modules/README.md.
package device

import (
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"time"
)

const (
	Version       = 1
	defaultExpiry = 300
	maxMetrics    = 50
	maxHistory    = 200
)

var (
	idPattern     = regexp.MustCompile(`^[a-z0-9-]{1,40}$`)
	metricPattern = regexp.MustCompile(`^[a-z][a-z0-9_]{0,31}$`)
)

type Metric struct {
	Key   string `json:"key"`
	Label string `json:"label"`
	Unit  string `json:"unit"`
}

// known metrics have a fixed name and unit, so a module only sends the key.
var known = map[string]Metric{
	"temperature": {"temperature", "Temperature", "°C"},
	"humidity":    {"humidity", "Humidity", "%"},
	"co2":         {"co2", "CO₂", "ppm"},
	"pm25":        {"pm25", "PM2.5", "µg/m³"},
	"pm10":        {"pm10", "PM10", "µg/m³"},
	"battery":     {"battery", "Battery", "%"},
	"heat_to":     {"heat_to", "Heat to", "°C"},
	"cool_to":     {"cool_to", "Cool to", "°C"},
	"heating":     {"heating", "Heating", ""},
	"cooling":     {"cooling", "Cooling", ""},
}

// UnmarshalJSON accepts the key of a known metric, or a new metric in full.
func (m *Metric) UnmarshalJSON(b []byte) error {
	var key string
	if json.Unmarshal(b, &key) == nil {
		k, ok := known[key]
		if !ok {
			return fmt.Errorf("metric %q needs a label and a unit", key)
		}
		*m = k
		return nil
	}
	type plain Metric
	if err := json.Unmarshal(b, (*plain)(m)); err != nil {
		return err
	}
	if k, ok := known[m.Key]; ok {
		*m = k
		return nil
	}
	if !ValidMetric(m.Key) || m.Label == "" {
		return fmt.Errorf("metric %q needs a valid key and a label", m.Key)
	}
	return nil
}

type Info struct {
	Version     int      `json:"version"`
	Module      string   `json:"module"`
	Name        string   `json:"name"`
	ExpireAfter int64    `json:"expireAfter"`
	Metrics     []Metric `json:"metrics"`
}

// Sample is what a device measured at one time.
type Sample struct {
	Time   int64              `json:"time"`
	Values map[string]float64 `json:"values"`
}

type State struct {
	Sample
	Online bool              `json:"online"`
	Text   map[string]string `json:"text"`
}

func ValidID(id string) bool { return idPattern.MatchString(id) }

// ValidMetric leaves out "time", which chart points use themselves.
func ValidMetric(key string) bool { return key != "time" && metricPattern.MatchString(key) }

func ParseInfo(b []byte) (i Info, err error) {
	if err = json.Unmarshal(b, &i); err != nil {
		return
	}
	switch {
	case i.Version != Version:
		err = fmt.Errorf("version %d is not supported", i.Version)
	case !ValidID(i.Module):
		err = fmt.Errorf("module %q is not a valid id", i.Module)
	case i.Name == "":
		err = errors.New("name is missing")
	case len(i.Metrics) == 0 || len(i.Metrics) > maxMetrics:
		err = fmt.Errorf("%d metrics, expected 1 to %d", len(i.Metrics), maxMetrics)
	}
	if i.ExpireAfter <= 0 {
		i.ExpireAfter = defaultExpiry
	}
	return
}

func ParseState(b []byte, now time.Time) (s State, err error) {
	if err = json.Unmarshal(b, &s); err == nil {
		err = s.check(now)
	}
	return
}

func ParseHistory(b []byte, now time.Time) (list []Sample, err error) {
	if err = json.Unmarshal(b, &list); err != nil {
		return
	}
	if len(list) > maxHistory {
		return nil, fmt.Errorf("%d samples, at most %d fit in one message", len(list), maxHistory)
	}
	for _, s := range list {
		if err = s.check(now); err != nil {
			return nil, err
		}
	}
	return
}

func (s Sample) check(now time.Time) error {
	// Milliseconds instead of seconds end up far in the future
	if s.Time <= 0 || s.Time > now.Add(time.Hour).Unix() {
		return fmt.Errorf("time %d is not a current time in seconds", s.Time)
	}
	for key := range s.Values {
		if !ValidMetric(key) {
			return fmt.Errorf("metric %q is not a valid key", key)
		}
	}
	return nil
}
