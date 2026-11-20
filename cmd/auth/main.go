package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/SimpleOG/kickshare/internal/auth/app"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	cfg, err := app.LoadConfig()
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	a, err := app.New(cfg, ctx)
	if err != nil {
		log.Fatalf("init: %v", err)
	}

	if err := a.Run(ctx); err != nil {
		log.Printf("exit with error: %v", err)
		os.Exit(1)
	}
}
