package store

import (
	"compress/gzip"
	"context"
	"encoding/json"
	"os"
	"time"
)

type archivePayload struct {
	ExportedAt string       `json:"exportedAt"`
	Cutoff     string       `json:"cutoff"`
	Ticks      []archiveTick `json:"ticks"`
}

type archiveTick struct {
	Exchange   string  `json:"exchange"`
	Symbol     string  `json:"symbol"`
	Price      float64 `json:"price"`
	RecordedAt int64   `json:"recorded_at"`
}

func (s *Store) archiveAndPurge(ctx context.Context, cutoff time.Time) error {
	cutoffMs := cutoff.UTC().UnixMilli()

	rows, err := s.db.QueryContext(ctx, `
SELECT exchange, symbol, price, recorded_at
FROM price_ticks
WHERE recorded_at < ?
ORDER BY recorded_at`, cutoffMs)
	if err != nil {
		return err
	}
	defer rows.Close()

	var ticks []archiveTick
	for rows.Next() {
		var t archiveTick
		if err := rows.Scan(&t.Exchange, &t.Symbol, &t.Price, &t.RecordedAt); err != nil {
			return err
		}
		ticks = append(ticks, t)
	}
	if err := rows.Err(); err != nil {
		return err
	}

	if len(ticks) > 0 {
		if err := s.writeArchive(archivePayload{
			ExportedAt: time.Now().UTC().Format(time.RFC3339),
			Cutoff:     cutoff.UTC().Format(time.RFC3339),
			Ticks:      ticks,
		}); err != nil {
			return err
		}
	}

	if _, err := s.db.ExecContext(ctx, `DELETE FROM price_ticks WHERE recorded_at < ?`, cutoffMs); err != nil {
		return err
	}
	_, _ = s.db.ExecContext(ctx, `PRAGMA incremental_vacuum`)
	return nil
}

func (s *Store) writeArchive(payload archivePayload) error {
	tmp := s.archivePath + ".tmp"
	f, err := os.Create(tmp)
	if err != nil {
		return err
	}
	gw := gzip.NewWriter(f)
	enc := json.NewEncoder(gw)
	if err := enc.Encode(payload); err != nil {
		_ = gw.Close()
		_ = f.Close()
		_ = os.Remove(tmp)
		return err
	}
	if err := gw.Close(); err != nil {
		_ = f.Close()
		_ = os.Remove(tmp)
		return err
	}
	if err := f.Close(); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return os.Rename(tmp, s.archivePath)
}

func (s *Store) ArchivePath() string {
	return s.archivePath
}
