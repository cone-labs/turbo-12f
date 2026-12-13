package feedbackdb

import (
	"context"
	"embed"
	"fmt"
	"strings"
	"sync"

	"github.com/cone-labs/turbo-12f/internal/db"
	"github.com/cone-labs/turbo-12f/internal/dbmigrate"
)

const EnvURL = "T12_FEEDBACK_DATABASE_URL"

const EnvSchema = "T12_FEEDBACK_DB_SCHEMA"

//go:embed migrations/*.sql
var files embed.FS

var migrations = dbmigrate.Set{FS: files, Package: "feedbackdb", Database: "feedback database", Table: "feedback_migrations", Lock: "t12-feedback-migrate", Tag: "t12feedback"}

type Store struct {
	db         *db.Client
	objects    db.ObjectStore
	isSeparate bool

	mu         sync.Mutex
	isMigrated bool
}

func New(c *db.Client, objects db.ObjectStore) *Store { return &Store{db: c, objects: objects} }

func Configured(getenv func(string) string) bool { return strings.TrimSpace(getenv(EnvURL)) != "" }

func Open(getenv func(string) string, factory *db.Client) (*Store, error) {
	objects, err := db.ObjectsFromEnv()
	if err != nil {
		return nil, err
	}
	url := strings.TrimSpace(getenv(EnvURL))
	if url == "" {
		if factory == nil {
			return nil, nil
		}
		return New(factory, objects), nil
	}
	endpoint, err := db.EndpointFromEnv()
	if err != nil {
		return nil, err
	}
	c, err := db.New(db.Config{URL: url, Endpoint: endpoint, Schema: strings.TrimSpace(getenv(EnvSchema))})
	if err != nil {
		return nil, fmt.Errorf("%s: %w", EnvURL, err)
	}
	st := New(c, objects)
	st.isSeparate = true
	return st, nil
}

func (s *Store) Separate() bool { return s != nil && s.isSeparate }

func (s *Store) DB() *db.Client { return s.db }

func Latest() int { return migrations.Latest() }

func (s *Store) Version(ctx context.Context) (int, error) { return migrations.Version(ctx, s.db) }

func (s *Store) Migrate(ctx context.Context) ([]int, error) { return migrations.Migrate(ctx, s.db) }

func (s *Store) ready(ctx context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.isMigrated {
		return nil
	}
	if _, err := s.Migrate(ctx); err != nil {
		return err
	}
	s.isMigrated = true
	return nil
}
