// app.go
package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sync"

	"archean-sanctum/ent"
	"archean-sanctum/internal/storage"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	_ "modernc.org/sqlite" // registers the pure Go sqlite driver under name "sqlite"
)

type App struct {
	ctx     context.Context
	client  *ent.Client
	DataDir string
	DBPath  string
	locks   sync.Map // map[string]*sync.Mutex
}

const appName = "Archean Sanctum"

func NewApp() (*App, error) {
	// 1) Resolve data dir + DB path
	dataDir, err := storage.AppDataDir(appName)
	if err != nil {
		return nil, fmt.Errorf("resolve data dir: %w", err)
	}
	dbPath := filepath.Join(dataDir, "ent.db")

	// Optional one-time migration: if ./ent.db exists and target doesn't, copy it.
	if _, err := os.Stat(dbPath); os.IsNotExist(err) {
		if _, err2 := os.Stat("ent.db"); err2 == nil {
			if err := copyFile("ent.db", dbPath); err != nil {
				return nil, fmt.Errorf("migrate ent.db: %w", err)
			}
		}
	}

	// 2) Open Ent with full file DSN. For modernc.org/sqlite the foreign key pragma
	// must be enabled via _pragma=foreign_keys(1). Also set busy_timeout.
	dsn := fmt.Sprintf("file:%s?_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)", dbPath)
	// Open DB using modernc.org/sqlite driver name "sqlite" and wrap with Ent driver.
	sqldb, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("open raw sqlite: %w", err)
	}
	// Ensure the connection is valid early.
	if err := sqldb.Ping(); err != nil {
		return nil, fmt.Errorf("ping sqlite: %w", err)
	}
	drv := entsql.OpenDB(dialect.SQLite, sqldb)
	client := ent.NewClient(ent.Driver(drv))
	if err := client.Schema.Create(context.Background()); err != nil {
		return nil, fmt.Errorf("running schema migration: %w", err)
	}

	return &App{
		client:  client,
		DataDir: dataDir,
		DBPath:  dbPath,
	}, nil
}

func (a *App) startup(ctx context.Context) { a.ctx = ctx }

func (a *App) shutdown(ctx context.Context) {
	if err := a.client.Close(); err != nil {
		log.Printf("error closing database: %v", err)
	}
}

func (a *App) getLock(profile string) *sync.Mutex {
	if m, ok := a.locks.Load(profile); ok {
		return m.(*sync.Mutex)
	}
	m := &sync.Mutex{}
	actual, _ := a.locks.LoadOrStore(profile, m)
	return actual.(*sync.Mutex)
}
