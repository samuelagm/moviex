package app

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/samuelagm/moviex/internal/database"
	"github.com/samuelagm/moviex/internal/loader"
	"github.com/samuelagm/moviex/internal/server"
)

func Run() {
	ch := make(chan os.Signal, 1)
	ctx, cancelCTX := context.WithCancel(context.Background())
	defer cancelCTX()

	signal.Notify(ch, os.Interrupt, syscall.SIGTERM)

	client, backend, err := database.Open(ctx)
	if err != nil {
		log.Fatalf("failed opening the %s database: %v", backend, err)
	}
	defer client.Close()
	log.Printf("database backend: %s", backend)

	if err := client.Schema.Create(context.Background()); err != nil {
		log.Fatalf("failed creating schema resources :)nn: %v", err)
	}

	loader.Load(ctx, client)
	go server.Listen(ctx, client)

	signal := <-ch

	fmt.Printf("\nGot signal: %s, exiting...\n", signal)
	os.Exit(0)
}
