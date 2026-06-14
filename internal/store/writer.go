package store

import (
	"context"
	"time"
)

func (s *Store) writeLoop() {
	const batchSize = 200
	ticker := time.NewTicker(50 * time.Millisecond)
	defer ticker.Stop()

	buf := make([]Tick, 0, batchSize)
	flush := func() {
		if len(buf) == 0 {
			return
		}
		_ = s.insertBatch(buf)
		buf = buf[:0]
	}

	for {
		select {
		case <-s.done:
			flush()
			return
		case t, ok := <-s.ticks:
			if !ok {
				flush()
				return
			}
			buf = append(buf, t)
			if len(buf) >= batchSize {
				flush()
			}
		case <-ticker.C:
			flush()
		}
	}
}

func (s *Store) insertBatch(batch []Tick) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	stmt, err := tx.Prepare(`INSERT INTO price_ticks (exchange, symbol, price, recorded_at) VALUES (?, ?, ?, ?)`)
	if err != nil {
		_ = tx.Rollback()
		return err
	}
	defer stmt.Close()

	for _, t := range batch {
		ms := t.RecordedAt.UTC().UnixMilli()
		if _, err := stmt.Exec(t.Exchange, t.Symbol, t.Price, ms); err != nil {
			_ = tx.Rollback()
			return err
		}
	}
	return tx.Commit()
}

func (s *Store) maintenanceLoop() {
	s.runMaintenance()
	ticker := time.NewTicker(24 * time.Hour)
	defer ticker.Stop()
	for {
		select {
		case <-s.done:
			return
		case <-ticker.C:
			s.runMaintenance()
		}
	}
}

func (s *Store) runMaintenance() {
	cutoff := time.Now().UTC().Add(-retentionDays * 24 * time.Hour)
	if err := s.archiveAndPurge(context.Background(), cutoff); err != nil {
		// logged on startup in main if needed
		_ = err
	}
}
