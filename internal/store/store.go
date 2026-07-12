package store

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	_ "modernc.org/sqlite"
)

const (
	retentionDays      = 7
	latestArchive      = "latest.json.gz"
	defaultMaxPoints   = 1000
	minRecordInterval  = time.Second
	maxHistorySpan       = 10 * time.Minute
	spreadHistoryMaxSpan = 30 * time.Minute
	spreadBBMinBuckets   = 25
	maxHistoryRawTicks   = 8000
)

type Store struct {
	db          *sql.DB
	archivePath string
	ticks       chan Tick
	done        chan struct{}

	recordMu     sync.Mutex
	lastRecorded map[string]time.Time
}

type Tick struct {
	Exchange   string
	Symbol     string
	Price      float64
	RecordedAt time.Time
}

func Open(dbPath, archiveDir string) (*Store, error) {
	if dbPath == "" {
		dbPath = "./prices.db"
	}
	if archiveDir == "" {
		archiveDir = "./archive"
	}
	if err := os.MkdirAll(archiveDir, 0755); err != nil {
		return nil, fmt.Errorf("create archive dir: %w", err)
	}

	db, err := sql.Open("sqlite", dbPath+"?_pragma=busy_timeout(5000)")
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(4)
	db.SetMaxIdleConns(4)

	s := &Store{
		db:           db,
		archivePath:  filepath.Join(archiveDir, latestArchive),
		ticks:        make(chan Tick, 10000),
		done:         make(chan struct{}),
		lastRecorded: make(map[string]time.Time),
	}
	if err := s.initSchema(); err != nil {
		_ = db.Close()
		return nil, err
	}
	go s.writeLoop()
	go s.maintenanceLoop()
	return s, nil
}

func (s *Store) Close() error {
	close(s.done)
	return s.db.Close()
}

func (s *Store) EnqueueTick(exchange, symbol string, price float64, at time.Time) {
	s.recordMu.Lock()
	if last, ok := s.lastRecorded[exchange]; ok && at.Sub(last) < minRecordInterval {
		s.recordMu.Unlock()
		return
	}
	s.lastRecorded[exchange] = at
	s.recordMu.Unlock()

	s.Record(Tick{
		Exchange:   exchange,
		Symbol:     symbol,
		Price:      price,
		RecordedAt: at,
	})
}

func (s *Store) Record(t Tick) {
	select {
	case s.ticks <- t:
	default:
		select {
		case <-s.ticks:
		default:
		}
		s.ticks <- t
	}
}

func (s *Store) initSchema() error {
	pragmas := []string{
		"PRAGMA journal_mode=WAL",
		"PRAGMA synchronous=NORMAL",
		"PRAGMA cache_size=-64000",
		"PRAGMA mmap_size=268435456",
		"PRAGMA temp_store=MEMORY",
	}
	for _, p := range pragmas {
		if _, err := s.db.Exec(p); err != nil {
			return fmt.Errorf("pragma %s: %w", p, err)
		}
	}

	_, err := s.db.Exec(`
CREATE TABLE IF NOT EXISTS price_ticks (
  exchange    TEXT    NOT NULL,
  symbol      TEXT    NOT NULL,
  price       REAL    NOT NULL,
  recorded_at INTEGER NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_ticks_ex_time ON price_ticks (exchange, recorded_at);
CREATE INDEX IF NOT EXISTS idx_ticks_time ON price_ticks (recorded_at);
`)
	return err
}
