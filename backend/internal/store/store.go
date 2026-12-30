// Package store keeps sensor readings in SQLite. Temperatures are Celsius and
// times are Unix seconds.
package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	_ "modernc.org/sqlite"
)

type Reading struct {
	Time        int64    `json:"time"`
	Temperature *float64 `json:"temperature"`
	Humidity    *float64 `json:"humidity"`
	CO2         *float64 `json:"co2"`
	PM25        *float64 `json:"pm25"`
	PM10        *float64 `json:"pm10"`
	Battery     *float64 `json:"battery"`
}

// Metrics are the columns that can be charted. Only these names reach SQL.
var Metrics = []string{"temperature", "humidity", "co2", "pm25", "pm10"}

type Store struct{ db *sql.DB }

func Open(dir string) (*Store, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	dsn := "file:" + filepath.Join(dir, "readings.db") + "?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)&_pragma=synchronous(NORMAL)"
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS readings (
			time INTEGER PRIMARY KEY,
			temperature REAL, humidity REAL, co2 REAL, pm25 REAL, pm10 REAL, battery REAL
		);
		CREATE TABLE IF NOT EXISTS meta (key TEXT PRIMARY KEY, value INTEGER NOT NULL);` + thermostatTable)
	if err != nil {
		db.Close()
		return nil, fmt.Errorf("open database: %w", err)
	}
	return &Store{db}, nil
}

func (s *Store) Close() error { return s.db.Close() }

// Save adds readings, ignoring ones already stored. It returns how many were new.
func (s *Store) Save(ctx context.Context, rs ...Reading) (int64, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	var added int64
	for _, r := range rs {
		res, err := tx.ExecContext(ctx, `INSERT OR IGNORE INTO readings VALUES (?,?,?,?,?,?,?)`,
			r.Time, r.Temperature, r.Humidity, r.CO2, r.PM25, r.PM10, r.Battery)
		if err != nil {
			return 0, err
		}
		n, _ := res.RowsAffected()
		added += n
	}
	return added, tx.Commit()
}

const columns = `time, temperature, humidity, co2, pm25, pm10, battery`

func scan(row interface{ Scan(...any) error }) (r Reading, err error) {
	err = row.Scan(&r.Time, &r.Temperature, &r.Humidity, &r.CO2, &r.PM25, &r.PM10, &r.Battery)
	return
}

func one(row *sql.Row) (*Reading, error) {
	r, err := scan(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &r, nil
}

// Latest returns the newest reading, or nil when there are none.
func (s *Store) Latest(ctx context.Context) (*Reading, error) {
	return one(s.db.QueryRowContext(ctx, `SELECT `+columns+` FROM readings ORDER BY time DESC LIMIT 1`))
}

// Near returns the reading closest to t, or nil when none is within the window.
func (s *Store) Near(ctx context.Context, t int64, window time.Duration) (*Reading, error) {
	w := int64(window.Seconds())
	return one(s.db.QueryRowContext(ctx, `SELECT `+columns+` FROM readings
		WHERE time BETWEEN ? AND ? ORDER BY abs(time - ?) LIMIT 1`, t-w, t+w, t))
}

// Each calls fn for every reading from start on, oldest first.
func (s *Store) Each(ctx context.Context, start int64, fn func(Reading) error) error {
	rows, err := s.db.QueryContext(ctx, `SELECT `+columns+` FROM readings WHERE time >= ? ORDER BY time`, start)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		r, err := scan(rows)
		if err != nil {
			return err
		}
		if err := fn(r); err != nil {
			return err
		}
	}
	return rows.Err()
}

type Stat struct {
	Min   float64 `json:"min"`
	Max   float64 `json:"max"`
	Avg   float64 `json:"avg"`
	MinAt int64   `json:"minAt"`
	MaxAt int64   `json:"maxAt"`
}

// Stats returns the range of each metric since start, leaving out metrics without data.
func (s *Store) Stats(ctx context.Context, start int64) (map[string]Stat, error) {
	out := map[string]Stat{}
	for _, m := range Metrics {
		var min, max, avg sql.NullFloat64
		var st Stat
		err := s.db.QueryRowContext(ctx, `SELECT min(`+m+`), max(`+m+`), avg(`+m+`) FROM readings WHERE time >= ?`, start).Scan(&min, &max, &avg)
		if err != nil {
			return nil, err
		}
		if !min.Valid {
			continue
		}
		st.Min, st.Max, st.Avg = min.Float64, max.Float64, avg.Float64
		at := `SELECT time FROM readings WHERE time >= ? AND ` + m + ` = ? ORDER BY time DESC LIMIT 1`
		if err := s.db.QueryRowContext(ctx, at, start, st.Min).Scan(&st.MinAt); err != nil {
			return nil, err
		}
		if err := s.db.QueryRowContext(ctx, at, start, st.Max).Scan(&st.MaxAt); err != nil {
			return nil, err
		}
		out[m] = st
	}
	return out, nil
}

// Point holds one chart step. Particles use the highest value so short spikes
// stay visible; everything else uses the average.
type Point struct {
	Time        int64    `json:"time"`
	Temperature *float64 `json:"temperature"`
	Humidity    *float64 `json:"humidity"`
	CO2         *float64 `json:"co2"`
	PM25        *float64 `json:"pm25"`
	PM10        *float64 `json:"pm10"`
}

func (s *Store) Series(ctx context.Context, start, step int64) ([]Point, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT time / ?1 * ?1 AS t, avg(temperature), avg(humidity), avg(co2), max(pm25), max(pm10)
		FROM readings WHERE time >= ?2 GROUP BY t ORDER BY t`, step, start)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Point{}
	for rows.Next() {
		var p Point
		if err := rows.Scan(&p.Time, &p.Temperature, &p.Humidity, &p.CO2, &p.PM25, &p.PM10); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (s *Store) Meta(ctx context.Context, key string) (int64, error) {
	var v int64
	err := s.db.QueryRowContext(ctx, `SELECT value FROM meta WHERE key = ?`, key).Scan(&v)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, nil
	}
	return v, err
}

func (s *Store) SetMeta(ctx context.Context, key string, v int64) error {
	_, err := s.db.ExecContext(ctx, `INSERT INTO meta VALUES (?, ?) ON CONFLICT(key) DO UPDATE SET value = excluded.value`, key, v)
	return err
}
