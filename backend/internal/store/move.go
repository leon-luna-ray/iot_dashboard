package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"

	"iot_dashboard/internal/device"
)

const metaMoved = "history_moved"

// Before modules, each brand had its own table. The expressions turn a row into
// the values that the brand's module sends now.
var oldTables = []struct {
	table, device, info string
	metrics             [][2]string
}{
	{"readings", "qingping",
		`{"version":1,"module":"qingping","name":"Air sensor","metrics":["temperature","humidity","co2","pm25","pm10","battery"]}`,
		[][2]string{{"temperature", "temperature"}, {"humidity", "humidity"}, {"co2", "co2"}, {"pm25", "pm25"}, {"pm10", "pm10"}, {"battery", "battery"}}},
	{"thermostat", "lennox",
		`{"version":1,"module":"lennox","name":"Thermostat","metrics":["temperature","humidity","heat_to","cool_to","heating","cooling"]}`,
		[][2]string{{"temperature", "temperature"}, {"humidity", "humidity"}, {"heat_to", "heat_to"}, {"cool_to", "cool_to"},
			{"heating", "running = 'heating'"}, {"cooling", "running = 'cooling'"}}},
}

// moveHistory copies the old tables once. They stay as they were, so the
// previous version can still open the database.
func (s *Store) moveHistory(ctx context.Context) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var done int64
	err = tx.QueryRowContext(ctx, `SELECT value FROM meta WHERE key = ?`, metaMoved).Scan(&done)
	if err == nil {
		return nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	for _, old := range oldTables {
		var n int64
		if err := tx.QueryRowContext(ctx, `SELECT count(*) FROM sqlite_master WHERE type = 'table' AND name = ?`, old.table).Scan(&n); err != nil {
			return err
		}
		if n == 0 {
			continue
		}
		if err := tx.QueryRowContext(ctx, `SELECT count(*) FROM `+old.table).Scan(&n); err != nil {
			return err
		}
		if n == 0 {
			continue
		}
		info, err := device.ParseInfo([]byte(old.info))
		if err != nil {
			return err
		}
		if err := saveDevice(ctx, tx, old.device, info); err != nil {
			return err
		}
		for _, m := range old.metrics {
			id, err := seriesID(ctx, tx, old.device, m[0])
			if err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx, `INSERT OR IGNORE INTO samples SELECT ?, time, `+m[1]+` FROM `+old.table+` WHERE `+m[1]+` IS NOT NULL`, id); err != nil {
				return err
			}
			var want, got int64
			if err := tx.QueryRowContext(ctx, `SELECT count(`+m[1]+`) FROM `+old.table).Scan(&want); err != nil {
				return err
			}
			if err := tx.QueryRowContext(ctx, `SELECT count(*) FROM samples WHERE series = ?`, id).Scan(&got); err != nil {
				return err
			}
			if got != want {
				return fmt.Errorf("move %s %s: copied %d of %d values", old.table, m[0], got, want)
			}
		}
		log.Printf("Moved %d saved rows to %s", n, old.device)
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO meta VALUES (?, 1)`, metaMoved); err != nil {
		return err
	}
	return tx.Commit()
}
