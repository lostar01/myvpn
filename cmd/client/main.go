package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"myvpn/internal/config"
	"myvpn/internal/tunnel"
)

func main() {
	cfgPath := os.Getenv("MYVPN_CONFIG")
	if cfgPath == "" {
		cfgPath = "./config.client.yaml"
	}
	cfg, err := config.Load(cfgPath)
	if err != nil {
		log.Fatalf("load config: %v", err)
	}
	if cfg.Mode != "client" {
		log.Fatalf("config mode must be client")
	}

	client, err := tunnel.NewClient(cfg)
	if err != nil {
		log.Fatalf("init client: %v", err)
	}
	defer func() {
		if err := client.Close(); err != nil {
			log.Printf("client close: %v", err)
		}
	}()

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	if err := client.Run(ctx); err != nil {
		log.Fatalf("client runtime: %v", err)
	}
}
