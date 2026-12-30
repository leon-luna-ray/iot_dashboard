package store

import (
	"context"
	"database/sql"
)

// Thermostat is what the thermostat measured and was set to at one time.
type Thermostat struct {
	Time        int64    `json:"time"`
	Temperature *float64 `json:"temperature"`
	Humidity    *float64 `json:"humidity"`
	HeatTo      *float64 `json:"heatTo"`
	CoolTo      *float64 `json:"coolTo"`
	Mode        string   `json:"mode"`
	Running     string   `json:"running"`
}

const thermostatTable = `
	CREATE TABLE IF NOT EXISTS thermostat (
		time INTEGER PRIMARY KEY,
		temperature REAL, humidity REAL, heat_to REAL, cool_to REAL,
		mode TEXT NOT NULL, running TEXT NOT NULL
	);`

// SaveThermostat keeps one row per minute, so rows can be counted as minutes.
func (s *Store) SaveThermostat(ctx context.Context, t Thermostat) error {
	_, err := s.db.ExecContext(ctx, `INSERT OR REPLACE INTO thermostat VALUES (?,?,?,?,?,?,?)`,
		t.Time/60*60, t.Temperature, t.Humidity, t.HeatTo, t.CoolTo, t.Mode, t.Running)
	return err
}

type ThermostatPoint struct {
	Time        int64    `json:"time"`
	Temperature *float64 `json:"temperature"`
	HeatTo      *float64 `json:"heatTo"`
	CoolTo      *float64 `json:"coolTo"`
}

func (s *Store) ThermostatSeries(ctx context.Context, start, step int64) ([]ThermostatPoint, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT time / ?1 * ?1 AS t, avg(temperature), avg(heat_to), avg(cool_to)
		FROM thermostat WHERE time >= ?2 GROUP BY t ORDER BY t`, step, start)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []ThermostatPoint{}
	for rows.Next() {
		var p ThermostatPoint
		if err := rows.Scan(&p.Time, &p.Temperature, &p.HeatTo, &p.CoolTo); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// RunTime returns how many seconds the system heated and cooled since start.
func (s *Store) RunTime(ctx context.Context, start int64) (heating, cooling int64, err error) {
	var h, c sql.NullInt64
	err = s.db.QueryRowContext(ctx, `SELECT sum(running = 'heating') * 60, sum(running = 'cooling') * 60
		FROM thermostat WHERE time >= ?`, start).Scan(&h, &c)
	return h.Int64, c.Int64, err
}
