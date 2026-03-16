package main

import (
	"context"
	"log"
	"os/signal"
	"syscall"

	"inbox/internal/app"
	"inbox/internal/config"
)

func main() {
	cfg := config.Load()
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	a := app.New(cfg)
	if err := a.Start(ctx); err != nil {
		log.Fatalf("start app: %v", err)
	}
	log.Printf("inbox started namespace=%s", cfg.Namespace)

	<-ctx.Done()
	if err := a.Stop(context.Background()); err != nil {
		log.Printf("stop app: %v", err)
	}
}
