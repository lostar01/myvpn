package main

import (
	"context"
	"errors"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"myvpn/internal/admin"
	"myvpn/internal/config"
	"myvpn/internal/httpapi"
	"myvpn/internal/proxy"
	"myvpn/internal/session"
)

func main() {
	cfgPath := os.Getenv("MYVPN_CONFIG")
	if cfgPath == "" {
		cfgPath = "./config.yaml"
	}

	cfg, err := config.Load(cfgPath)
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	trustedNet, err := proxy.NewTrustedNetworks(cfg.Proxy.TrustedProxies)
	if err != nil {
		log.Fatalf("trusted proxies: %v", err)
	}

	store := session.NewStore(cfg.Session.MaxIdle)
	ingress, err := proxy.NewIngress(cfg, trustedNet, store)
	if err != nil {
		log.Fatalf("init ingress: %v", err)
	}
	defer func() {
		if err := ingress.Close(); err != nil {
			log.Printf("ingress close: %v", err)
		}
	}()

	obsSrv := &http.Server{
		Addr:         cfg.Observability.Listen,
		Handler:      httpapi.NewHandler(cfg, store),
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	var adminSrv *http.Server
	if cfg.Admin.Enabled {
		adminService, err := admin.NewServer(cfgPath, cfg, store, time.Now())
		if err != nil {
			log.Fatalf("init admin server: %v", err)
		}
		adminSrv = &http.Server{
			Addr:         cfg.Admin.Listen,
			Handler:      adminService.Handler(),
			ReadTimeout:  10 * time.Second,
			WriteTimeout: 10 * time.Second,
			IdleTimeout:  60 * time.Second,
		}
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	errCh := make(chan error, 3)

	go func() {
		log.Printf("observability listening on %s", cfg.Observability.Listen)
		if err := obsSrv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()

	if adminSrv != nil {
		go func() {
			log.Printf("admin web listening on %s", cfg.Admin.Listen)
			if err := adminSrv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
				errCh <- err
			}
		}()
	}

	go func() {
		ln, err := net.Listen("tcp", cfg.Backend.Listen)
		if err != nil {
			errCh <- err
			return
		}
		log.Printf("backend ingress listening on %s", cfg.Backend.Listen)
		errCh <- ingress.Serve(ctx, ln)
	}()

	select {
	case <-ctx.Done():
		log.Println("shutdown signal received")
	case err := <-errCh:
		if err != nil {
			log.Printf("runtime error: %v", err)
		}
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	if err := obsSrv.Shutdown(shutdownCtx); err != nil {
		log.Printf("observability shutdown: %v", err)
	}
	if adminSrv != nil {
		if err := adminSrv.Shutdown(shutdownCtx); err != nil {
			log.Printf("admin shutdown: %v", err)
		}
	}
}
