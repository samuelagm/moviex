package app

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/samuelagm/moviex/ent"
	"github.com/samuelagm/moviex/internal/loader"
	"github.com/samuelagm/moviex/internal/server"
)

func Run() {
	ch := make(chan os.Signal, 1)
	ctx, cancelCTX := context.WithCancel(context.Background())
	defer cancelCTX()

	signal.Notify(ch, os.Interrupt, syscall.SIGTERM)

	client, err := openClient(ctx)
	if err != nil {
		log.Fatalf("failed opening the database: %v", err)
	}
	defer client.Close()

	if err := client.Schema.Create(context.Background()); err != nil {
		log.Fatalf("failed creating schema resources: %v", err)
	}

	// A database that keeps its data is filled once.
	if n, err := client.Movie.Query().Count(ctx); err != nil {
		log.Fatalf("failed reading the database: %v", err)
	} else if n == 0 {
		loader.Load(ctx, client)
	} else {
		log.Printf("database already has %d movies", n)
	}
	go server.Listen(ctx, client)

	signal := <-ch

	fmt.Printf("\nGot signal: %s, exiting...\n", signal)
	os.Exit(0)
}

// openClient uses the Postgres database in DATABASE_URL, or an in-memory
// SQLite database when it is not set.
func openClient(ctx context.Context) (*ent.Client, error) {
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		log.Print("database: in-memory sqlite")
		return ent.Open("sqlite3", "file:ent?mode=memory&cache=shared&_fk=1")
	}
	db, err := sql.Open("pgx", url)
	if err != nil {
		// The error can quote the address, which holds the password.
		return nil, errors.New("DATABASE_URL is not a valid Postgres address")
	}
	if err := db.PingContext(ctx); err != nil {
		return nil, err
	}
	log.Print("database: postgres")
	return ent.NewClient(ent.Driver(entsql.OpenDB(dialect.Postgres, db))), nil
}
