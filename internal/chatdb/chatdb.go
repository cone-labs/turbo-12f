package chatdb

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"strings"
	"sync"

	"github.com/huyle-gradion/turbo-12f/internal/db"
	"github.com/huyle-gradion/turbo-12f/internal/dbmigrate"
)

const EnvURL = "T12_CHAT_DATABASE_URL"

const EnvSchema = "T12_CHAT_DB_SCHEMA"

//go:embed migrations/*.sql
var files embed.FS

type Store struct {
	db *db.Client

	mu       sync.Mutex
	migrated bool
}

func New(c *db.Client) *Store { return &Store{db: c} }

func Open(getenv func(string) string) (*Store, error) {
	url := strings.TrimSpace(getenv(EnvURL))
	if url == "" {
		return nil, nil
	}
	endpoint, err := db.EndpointFromEnv()
	if err != nil {
		return nil, err
	}
	c, err := db.New(db.Config{URL: url, Endpoint: endpoint, Schema: strings.TrimSpace(getenv(EnvSchema))})
	if err != nil {
		return nil, fmt.Errorf("%s: %w", EnvURL, err)
	}
	return New(c), nil
}

func (s *Store) DB() *db.Client { return s.db }

func Down(err error) bool {
	return err != nil && (errors.Is(err, db.ErrQuota) || errors.Is(err, db.ErrTransient))
}

func (s *Store) ready(ctx context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.migrated {
		return nil
	}
	if _, err := s.Migrate(ctx); err != nil {
		return err
	}
	s.migrated = true
	return nil
}

var migrations = dbmigrate.Set{FS: files, Package: "chatdb", Database: "chat database", Table: "chat_migrations", Lock: "t12-chat-migrate", Tag: "t12chat"}

func Latest() int { return migrations.Latest() }

func (s *Store) Version(ctx context.Context) (int, error) { return migrations.Version(ctx, s.db) }

func (s *Store) Migrate(ctx context.Context) ([]int, error) { return migrations.Migrate(ctx, s.db) }
