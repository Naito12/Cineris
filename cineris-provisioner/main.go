package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"html/template"
	"io"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"
)

type DeviceSession struct {
	DeviceCode string
	UserCode   string
	ExpiresAt  time.Time
	Approved   bool
	Bundle     *ProvisioningBundle
}

type Server struct {
	cfg         *Config
	provisioner *Provisioner
	httpClient  *http.Client
	whoIs       whoIsResolver

	mu       sync.Mutex
	byDevice map[string]*DeviceSession
	byUser   map[string]*DeviceSession

	diagMu          sync.RWMutex
	lastDiagnostics []DiagnosticCheck
}

func newServer(cfg *Config, prov *Provisioner) *Server {
	return &Server{
		cfg:         cfg,
		provisioner: prov,
		httpClient:  &http.Client{Timeout: 12 * time.Second},
		byDevice:    make(map[string]*DeviceSession),
		byUser:      make(map[string]*DeviceSession),
	}
}

func (s *Server) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", s.handleHealth)
	mux.HandleFunc("/api/v1/discovery", s.handleDiscovery)
	mux.HandleFunc("/api/v1/vpn/preview", s.handleVpnPreview)
	mux.HandleFunc("/api/v1/vpn/provision", s.handleVpnProvision)
	mux.HandleFunc("/api/v1/oidc/preview", s.handleOidcPreview)
	mux.HandleFunc("/api/v1/oidc/provision", s.handleOidcProvision)
	mux.HandleFunc("/api/v1/device/start", s.handleDeviceStart)
	mux.HandleFunc("/api/v1/device/poll", s.handleDevicePoll)
	mux.HandleFunc("/api/v1/me", s.handleMe)
	mux.HandleFunc("/activate", s.handleActivate)
	mux.HandleFunc("/", s.handleActivate)
	return s.vpnOnlyMiddleware(mux)
}

func (s *Server) cleanupExpiredLocked(now time.Time) {
	for dc, sess := range s.byDevice {
		if now.After(sess.ExpiresAt) {
			delete(s.byDevice, dc)
			delete(s.byUser, sess.UserCode)
		}
	}
}

func (s *Server) extractIdentity(r *http.Request) (UserIdentity, bool) {
	user := strings.TrimSpace(r.Header.Get(s.cfg.Server.TrustedHeaderUser))
	if user == "" {
		return UserIdentity{}, false
	}
	email := strings.TrimSpace(r.Header.Get(s.cfg.Server.TrustedHeaderEmail))
	name := strings.TrimSpace(r.Header.Get(s.cfg.Server.TrustedHeaderName))
	groups := parseGroupsHeader(r.Header.Get(s.cfg.Server.TrustedHeaderGroups))
	return UserIdentity{
		Username: user,
		Email:    email,
		Name:     name,
		Groups:   groups,
	}, true
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	s.diagMu.RLock()
	diags := append([]DiagnosticCheck(nil), s.lastDiagnostics...)
	s.diagMu.RUnlock()
	resp := map[string]any{"ok": true}
	if len(diags) > 0 {
		resp["diagnostics"] = diags
	}
	writeJSON(w, http.StatusOK, resp)
}

type DiscoveryResponse struct {
	Service         string   `json:"service"`
	Version         int      `json:"version"`
	VPNOnly         bool     `json:"vpnOnly"`
	AuthMode        string   `json:"authMode"`
	SupportedModes  []string `json:"supportedModes"`
	HeadscaleURL    string   `json:"headscaleUrl,omitempty"`
	OIDCIssuer      string   `json:"oidcIssuer,omitempty"`
	OIDCClientID    string   `json:"oidcClientId,omitempty"`
	OIDCAuthURL     string   `json:"oidcAuthUrl,omitempty"`
	OIDCTokenURL    string   `json:"oidcTokenUrl,omitempty"`
	OIDCDeviceURL   string   `json:"oidcDeviceAuthUrl,omitempty"`
	OIDCScopes      []string `json:"oidcScopes,omitempty"`
}

func (s *Server) handleDiscovery(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	hasVpnIdentity := s.cfg.TSNet.Enabled || s.whoIs != nil || s.cfg.Headscale.IsEnabled()
	var supported []string
	if hasVpnIdentity {
		supported = append(supported, "vpn_identity")
	}
	if s.cfg.AutheliaOIDC.Enabled && s.cfg.AutheliaOIDC.IssuerURL != "" {
		supported = append(supported, "authelia_oidc")
	}
	supported = append(supported, "authelia_forward_auth")

	authMode := "authelia_forward_auth"
	if hasVpnIdentity {
		authMode = "vpn_identity"
	} else if s.cfg.AutheliaOIDC.Enabled && s.cfg.AutheliaOIDC.IssuerURL != "" {
		authMode = "authelia_oidc"
	}

	resp := DiscoveryResponse{
		Service:        "cineris-provisioner",
		Version:        2,
		VPNOnly:        s.cfg.Server.IsVPNOnly(),
		AuthMode:       authMode,
		SupportedModes: supported,
		HeadscaleURL:   s.cfg.VPN.TailscaleControlURL,
	}
	if s.cfg.AutheliaOIDC.Enabled && s.cfg.AutheliaOIDC.IssuerURL != "" {
		resp.OIDCIssuer = s.cfg.AutheliaOIDC.IssuerURL
		resp.OIDCClientID = s.cfg.AutheliaOIDC.ClientID
		resp.OIDCAuthURL = s.cfg.AutheliaOIDC.AuthURL
		resp.OIDCTokenURL = s.cfg.AutheliaOIDC.TokenURL
		resp.OIDCDeviceURL = s.cfg.AutheliaOIDC.DeviceAuthURL
		resp.OIDCScopes = s.cfg.AutheliaOIDC.Scopes
	}
	writeJSON(w, http.StatusOK, resp)
}

func (s *Server) handleVpnPreview(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	clientIP, ok := clientIPFromContext(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]any{"error": "Adresse IP VPN introuvable."})
		return
	}
	id, err := s.resolveVpnIdentity(r.Context(), clientIP)
	if err != nil {
		code := http.StatusUnauthorized
		if errors.Is(err, errVpnNodeNotFound) {
			code = http.StatusNotFound
		} else if errors.Is(err, errHeadscaleNotConfigured) {
			code = http.StatusNotImplemented
		}
		writeJSON(w, code, map[string]any{"error": err.Error()})
		return
	}
	email := strings.TrimSpace(id.Email)
	if email == "" {
		email = fmt.Sprintf("%s@%s", strings.ToLower(strings.TrimSpace(id.Username)), s.cfg.Server.EmailDomainFallback)
	}
	services := s.provisioner.PreviewServices(id.Groups)
	log.Printf("[provisioner] preview ip=%s user=%s groups=%d services=%d warnings=%d", clientIP.String(), id.Username, len(id.Groups), len(services), len(id.Warnings))
	writeJSON(w, http.StatusOK, map[string]any{
		"username":    id.Username,
		"email":       email,
		"displayName": id.Name,
		"groups":      id.Groups,
		"services":    services,
		"warnings":    id.Warnings,
	})
}

type provisionSelectionRequest struct {
	SelectedServices []string `json:"selectedServices"`
}

func parseSelectionBody(r *http.Request) []string {
	if r.Body == nil {
		return nil
	}
	raw, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil || len(strings.TrimSpace(string(raw))) == 0 {
		return nil
	}
	var req provisionSelectionRequest
	if err := json.Unmarshal(raw, &req); err != nil {
		return nil
	}
	return req.SelectedServices
}

func (s *Server) handleVpnProvision(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	clientIP, ok := clientIPFromContext(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]any{"error": "Adresse IP VPN introuvable."})
		return
	}
	id, err := s.resolveVpnIdentity(r.Context(), clientIP)
	if err != nil {
		code := http.StatusUnauthorized
		if errors.Is(err, errVpnNodeNotFound) {
			code = http.StatusNotFound
		} else if errors.Is(err, errHeadscaleNotConfigured) {
			code = http.StatusNotImplemented
		}
		writeJSON(w, code, map[string]any{"error": err.Error()})
		return
	}
	selected := parseSelectionBody(r)
	bundle := s.provisioner.ProvisionUserSelected(r.Context(), id, selected)
	log.Printf("[provisioner] provision ip=%s user=%s selected=%d configured=%d warnings=%d", clientIP.String(), id.Username, len(selected), len(bundle.ConfiguredServices), len(bundle.Warnings))
	writeJSON(w, http.StatusOK, bundle)
}

func extractBearerToken(r *http.Request) string {
	auth := strings.TrimSpace(r.Header.Get("Authorization"))
	if len(auth) > 7 && strings.EqualFold(auth[:7], "Bearer ") {
		return strings.TrimSpace(auth[7:])
	}
	return ""
}

func (s *Server) handleOidcPreview(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	id, err := s.resolveIdentityFromOidcToken(r.Context(), extractBearerToken(r))
	if err != nil {
		writeJSON(w, http.StatusUnauthorized, map[string]any{"error": err.Error()})
		return
	}
	email := strings.TrimSpace(id.Email)
	if email == "" {
		email = fmt.Sprintf("%s@%s", strings.ToLower(strings.TrimSpace(id.Username)), s.cfg.Server.EmailDomainFallback)
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"username":    id.Username,
		"email":       email,
		"displayName": id.Name,
		"groups":      id.Groups,
		"services":    s.provisioner.PreviewServices(id.Groups),
		"warnings":    id.Warnings,
	})
}

func (s *Server) handleOidcProvision(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	id, err := s.resolveIdentityFromOidcToken(r.Context(), extractBearerToken(r))
	if err != nil {
		writeJSON(w, http.StatusUnauthorized, map[string]any{"error": err.Error()})
		return
	}
	selected := parseSelectionBody(r)
	bundle := s.provisioner.ProvisionUserSelected(r.Context(), id, selected)
	log.Printf("[provisioner] oidc provision user=%s selected=%d configured=%d warnings=%d", id.Username, len(selected), len(bundle.ConfiguredServices), len(bundle.Warnings))
	writeJSON(w, http.StatusOK, bundle)
}

func (s *Server) handleDeviceStart(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	now := time.Now()
	ttl := time.Duration(s.cfg.Server.DeviceCodeTTLSec) * time.Second
	deviceCode := randomHex(24)
	userCode := randomUserCode()

	s.mu.Lock()
	s.cleanupExpiredLocked(now)
	sess := &DeviceSession{
		DeviceCode: deviceCode,
		UserCode:   userCode,
		ExpiresAt:  now.Add(ttl),
	}
	s.byDevice[deviceCode] = sess
	s.byUser[userCode] = sess
	s.mu.Unlock()

	base := s.cfg.Server.PublicURL
	if base == "" {
		scheme := "https"
		if r.TLS == nil && !strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https") {
			scheme = "http"
		}
		base = scheme + "://" + r.Host
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"deviceCode":      deviceCode,
		"userCode":        userCode,
		"verificationUrl": base + "/activate?code=" + userCode,
		"expiresInSec":    s.cfg.Server.DeviceCodeTTLSec,
	})
}

func (s *Server) handleDevicePoll(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	dc := strings.TrimSpace(r.URL.Query().Get("deviceCode"))
	if dc == "" {
		writeJSON(w, http.StatusBadRequest, map[string]any{"status": "EXPIRED", "error": "deviceCode manquant"})
		return
	}
	now := time.Now()
	s.mu.Lock()
	s.cleanupExpiredLocked(now)
	sess, ok := s.byDevice[dc]
	if !ok {
		s.mu.Unlock()
		writeJSON(w, http.StatusOK, map[string]any{"status": "EXPIRED"})
		return
	}
	if !sess.Approved || sess.Bundle == nil {
		s.mu.Unlock()
		writeJSON(w, http.StatusOK, map[string]any{"status": "PENDING"})
		return
	}
	bundle := *sess.Bundle
	// Usage unique : détruire la session après lecture.
	delete(s.byDevice, dc)
	delete(s.byUser, sess.UserCode)
	s.mu.Unlock()

	writeJSON(w, http.StatusOK, map[string]any{
		"status": "APPROVED",
		"bundle": bundle,
	})
}

func (s *Server) handleMe(w http.ResponseWriter, r *http.Request) {
	id, ok := s.extractIdentity(r)
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]any{"error": "En-tête Authelia manquant (" + s.cfg.Server.TrustedHeaderUser + ")"})
		return
	}
	bundle := s.provisioner.ProvisionUser(r.Context(), id)
	writeJSON(w, http.StatusOK, bundle)
}

func (s *Server) handleActivate(w http.ResponseWriter, r *http.Request) {
	id, ok := s.extractIdentity(r)
	if !ok {
		http.Error(w, "Authentification Authelia requise (header "+s.cfg.Server.TrustedHeaderUser+" absent).", http.StatusUnauthorized)
		return
	}
	if r.Method == http.MethodGet {
		code := strings.ToUpper(strings.TrimSpace(r.URL.Query().Get("code")))
		previews := s.provisioner.PreviewServices(id.Groups)
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_ = activatePageTmpl.Execute(w, map[string]any{
			"Username": id.Username,
			"Groups":   id.Groups,
			"Code":     code,
			"Services": previews,
			"Done":     false,
		})
		return
	}
	if r.Method == http.MethodPost {
		_ = r.ParseForm()
		code := strings.ToUpper(strings.TrimSpace(r.FormValue("code")))
		now := time.Now()
		s.mu.Lock()
		s.cleanupExpiredLocked(now)
		sess, found := s.byUser[code]
		s.mu.Unlock()
		if !found {
			previews := s.provisioner.PreviewServices(id.Groups)
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.WriteHeader(http.StatusBadRequest)
			_ = activatePageTmpl.Execute(w, map[string]any{
				"Username": id.Username,
				"Groups":   id.Groups,
				"Code":     code,
				"Services": previews,
				"Error":    "Code expiré ou introuvable. Relancez la connexion dans Cineris.",
			})
			return
		}
		bundle := s.provisioner.ProvisionUser(r.Context(), id)
		s.mu.Lock()
		sess.Approved = true
		sess.Bundle = &bundle
		s.mu.Unlock()

		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_ = activatePageTmpl.Execute(w, map[string]any{
			"Username": id.Username,
			"Groups":   id.Groups,
			"Code":     code,
			"Done":     true,
			"Count":    len(bundle.ConfiguredServices),
			"Warnings": bundle.Warnings,
		})
		return
	}
	http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func randomHex(byteLen int) string {
	b := make([]byte, byteLen)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func randomUserCode() string {
	const alphabet = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	out := make([]byte, 8)
	for i := range b {
		out[i] = alphabet[int(b[i])%len(alphabet)]
	}
	return string(out[:4]) + "-" + string(out[4:])
}

var activatePageTmpl = template.Must(template.New("activate").Parse(`<!doctype html>
<html lang="fr">
<head>
<meta charset="utf-8" />
<meta name="viewport" content="width=device-width,initial-scale=1" />
<title>Cineris — Auto-configuration SSO</title>
<style>
  body { background:#0b0e17; color:#eef2ff; font-family:system-ui,-apple-system,sans-serif; margin:0; padding:24px; display:flex; justify-content:center; align-items:center; min-height:100vh; box-sizing:border-box; }
  .card { width:100%; max-width:520px; background:#121829; border:1px solid rgba(56,189,248,.28); border-radius:18px; padding:26px; box-shadow:0 20px 60px rgba(0,0,0,.45); }
  h1 { margin:0 0 8px; font-size:22px; }
  .muted { color:#94a3b8; font-size:13px; margin:0 0 18px; }
  .pill { display:inline-block; background:rgba(56,189,248,.16); color:#7dd3fc; border-radius:999px; padding:3px 10px; font-size:12px; margin:2px 4px 2px 0; }
  ul { list-style:none; padding:0; margin:12px 0 18px; }
  li { padding:8px 10px; background:#0d1220; border:1px solid rgba(255,255,255,.07); border-radius:10px; margin-bottom:6px; font-size:13px; display:flex; justify-content:space-between; gap:10px; }
  li span.url { color:#94a3b8; font-family:monospace; font-size:12px; overflow:hidden; text-overflow:ellipsis; white-space:nowrap; }
  input[type=text] { width:100%; box-sizing:border-box; background:#0d1220; color:#fff; border:1px solid rgba(255,255,255,.18); border-radius:10px; padding:12px 14px; font-size:18px; letter-spacing:2px; text-align:center; font-family:monospace; margin-bottom:14px; }
  button { width:100%; background:#38bdf8; color:#04111d; border:none; border-radius:10px; padding:13px; font-size:15px; font-weight:700; cursor:pointer; }
  .err { background:rgba(239,68,68,.15); border:1px solid rgba(239,68,68,.4); color:#fca5a5; padding:10px; border-radius:10px; font-size:13px; margin-bottom:12px; }
  .ok { background:rgba(16,185,129,.15); border:1px solid rgba(16,185,129,.4); color:#6ee7b7; padding:14px; border-radius:12px; font-size:14px; }
</style>
</head>
<body>
<div class="card">
  <h1>Cineris — Auto-configuration</h1>
  <p class="muted">Compte détecté via Authelia : <strong>{{.Username}}</strong></p>
  {{if .Groups}}<div>{{range .Groups}}<span class="pill">{{.}}</span>{{end}}</div>{{end}}
  {{if .Done}}
    <div class="ok" style="margin-top:16px;">
      <strong>Appareil configuré !</strong><br/>
      {{.Count}} service(s) ont été provisionnés et transmis à Cineris. Vous pouvez fermer cet onglet.
    </div>
    {{if .Warnings}}
      <div class="err" style="margin-top:12px;">
        <strong>Avertissements :</strong><br/>
        {{range .Warnings}}• {{.}}<br/>{{end}}
      </div>
    {{end}}
  {{else}}
    {{if .Error}}<div class="err" style="margin-top:12px;">{{.Error}}</div>{{end}}
    <h3 style="font-size:14px;margin:18px 0 6px;">Services autorisés ({{len .Services}})</h3>
    <ul>
      {{range .Services}}
        <li><strong>{{.Name}}</strong><span class="url">{{.ClientURL}}</span></li>
      {{else}}
        <li style="color:#94a3b8;">Aucun service autorisé pour vos groupes AD actuels.</li>
      {{end}}
    </ul>
    <form method="post" action="/activate">
      <input type="text" name="code" value="{{.Code}}" placeholder="ABCD-1234" required />
      <button type="submit">Confirmer et provisionner Cineris</button>
    </form>
  {{end}}
</div>
</body>
</html>`))

func main() {
	cfgPath := flag.String("config", "/config/config.yaml", "Path to YAML configuration file")
	flag.Parse()

	cfg, err := loadConfig(*cfgPath)
	if err != nil {
		log.Fatalf("config error: %v", err)
	}
	store, err := newStore(cfg.Server.StorePath)
	if err != nil {
		log.Fatalf("store error: %v", err)
	}
	prov := newProvisioner(cfg, store)
	srv := newServer(cfg, prov)

	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		srv.RunStartupDiagnostics(ctx)
	}()

	if cfg.TSNet.Enabled {
		if err := startTSNetServer(cfg, srv); err != nil {
			log.Fatalf("tsnet server error: %v", err)
		}
		return
	}
	fmt.Printf("cineris-provisioner listening on %s\n", cfg.Server.ListenAddr)
	if err := http.ListenAndServe(cfg.Server.ListenAddr, srv.routes()); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
