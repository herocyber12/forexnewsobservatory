package main

import (
	"context"
	"database/sql"
	"time"

	_ "modernc.org/sqlite"
)

type Store struct{ db *sql.DB }

const schema = `
CREATE TABLE IF NOT EXISTS events (
	id         INTEGER PRIMARY KEY AUTOINCREMENT,
	title      TEXT NOT NULL,
	country    TEXT NOT NULL,
	event_time INTEGER NOT NULL,          -- unix detik UTC
	impact     TEXT NOT NULL,
	forecast   TEXT NOT NULL DEFAULT '',
	previous   TEXT NOT NULL DEFAULT '',
	updated_at INTEGER NOT NULL,
	UNIQUE(title, country, event_time)
);
CREATE INDEX IF NOT EXISTS idx_events_time ON events(event_time);

CREATE TABLE IF NOT EXISTS notifications (
	event_id   INTEGER NOT NULL REFERENCES events(id) ON DELETE CASCADE,
	minutes    INTEGER NOT NULL,
	sent_at    INTEGER NOT NULL,
	PRIMARY KEY (event_id, minutes)
);
`

func OpenStore(path string) (*Store, error) {
	db, err := sql.Open("sqlite", "file:"+path+"?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)&_pragma=foreign_keys(1)")
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	if _, err := db.Exec(schema); err != nil {
		return nil, err
	}
	return &Store{db: db}, nil
}

func (s *Store) Close() error { return s.db.Close() }

func (s *Store) UpsertEvents(ctx context.Context, events []Event) (int, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	stmt, err := tx.PrepareContext(ctx, `
		INSERT INTO events (title, country, event_time, impact, forecast, previous, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(title, country, event_time) DO UPDATE SET
			impact=excluded.impact, forecast=excluded.forecast,
			previous=excluded.previous, updated_at=excluded.updated_at`)
	if err != nil {
		return 0, err
	}
	defer stmt.Close()
	now := time.Now().Unix()
	for _, e := range events {
		if _, err := stmt.ExecContext(ctx, e.Title, e.Country, e.Time.Unix(), e.Impact, e.Forecast, e.Previous, now); err != nil {
			return 0, err
		}
	}
	// Bersihkan data lama (> 30 hari) supaya DB tetap kecil.
	if _, err := tx.ExecContext(ctx, `DELETE FROM events WHERE event_time < ?`, time.Now().AddDate(0, 0, -30).Unix()); err != nil {
		return 0, err
	}
	return len(events), tx.Commit()
}

type StoredEvent struct {
	ID int64
	Event
}

// Upcoming: event dengan waktu rilis di rentang (now, now+within].
func (s *Store) Upcoming(ctx context.Context, now time.Time, within time.Duration) ([]StoredEvent, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, title, country, event_time, impact, forecast, previous
		FROM events WHERE event_time > ? AND event_time <= ?
		ORDER BY event_time, country, title`,
		now.Unix(), now.Add(within).Unix())
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []StoredEvent
	for rows.Next() {
		var e StoredEvent
		var ts int64
		if err := rows.Scan(&e.ID, &e.Title, &e.Country, &ts, &e.Impact, &e.Forecast, &e.Previous); err != nil {
			return nil, err
		}
		e.Time = time.Unix(ts, 0).UTC()
		out = append(out, e)
	}
	return out, rows.Err()
}

func (s *Store) WasSent(ctx context.Context, eventID int64, minutes int) (bool, error) {
	var x int
	err := s.db.QueryRowContext(ctx, `SELECT 1 FROM notifications WHERE event_id=? AND minutes=?`, eventID, minutes).Scan(&x)
	if err == sql.ErrNoRows {
		return false, nil
	}
	return err == nil, err
}

func (s *Store) MarkSent(ctx context.Context, eventIDs []int64, minutes int) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	now := time.Now().Unix()
	for _, id := range eventIDs {
		if _, err := tx.ExecContext(ctx, `INSERT OR IGNORE INTO notifications (event_id, minutes, sent_at) VALUES (?, ?, ?)`, id, minutes, now); err != nil {
			return err
		}
	}
	return tx.Commit()
}
