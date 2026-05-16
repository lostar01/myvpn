package admin

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"html/template"
	"net"
	"net/http"
	"os/exec"
	"strings"
	"sync"
	"time"

	"myvpn/internal/config"
	"myvpn/internal/session"
)

type Server struct {
	cfgPath string
	cfg     config.Config
	store   *session.Store
	started time.Time

	sessions  sync.Map
	allowNets []*net.IPNet

	tpl *template.Template
}

type webSession struct {
	Username  string
	CSRFToken string
	ExpiresAt time.Time
}

type sessionView struct {
	ID         string    `json:"id"`
	RemoteAddr string    `json:"remote_addr"`
	StartedAt  time.Time `json:"started_at"`
	LastSeenAt time.Time `json:"last_seen_at"`
	RxBytes    uint64    `json:"rx_bytes"`
	TxBytes    uint64    `json:"tx_bytes"`
}

func NewServer(cfgPath string, cfg config.Config, store *session.Store, started time.Time) (*Server, error) {
	tpl, err := template.New("index").Parse(indexHTML)
	if err != nil {
		return nil, err
	}
	var allow []*net.IPNet
	for _, c := range cfg.Admin.AllowedCIDRs {
		_, n, err := net.ParseCIDR(c)
		if err != nil {
			return nil, fmt.Errorf("parse admin.allowed_cidrs: %w", err)
		}
		allow = append(allow, n)
	}
	return &Server{cfgPath: cfgPath, cfg: cfg, store: store, started: started, allowNets: allow, tpl: tpl}, nil
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", s.healthz)
	mux.HandleFunc("/admin/login", s.login)
	mux.HandleFunc("/admin/logout", s.withAuth(s.logout))
	mux.HandleFunc("/admin", s.withAuth(s.index))
	mux.HandleFunc("/admin/api/overview", s.withAuth(s.overview))
	mux.HandleFunc("/admin/api/sessions", s.withAuth(s.sessionsAPI))
	mux.HandleFunc("/admin/api/config", s.withAuth(s.configAPI))
	mux.HandleFunc("/admin/api/config/apply", s.withAuth(s.applyConfig))
	return s.withCIDR(mux)
}

func (s *Server) withCIDR(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if len(s.allowNets) == 0 {
			next.ServeHTTP(w, r)
			return
		}
		host, _, err := net.SplitHostPort(r.RemoteAddr)
		if err != nil {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		ip := net.ParseIP(host)
		allowed := false
		for _, n := range s.allowNets {
			if n.Contains(ip) {
				allowed = true
				break
			}
		}
		if !allowed {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) withAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie("myvpn_admin_session")
		if err != nil {
			http.Redirect(w, r, "/admin/login", http.StatusFound)
			return
		}
		v, ok := s.sessions.Load(cookie.Value)
		if !ok {
			http.Redirect(w, r, "/admin/login", http.StatusFound)
			return
		}
		sess := v.(webSession)
		if time.Now().After(sess.ExpiresAt) {
			s.sessions.Delete(cookie.Value)
			http.Redirect(w, r, "/admin/login", http.StatusFound)
			return
		}
		if r.Method != http.MethodGet {
			csrf := r.Header.Get("X-CSRF-Token")
			if subtle.ConstantTimeCompare([]byte(csrf), []byte(sess.CSRFToken)) != 1 {
				http.Error(w, "csrf validation failed", http.StatusForbidden)
				return
			}
		}
		r.Header.Set("X-Admin-User", sess.Username)
		r.Header.Set("X-CSRF-Token", sess.CSRFToken)
		next(w, r)
	}
}

func (s *Server) healthz(w http.ResponseWriter, _ *http.Request) {
	if !s.cfg.Admin.AllowPublicHealthz {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) login(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		_, _ = w.Write([]byte(loginHTML))
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	username := strings.TrimSpace(r.FormValue("username"))
	password := r.FormValue("password")
	if subtle.ConstantTimeCompare([]byte(username), []byte(s.cfg.Admin.Username)) != 1 ||
		subtle.ConstantTimeCompare([]byte(config.HashPassword(password)), []byte(s.cfg.Admin.PasswordHash)) != 1 {
		http.Error(w, "invalid credentials", http.StatusUnauthorized)
		return
	}
	sid := randomHex(24)
	csrf := randomHex(24)
	exp := time.Now().Add(s.cfg.Admin.SessionTTL)
	s.sessions.Store(sid, webSession{Username: username, CSRFToken: csrf, ExpiresAt: exp})
	http.SetCookie(w, &http.Cookie{Name: "myvpn_admin_session", Value: sid, Path: "/", HttpOnly: true, SameSite: http.SameSiteStrictMode, Expires: exp})
	http.Redirect(w, r, "/admin", http.StatusFound)
}

func (s *Server) logout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie("myvpn_admin_session"); err == nil {
		s.sessions.Delete(c.Value)
	}
	http.SetCookie(w, &http.Cookie{Name: "myvpn_admin_session", Value: "", Path: "/", Expires: time.Unix(0, 0), MaxAge: -1})
	http.Redirect(w, r, "/admin/login", http.StatusFound)
}

func (s *Server) index(w http.ResponseWriter, r *http.Request) {
	csrf := r.Header.Get("X-CSRF-Token")
	_ = s.tpl.Execute(w, map[string]string{"CSRFToken": csrf})
}

func (s *Server) overview(w http.ResponseWriter, _ *http.Request) {
	snap := s.store.Snapshot()
	var rx, tx uint64
	for _, x := range snap {
		rx += x.RxBytes
		tx += x.TxBytes
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"uptime_seconds": int(time.Since(s.started).Seconds()),
		"sessions":       len(snap),
		"rx_bytes":       rx,
		"tx_bytes":       tx,
	})
}

func (s *Server) sessionsAPI(w http.ResponseWriter, _ *http.Request) {
	snap := s.store.Snapshot()
	out := make([]sessionView, 0, len(snap))
	for _, x := range snap {
		out = append(out, sessionView(x))
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) configAPI(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		masked := s.cfg
		masked.Security.PSKHex = "********"
		masked.Admin.PasswordHash = "********"
		masked.Admin.CSRFKey = "********"
		writeJSON(w, http.StatusOK, masked)
		return
	}
	if r.Method != http.MethodPut {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		BackendListen       string   `json:"backend_listen"`
		TrustedProxies      []string `json:"trusted_proxies"`
		DeviceName          string   `json:"device_name"`
		MTU                 int      `json:"mtu"`
		MaxIdle             string   `json:"max_idle"`
		ObservabilityListen string   `json:"observability_listen"`
		AllowedCIDRs        []string `json:"allowed_cidrs"`
		PSKHex              string   `json:"psk_hex"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	maxIdle, err := time.ParseDuration(req.MaxIdle)
	if err != nil {
		http.Error(w, "invalid max_idle", http.StatusBadRequest)
		return
	}
	next := s.cfg
	next.Backend.Listen = req.BackendListen
	next.Proxy.TrustedProxies = req.TrustedProxies
	next.Tunnel.DeviceName = req.DeviceName
	next.Tunnel.MTU = req.MTU
	next.Session.MaxIdle = maxIdle
	next.Observability.Listen = req.ObservabilityListen
	next.Admin.AllowedCIDRs = req.AllowedCIDRs
	if strings.TrimSpace(req.PSKHex) != "" {
		next.Security.PSKHex = req.PSKHex
	}
	if err := config.Save(s.cfgPath, next); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	s.cfg = next
	writeJSON(w, http.StatusOK, map[string]string{"status": "saved"})
}

func (s *Server) applyConfig(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	cmd := exec.Command("systemctl", "restart", s.cfg.Admin.SystemdServiceName)
	out, err := cmd.CombinedOutput()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"status": "failed", "error": err.Error(), "output": string(out)})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "restarting"})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func randomHex(n int) string {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

const loginHTML = `<!doctype html><html><body><h3>myvpn admin login</h3><form method="post" action="/admin/login"><input name="username" placeholder="username"/><input name="password" type="password" placeholder="password"/><button type="submit">Login</button></form></body></html>`

const indexHTML = `<!doctype html>
<html><body>
<h2>myvpn admin</h2>
<div id="overview"></div>
<pre id="sessions"></pre>
<h3>Config</h3>
<form id="cfg">
<input id="backend_listen" placeholder="backend listen"/><br/>
<input id="device_name" placeholder="device name"/><br/>
<input id="mtu" placeholder="mtu"/><br/>
<input id="max_idle" placeholder="max_idle e.g. 10m"/><br/>
<input id="observability_listen" placeholder="observability listen"/><br/>
<textarea id="trusted_proxies" placeholder="trusted proxies, comma separated"></textarea><br/>
<textarea id="allowed_cidrs" placeholder="allowed cidrs, comma separated"></textarea><br/>
<input id="psk_hex" placeholder="optional new psk"/><br/>
<button type="submit">Save</button>
</form>
<button id="apply">Apply (Restart)</button>
<a href="/admin/logout">Logout</a>
<script>
const csrf = "{{.CSRFToken}}";
async function load() {
  const o = await fetch('/admin/api/overview').then(r=>r.json());
  document.getElementById('overview').innerText = JSON.stringify(o, null, 2);
  const s = await fetch('/admin/api/sessions').then(r=>r.json());
  document.getElementById('sessions').innerText = JSON.stringify(s, null, 2);
  const c = await fetch('/admin/api/config').then(r=>r.json());
  backend_listen.value = c.backend.listen;
  device_name.value = c.tunnel.device_name;
  mtu.value = c.tunnel.mtu;
  max_idle.value = c.session.max_idle;
  observability_listen.value = c.observability.listen;
  trusted_proxies.value = (c.proxy.trusted_proxies || []).join(',');
  allowed_cidrs.value = (c.admin.allowed_cidrs || []).join(',');
}
cfg.onsubmit = async (e) => {
  e.preventDefault();
  const body = {
    backend_listen: backend_listen.value,
    trusted_proxies: trusted_proxies.value.split(',').map(x=>x.trim()).filter(Boolean),
    device_name: device_name.value,
    mtu: Number(mtu.value),
    max_idle: max_idle.value,
    observability_listen: observability_listen.value,
    allowed_cidrs: allowed_cidrs.value.split(',').map(x=>x.trim()).filter(Boolean),
    psk_hex: psk_hex.value
  };
  const r = await fetch('/admin/api/config', {method:'PUT', headers:{'Content-Type':'application/json','X-CSRF-Token':csrf}, body: JSON.stringify(body)});
  alert(await r.text());
  psk_hex.value = '';
};
apply.onclick = async () => {
  const r = await fetch('/admin/api/config/apply', {method:'POST', headers:{'X-CSRF-Token':csrf}});
  alert(await r.text());
};
load();
</script>
</body></html>`
