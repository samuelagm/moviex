package database

import (
	"context"
	"os"
	"strings"

	_ "github.com/lib/pq"
	"github.com/samuelagm/moviex/ent"
)

// Backend names the database in use, for logs and /health.
var Backend = "sqlite"

// Open connects to Postgres when DATABASE_URL is set and to the in-memory
// SQLite database otherwise. The caller creates the schema next, which fails
// when Postgres cannot be reached, so the app never serves without it.
func Open(ctx context.Context) (*ent.Client, string, error) {
	url := strings.TrimSpace(os.Getenv("DATABASE_URL"))
	if url == "" {
		client, err := ent.Open("sqlite3", "file:ent?mode=memory&cache=shared&_fk=1")
		return client, Backend, err
	}
	Backend = "postgres"
	client, err := ent.Open("postgres", url)
	if err != nil {
		return nil, Backend, err
	}
	return client, Backend, nil
}
