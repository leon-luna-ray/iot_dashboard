// Package store keeps the samples of every device in SQLite. Temperatures are
// Celsius and times are Unix seconds.
package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"iot_dashboard/internal/device"

	_ "modernc.org/sqlite"
)

type Store struct{ db *sql.DB }

const tables = `
	CREATE TABLE IF NOT EXISTS meta (key TEXT PRIMARY KEY, value INTEGER NOT NULL);
	CREATE TABLE IF NOT EXISTS devices (id TEXT PRIMARY KEY, info TEXT NOT NULL);
	CREATE TABLE IF NOT EXISTS series (
		id INTEGER PRIMARY KEY, device TEXT NOT NULL, metric TEXT NOT NULL, UNIQUE (device, metric)
	);
	CREATE TABLE IF NOT EXISTS samples (
		series INTEGER NOT NULL, time INTEGER NOT NULL, value REAL NOT NULL, PRIMARY KEY (series, time)
	) WITHOUT ROWID;`

func Open(dir string) (*Store, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	dsn := "file:" + filepath.Join(dir, "readings.db") + "?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)&_pragma=synchronous(NORMAL)&_txlock=immediate"
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	s := &Store{db}
	if _, err = db.Exec(tables); err == nil {
		err = s.moveHistory(context.Background())
	}
	if err != nil {
		db.Close()
		return nil, fmt.Errorf("open database: %w", err)
	}
	return s, nil
}

func (s *Store) Close() error { return s.db.Close() }

// SaveDevice remembers a device, so it is still listed after a restart.
func (s *Store) SaveDevice(ctx context.Context, id string, info device.Info) error {
	return saveDevice(ctx, s.db, id, info)
}

type execer interface {
	ExecContext(context.Context, string, ...any) (sql.Result, error)
}

func saveDevice(ctx context.Context, db execer, id string, info device.Info) error {
	b, err := json.Marshal(info)
	if err != nil {
		return err
	}
	_, err = db.ExecContext(ctx, `INSERT INTO devices VALUES (?, ?) ON CONFLICT(id) DO UPDATE SET info = excluded.info`, id, string(b))
	return err
}

// ForgetDevice stops listing a device. Its samples stay.
func (s *Store) ForgetDevice(ctx context.Context, id string) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM devices WHERE id = ?`, id)
	return err
}

func (s *Store) Devices(ctx context.Context) (map[string]device.Info, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, info FROM devices`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]device.Info{}
	for rows.Next() {
		var id, raw string
		if err := rows.Scan(&id, &raw); err != nil {
			return nil, err
		}
		info, err := device.ParseInfo([]byte(raw))
		if err != nil {
			return nil, fmt.Errorf("device %s: %w", id, err)
		}
		out[id] = info
	}
	return out, rows.Err()
}

// Save adds samples, ignoring ones already stored. It returns how many values were new.
func (s *Store) Save(ctx context.Context, dev string, list ...device.Sample) (int64, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	ids := map[string]int64{}
	var added int64
	for _, x := range list {
		for metric, v := range x.Values {
			id, ok := ids[metric]
			if !ok {
				if id, err = seriesID(ctx, tx, dev, metric); err != nil {
					return 0, err
				}
				ids[metric] = id
			}
			res, err := tx.ExecContext(ctx, `INSERT OR IGNORE INTO samples VALUES (?,?,?)`, id, x.Time, v)
			if err != nil {
				return 0, err
			}
			n, _ := res.RowsAffected()
			added += n
		}
	}
	return added, tx.Commit()
}

func seriesID(ctx context.Context, tx *sql.Tx, dev, metric string) (id int64, err error) {
	if _, err = tx.ExecContext(ctx, `INSERT OR IGNORE INTO series (device, metric) VALUES (?, ?)`, dev, metric); err != nil {
		return
	}
	err = tx.QueryRowContext(ctx, `SELECT id FROM series WHERE device = ? AND metric = ?`, dev, metric).Scan(&id)
	return
}

type series struct {
	id     int64
	metric string
}

func (s *Store) series(ctx context.Context, dev string) ([]series, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, metric FROM series WHERE device = ? ORDER BY id`, dev)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []series
	for rows.Next() {
		var x series
		if err := rows.Scan(&x.id, &x.metric); err != nil {
			return nil, err
		}
		out = append(out, x)
	}
	return out, rows.Err()
}

// Latest returns the newest sample, or nil when there are none.
func (s *Store) Latest(ctx context.Context, dev string) (*device.Sample, error) {
	list, err := s.series(ctx, dev)
	if err != nil {
		return nil, err
	}
	out := device.Sample{Values: map[string]float64{}}
	for _, x := range list {
		var t int64
		var v float64
		err := s.db.QueryRowContext(ctx, `SELECT time, value FROM samples WHERE series = ? ORDER BY time DESC LIMIT 1`, x.id).Scan(&t, &v)
		if errors.Is(err, sql.ErrNoRows) {
			continue
		}
		if err != nil {
			return nil, err
		}
		if t > out.Time {
			out = device.Sample{Time: t, Values: map[string]float64{}}
		}
		if t == out.Time {
			out.Values[x.metric] = v
		}
	}
	if out.Time == 0 {
		return nil, nil
	}
	return &out, nil
}

// Near returns the value of each metric closest to t, leaving out those with none within the window.
func (s *Store) Near(ctx context.Context, dev string, t int64, window time.Duration) (map[string]float64, error) {
	list, err := s.series(ctx, dev)
	if err != nil {
		return nil, err
	}
	w := int64(window.Seconds())
	out := map[string]float64{}
	for _, x := range list {
		var v float64
		err := s.db.QueryRowContext(ctx, `SELECT value FROM samples
			WHERE series = ? AND time BETWEEN ? AND ? ORDER BY abs(time - ?) LIMIT 1`, x.id, t-w, t+w, t).Scan(&v)
		if errors.Is(err, sql.ErrNoRows) {
			continue
		}
		if err != nil {
			return nil, err
		}
		out[x.metric] = v
	}
	return out, nil
}

// Metrics lists the metrics a device has samples for.
func (s *Store) Metrics(ctx context.Context, dev string) ([]string, error) {
	list, err := s.series(ctx, dev)
	out := make([]string, len(list))
	for i, x := range list {
		out[i] = x.metric
	}
	return out, err
}

// Each calls fn for every sample of a device, oldest first.
func (s *Store) Each(ctx context.Context, dev string, fn func(device.Sample) error) error {
	rows, err := s.db.QueryContext(ctx, `SELECT time, metric, value FROM samples JOIN series ON series.id = samples.series
		WHERE device = ? ORDER BY time`, dev)
	if err != nil {
		return err
	}
	defer rows.Close()
	var cur device.Sample
	for rows.Next() {
		var t int64
		var metric string
		var v float64
		if err := rows.Scan(&t, &metric, &v); err != nil {
			return err
		}
		if t != cur.Time {
			if cur.Time != 0 {
				if err := fn(cur); err != nil {
					return err
				}
			}
			cur = device.Sample{Time: t, Values: map[string]float64{}}
		}
		cur.Values[metric] = v
	}
	if err := rows.Err(); err != nil {
		return err
	}
	if cur.Time != 0 {
		return fn(cur)
	}
	return nil
}
