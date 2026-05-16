package httpapi

import (
	"encoding/json"
	"fmt"
	"net/http"
	"runtime"
	"time"

	"myvpn/internal/config"
	"myvpn/internal/session"
)

type Handler struct {
	cfg   config.Config
	store *session.Store
}

func NewHandler(cfg config.Config, store *session.Store) http.Handler {
	h := &Handler{cfg: cfg, store: store}
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", h.healthz)
	mux.HandleFunc("/metrics", h.metrics)
	mux.HandleFunc("/sessions", h.sessions)
	return mux
}

func (h *Handler) healthz(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *Handler) sessions(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, h.store.Snapshot())
}

func (h *Handler) metrics(w http.ResponseWriter, _ *http.Request) {
	snap := h.store.Snapshot()
	var rx, tx uint64
	for _, s := range snap {
		rx += s.RxBytes
		tx += s.TxBytes
	}

	w.Header().Set("Content-Type", "text/plain; version=0.0.4")
	_, _ = fmt.Fprintf(w,
		"myvpn_sessions_total %d\nmyvpn_rx_bytes_total %d\nmyvpn_tx_bytes_total %d\nmyvpn_uptime_unix %d\nmyvpn_go_goroutines %d\n",
		len(snap), rx, tx, time.Now().UTC().Unix(), runtime.NumGoroutine(),
	)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
