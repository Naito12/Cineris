package main

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
	"tailscale.com/client/tailscale/apitype"
	"tailscale.com/tailcfg"
)

func TestProvisionerGroupFilteringAndSeparateClientUrls(t *testing.T) {
	// Mock Kavita server
	kavitaSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/api/Plugin/authenticate":
			_ = json.NewEncoder(w).Encode(map[string]any{"token": "admin-jwt"})
		case r.URL.Path == "/api/Library/libraries":
			_ = json.NewEncoder(w).Encode([]map[string]any{{"id": 1}, {"id": 2}})
		case r.URL.Path == "/api/Account/invite":
			_ = json.NewEncoder(w).Encode(map[string]any{"emailLink": "http://kavita/confirm?token=inv123"})
		case r.URL.Path == "/api/Account/confirm-email":
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("{}"))
		case r.URL.Path == "/api/Account/login":
			_ = json.NewEncoder(w).Encode(map[string]any{"token": "u-jwt", "apiKey": "kav-user-key-1"})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer kavitaSrv.Close()

	// Mock RomM server
	rommSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/api/token":
			_ = json.NewEncoder(w).Encode(map[string]any{"access_token": "romm-jwt"})
		case r.URL.Path == "/api/users":
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"id":9}`))
		case r.URL.Path == "/api/client-tokens":
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(map[string]any{"raw_token": "rmm_tok_abc"})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer rommSrv.Close()

	tmpStore := filepath.Join(t.TempDir(), "store.json")
	cfg := &Config{
		Server: ServerConfig{
			StorePath:           tmpStore,
			DeviceCodeTTLSec:    300,
			TrustedHeaderUser:   "Remote-User",
			TrustedHeaderEmail:  "Remote-Email",
			TrustedHeaderGroups: "Remote-Groups",
			EmailDomainFallback: "home.lan",
		},
		VPN: VPNConfig{TailscaleControlURL: "https://headscale.example.com"},
		Services: ServicesConfig{
			Kavita: KavitaServiceConfig{
				Enabled:        true,
				InternalURL:    kavitaSrv.URL,
				ClientURL:      "https://kavita.public.example.com",
				AdminAPIKey:    "admin-key",
				RequiredGroups: []string{"GG_Kavita"},
			},
			RomM: RomMServiceConfig{
				Enabled:        true,
				InternalURL:    rommSrv.URL,
				ClientURL:      "https://romm.public.example.com",
				AdminUsername:  "admin",
				AdminPassword:  "secret",
				RequiredGroups: []string{"GG_RomM"},
			},
			Radarr: SharedArrServiceConfig{
				Enabled:        true,
				ClientURL:      "http://100.64.0.10:7878",
				APIKey:         "radarr-secret",
				RequiredGroups: []string{"GG_Radarr"},
			},
			Sonarr: SharedArrServiceConfig{
				Enabled:        true,
				ClientURL:      "http://100.64.0.10:8989",
				APIKey:         "sonarr-secret",
				RequiredGroups: []string{"GG_Sonarr"},
			},
		},
	}
	applyConfigDefaults(cfg)
	store, err := newStore(tmpStore)
	if err != nil {
		t.Fatal(err)
	}
	prov := newProvisioner(cfg, store)

	// User only has GG_Kavita + GG_Radarr (no GG_RomM, no GG_Sonarr)
	bundle := prov.ProvisionUser(context.Background(), UserIdentity{
		Username: "alice",
		Email:    "alice@example.com",
		Groups:   []string{"GG_Kavita", "GG_Radarr"},
	})
	if bundle.KavitaURL != "https://kavita.public.example.com" || bundle.KavitaAPIKey != "kav-user-key-1" {
		t.Fatalf("unexpected kavita bundle: %+v", bundle)
	}
	if bundle.RadarrURL != "http://100.64.0.10:7878" || bundle.RadarrAPIKey != "radarr-secret" {
		t.Fatalf("unexpected radarr bundle: %+v", bundle)
	}
	if bundle.RomMURL != "" || bundle.RomMAPIToken != "" {
		t.Fatalf("romm should not be provisioned without GG_RomM")
	}
	if bundle.SonarrURL != "" || bundle.SonarrAPIKey != "" {
		t.Fatalf("sonarr should not be exposed without GG_Sonarr")
	}
	if bundle.TailscaleControlURL != "https://headscale.example.com" {
		t.Fatalf("missing tailscaleControlUrl")
	}

	// Second call reuses persisted Kavita API key from store.json
	bundle2 := prov.ProvisionUser(context.Background(), UserIdentity{
		Username: "alice",
		Email:    "alice@example.com",
		Groups:   []string{"GG_Kavita", "GG_RomM"},
	})
	if bundle2.KavitaAPIKey != "kav-user-key-1" {
		t.Fatalf("expected cached kavita key")
	}
	if bundle2.RomMURL != "https://romm.public.example.com" || bundle2.RomMAPIToken != "rmm_tok_abc" {
		t.Fatalf("unexpected romm bundle: %+v", bundle2)
	}
}

func TestDeviceCodeFlowSingleUse(t *testing.T) {
	tmpStore := filepath.Join(t.TempDir(), "store.json")
	cfg := &Config{
		Server: ServerConfig{
			PublicURL:           "https://prov.internal",
			StorePath:           tmpStore,
			DeviceCodeTTLSec:    120,
			TrustedHeaderUser:   "Remote-User",
			TrustedHeaderEmail:  "Remote-Email",
			TrustedHeaderGroups: "Remote-Groups",
		},
		Services: ServicesConfig{
			Radarr: SharedArrServiceConfig{
				Enabled:        true,
				ClientURL:      "http://100.64.0.5:7878",
				APIKey:         "rad-1",
				RequiredGroups: []string{"GG_Radarr"},
			},
		},
	}
	applyConfigDefaults(cfg)
	store, _ := newStore(tmpStore)
	srv := newServer(cfg, newProvisioner(cfg, store))
	handler := srv.routes()

	// 1. device/start (from Tailscale VPN IP)
	recStart := httptest.NewRecorder()
	reqStart := httptest.NewRequest(http.MethodPost, "/api/v1/device/start", nil)
	reqStart.RemoteAddr = "100.64.0.42:54321"
	handler.ServeHTTP(recStart, reqStart)
	if recStart.Code != http.StatusOK {
		t.Fatalf("start code=%d body=%s", recStart.Code, recStart.Body.String())
	}
	var startResp struct {
		DeviceCode      string `json:"deviceCode"`
		UserCode        string `json:"userCode"`
		VerificationURL string `json:"verificationUrl"`
	}
	if err := json.Unmarshal(recStart.Body.Bytes(), &startResp); err != nil {
		t.Fatal(err)
	}
	if startResp.DeviceCode == "" || startResp.UserCode == "" {
		t.Fatalf("empty codes")
	}

	// 2. Poll before approve -> PENDING
	recPoll1 := httptest.NewRecorder()
	reqPoll1 := httptest.NewRequest(http.MethodGet, "/api/v1/device/poll?deviceCode="+startResp.DeviceCode, nil)
	reqPoll1.RemoteAddr = "100.64.0.42:54321"
	handler.ServeHTTP(recPoll1, reqPoll1)
	if !strings.Contains(recPoll1.Body.String(), `"PENDING"`) {
		t.Fatalf("expected PENDING, got %s", recPoll1.Body.String())
	}

	// 3. POST /activate with Authelia headers
	form := url.Values{"code": {startResp.UserCode}}
	reqAct := httptest.NewRequest(http.MethodPost, "/activate", strings.NewReader(form.Encode()))
	reqAct.RemoteAddr = "100.64.0.42:54321"
	reqAct.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	reqAct.Header.Set("Remote-User", "bob")
	reqAct.Header.Set("Remote-Groups", "GG_Radarr")
	recAct := httptest.NewRecorder()
	handler.ServeHTTP(recAct, reqAct)
	if recAct.Code != http.StatusOK {
		t.Fatalf("activate code=%d body=%s", recAct.Code, recAct.Body.String())
	}

	// 4. Poll after approve -> APPROVED with bundle
	recPoll2 := httptest.NewRecorder()
	reqPoll2 := httptest.NewRequest(http.MethodGet, "/api/v1/device/poll?deviceCode="+startResp.DeviceCode, nil)
	reqPoll2.RemoteAddr = "100.64.0.42:54321"
	handler.ServeHTTP(recPoll2, reqPoll2)
	if !strings.Contains(recPoll2.Body.String(), `"APPROVED"`) || !strings.Contains(recPoll2.Body.String(), `"rad-1"`) {
		t.Fatalf("expected APPROVED bundle, got %s", recPoll2.Body.String())
	}

	// 5. Second poll -> EXPIRED (single-use)
	recPoll3 := httptest.NewRecorder()
	reqPoll3 := httptest.NewRequest(http.MethodGet, "/api/v1/device/poll?deviceCode="+startResp.DeviceCode, nil)
	reqPoll3.RemoteAddr = "100.64.0.42:54321"
	handler.ServeHTTP(recPoll3, reqPoll3)
	if !strings.Contains(recPoll3.Body.String(), `"EXPIRED"`) {
		t.Fatalf("expected EXPIRED on replay, got %s", recPoll3.Body.String())
	}
}

func TestVpnOnlyMiddlewareBlocksNonVpnAndAllowsTailnet(t *testing.T) {
	tmpStore := filepath.Join(t.TempDir(), "store.json")
	cfg := &Config{
		Server: ServerConfig{StorePath: tmpStore},
	}
	applyConfigDefaults(cfg)
	store, _ := newStore(tmpStore)
	handler := newServer(cfg, newProvisioner(cfg, store)).routes()

	// Public internet IP rejected with 403
	recPub := httptest.NewRecorder()
	reqPub := httptest.NewRequest(http.MethodGet, "/api/v1/discovery", nil)
	reqPub.RemoteAddr = "203.0.113.10:1234"
	// Spoofed X-Forwarded-For from untrusted remote MUST be ignored
	reqPub.Header.Set("X-Forwarded-For", "100.64.0.42")
	handler.ServeHTTP(recPub, reqPub)
	if recPub.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for public IP with spoofed XFF, got %d", recPub.Code)
	}

	// Loopback /healthz allowed
	recHealth := httptest.NewRecorder()
	reqHealth := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	reqHealth.RemoteAddr = "127.0.0.1:4567"
	handler.ServeHTTP(recHealth, reqHealth)
	if recHealth.Code != http.StatusOK {
		t.Fatalf("expected 200 for loopback /healthz, got %d", recHealth.Code)
	}

	// Trusted proxy forwarding tailnet IP allowed
	recProxied := httptest.NewRecorder()
	reqProxied := httptest.NewRequest(http.MethodGet, "/api/v1/discovery", nil)
	reqProxied.RemoteAddr = "127.0.0.1:4567"
	reqProxied.Header.Set("X-Forwarded-For", "100.64.0.42")
	handler.ServeHTTP(recProxied, reqProxied)
	if recProxied.Code != http.StatusOK {
		t.Fatalf("expected 200 for trusted proxy forwarding tailnet IP, got %d", recProxied.Code)
	}

	// Direct Tailscale IPv4 & IPv6 allowed
	recV4 := httptest.NewRecorder()
	reqV4 := httptest.NewRequest(http.MethodGet, "/api/v1/discovery", nil)
	reqV4.RemoteAddr = "100.64.1.25:9999"
	handler.ServeHTTP(recV4, reqV4)
	if recV4.Code != http.StatusOK {
		t.Fatalf("expected 200 for tailnet IPv4, got %d", recV4.Code)
	}

	recV6 := httptest.NewRecorder()
	reqV6 := httptest.NewRequest(http.MethodGet, "/api/v1/discovery", nil)
	reqV6.RemoteAddr = "[fd7a:115c:a1e0::123]:9999"
	handler.ServeHTTP(recV6, reqV6)
	if recV6.Code != http.StatusOK {
		t.Fatalf("expected 200 for tailnet IPv6, got %d", recV6.Code)
	}
}

func TestDiscoveryAndVpnIdentityAutoPreviewAndSelectedProvision(t *testing.T) {
	hsSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/v1/node" && r.Header.Get("Authorization") == "Bearer hs-secret" {
			_ = json.NewEncoder(w).Encode(map[string]any{
				"nodes": []map[string]any{
					{
						"ipAddresses": []string{"100.64.0.42", "fd7a:115c:a1e0::42"},
						"forcedTags":  []string{"tag:media"},
						"user": map[string]any{
							"name":        "alice",
							"email":       "alice@home.lan",
							"displayName": "Alice AD",
						},
					},
				},
			})
			return
		}
		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer hsSrv.Close()

	tmpStore := filepath.Join(t.TempDir(), "store.json")
	cfg := &Config{
		Server: ServerConfig{StorePath: tmpStore},
		VPN:    VPNConfig{TailscaleControlURL: "https://headscale.home.lan"},
		Headscale: HeadscaleConfig{
			URL:        hsSrv.URL,
			APIKey:     "hs-secret",
			UserGroups: map[string][]string{"Alice": {"GG_Radarr", "GG_Sonarr"}},
		},
		Services: ServicesConfig{
			Radarr: SharedArrServiceConfig{
				Enabled:        true,
				ClientURL:      "http://100.64.0.10:7878",
				APIKey:         "rad-key",
				RequiredGroups: []string{"GG_Radarr"},
			},
			Sonarr: SharedArrServiceConfig{
				Enabled:        true,
				ClientURL:      "http://100.64.0.10:8989",
				APIKey:         "son-key",
				RequiredGroups: []string{"GG_Sonarr"},
			},
			Bazarr: SharedArrServiceConfig{
				Enabled:        true,
				ClientURL:      "http://100.64.0.10:6767",
				APIKey:         "baz-key",
				RequiredGroups: []string{"GG_Bazarr"},
			},
		},
	}
	applyConfigDefaults(cfg)
	store, _ := newStore(tmpStore)
	handler := newServer(cfg, newProvisioner(cfg, store)).routes()

	// Discovery
	recDisc := httptest.NewRecorder()
	reqDisc := httptest.NewRequest(http.MethodGet, "/api/v1/discovery", nil)
	reqDisc.RemoteAddr = "100.64.0.42:1234"
	handler.ServeHTTP(recDisc, reqDisc)
	if recDisc.Code != http.StatusOK {
		t.Fatalf("discovery code=%d", recDisc.Code)
	}
	var disc DiscoveryResponse
	if err := json.Unmarshal(recDisc.Body.Bytes(), &disc); err != nil {
		t.Fatal(err)
	}
	if disc.AuthMode != "vpn_identity" || !disc.VPNOnly || disc.Version != 2 {
		t.Fatalf("unexpected discovery: %+v", disc)
	}

	// Preview automatically identifies Alice from 100.64.0.42
	recPrev := httptest.NewRecorder()
	reqPrev := httptest.NewRequest(http.MethodGet, "/api/v1/vpn/preview", nil)
	reqPrev.RemoteAddr = "100.64.0.42:1234"
	handler.ServeHTTP(recPrev, reqPrev)
	if recPrev.Code != http.StatusOK {
		t.Fatalf("preview code=%d body=%s", recPrev.Code, recPrev.Body.String())
	}
	var prev struct {
		Username string           `json:"username"`
		Services []ServicePreview `json:"services"`
	}
	if err := json.Unmarshal(recPrev.Body.Bytes(), &prev); err != nil {
		t.Fatal(err)
	}
	if prev.Username != "alice" || len(prev.Services) != 2 {
		t.Fatalf("unexpected preview: %+v", prev)
	}

	// Selected provision only returns radarr (not sonarr, never bazarr)
	recProv := httptest.NewRecorder()
	reqProv := httptest.NewRequest(http.MethodPost, "/api/v1/vpn/provision", strings.NewReader(`{"selectedServices":["radarr","bazarr"]}`))
	reqProv.RemoteAddr = "100.64.0.42:1234"
	handler.ServeHTTP(recProv, reqProv)
	if recProv.Code != http.StatusOK {
		t.Fatalf("provision code=%d body=%s", recProv.Code, recProv.Body.String())
	}
	var bundle ProvisioningBundle
	if err := json.Unmarshal(recProv.Body.Bytes(), &bundle); err != nil {
		t.Fatal(err)
	}
	if bundle.RadarrURL == "" || bundle.SonarrURL != "" || bundle.BazarrURL != "" {
		t.Fatalf("unexpected selected bundle: %+v", bundle)
	}
}

func TestAutheliaOidcPreviewAndProvisionOverVpn(t *testing.T) {
	oidcSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/oidc/userinfo" && r.Header.Get("Authorization") == "Bearer valid-oidc" {
			_ = json.NewEncoder(w).Encode(map[string]any{
				"preferred_username": "claire",
				"email":              "claire@home.lan",
				"name":               "Claire AD",
				"groups":             []string{"GG_Sonarr"},
			})
			return
		}
		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer oidcSrv.Close()

	tmpStore := filepath.Join(t.TempDir(), "store.json")
	cfg := &Config{
		Server: ServerConfig{StorePath: tmpStore},
		AutheliaOIDC: AutheliaOIDCConfig{
			Enabled:   true,
			IssuerURL: oidcSrv.URL,
			ClientID:  "cineris-provisioner",
		},
		Services: ServicesConfig{
			Radarr: SharedArrServiceConfig{
				Enabled:        true,
				ClientURL:      "http://100.64.0.10:7878",
				APIKey:         "rad-key",
				RequiredGroups: []string{"GG_Radarr"},
			},
			Sonarr: SharedArrServiceConfig{
				Enabled:        true,
				ClientURL:      "http://100.64.0.10:8989",
				APIKey:         "son-key",
				RequiredGroups: []string{"GG_Sonarr"},
			},
		},
	}
	applyConfigDefaults(cfg)
	store, _ := newStore(tmpStore)
	handler := newServer(cfg, newProvisioner(cfg, store)).routes()

	// Preview with invalid token -> 401
	recBad := httptest.NewRecorder()
	reqBad := httptest.NewRequest(http.MethodPost, "/api/v1/oidc/preview", nil)
	reqBad.RemoteAddr = "100.64.0.42:1234"
	reqBad.Header.Set("Authorization", "Bearer bad")
	handler.ServeHTTP(recBad, reqBad)
	if recBad.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", recBad.Code)
	}

	// Preview with valid token -> 200 (only Sonarr)
	recPrev := httptest.NewRecorder()
	reqPrev := httptest.NewRequest(http.MethodPost, "/api/v1/oidc/preview", nil)
	reqPrev.RemoteAddr = "100.64.0.42:1234"
	reqPrev.Header.Set("Authorization", "Bearer valid-oidc")
	handler.ServeHTTP(recPrev, reqPrev)
	if recPrev.Code != http.StatusOK || !strings.Contains(recPrev.Body.String(), `"sonarr"`) || strings.Contains(recPrev.Body.String(), `"radarr"`) {
		t.Fatalf("unexpected oidc preview: %d %s", recPrev.Code, recPrev.Body.String())
	}

	// Provision with valid token -> 200 (only Sonarr)
	recProv := httptest.NewRecorder()
	reqProv := httptest.NewRequest(http.MethodPost, "/api/v1/oidc/provision", strings.NewReader(`{"selectedServices":["sonarr","radarr"]}`))
	reqProv.RemoteAddr = "100.64.0.42:1234"
	reqProv.Header.Set("Authorization", "Bearer valid-oidc")
	handler.ServeHTTP(recProv, reqProv)
	if recProv.Code != http.StatusOK {
		t.Fatalf("unexpected oidc provision: %d %s", recProv.Code, recProv.Body.String())
	}
	var bundle ProvisioningBundle
	if err := json.Unmarshal(recProv.Body.Bytes(), &bundle); err != nil {
		t.Fatal(err)
	}
	if bundle.SonarrURL == "" || bundle.RadarrURL != "" {
		t.Fatalf("unexpected oidc bundle: %+v", bundle)
	}
}

type mockWhoIsResolver struct {
	resp *apitype.WhoIsResponse
	err  error
}

func (m mockWhoIsResolver) WhoIs(_ context.Context, _ string) (*apitype.WhoIsResponse, error) {
	return m.resp, m.err
}

func TestTsnetWhoIsAutoIdentityAndProvision(t *testing.T) {
	tmpStore := filepath.Join(t.TempDir(), "store.json")
	cfg := &Config{
		Server: ServerConfig{StorePath: tmpStore},
		TSNet: TSNetConfig{
			Enabled:    true,
			Hostname:   "cineris-provisioner",
			ControlURL: "https://headscale.example.com",
			UserGroups: map[string][]string{"jean": {"GG_Radarr"}},
		},
		Services: ServicesConfig{
			Radarr: SharedArrServiceConfig{
				Enabled:        true,
				ClientURL:      "http://100.64.0.10:7878",
				APIKey:         "rad-whois-key",
				RequiredGroups: []string{"GG_Radarr"},
			},
			Sonarr: SharedArrServiceConfig{
				Enabled:        true,
				ClientURL:      "http://100.64.0.10:8989",
				APIKey:         "son-whois-key",
				RequiredGroups: []string{"GG_Sonarr"},
			},
		},
	}
	applyConfigDefaults(cfg)
	store, _ := newStore(tmpStore)
	srv := newServer(cfg, newProvisioner(cfg, store))
	srv.whoIs = mockWhoIsResolver{
		resp: &apitype.WhoIsResponse{
			UserProfile: &tailcfg.UserProfile{
				LoginName:   "jean@mondomaine.fr",
				DisplayName: "Jean AD",
			},
		},
	}
	handler := srv.routes()

	// Discovery reports vpn_identity even without Headscale API key
	recDisc := httptest.NewRecorder()
	reqDisc := httptest.NewRequest(http.MethodGet, "/api/v1/discovery", nil)
	reqDisc.RemoteAddr = "100.64.0.55:4444"
	handler.ServeHTTP(recDisc, reqDisc)
	if recDisc.Code != http.StatusOK {
		t.Fatalf("discovery code=%d", recDisc.Code)
	}
	var disc DiscoveryResponse
	if err := json.Unmarshal(recDisc.Body.Bytes(), &disc); err != nil {
		t.Fatal(err)
	}
	if disc.AuthMode != "vpn_identity" || !disc.VPNOnly {
		t.Fatalf("unexpected discovery: %+v", disc)
	}

	// Preview automatically identifies jean via WhoIs
	recPrev := httptest.NewRecorder()
	reqPrev := httptest.NewRequest(http.MethodGet, "/api/v1/vpn/preview", nil)
	reqPrev.RemoteAddr = "100.64.0.55:4444"
	handler.ServeHTTP(recPrev, reqPrev)
	if recPrev.Code != http.StatusOK {
		t.Fatalf("preview code=%d body=%s", recPrev.Code, recPrev.Body.String())
	}
	if !strings.Contains(recPrev.Body.String(), `"jean"`) || !strings.Contains(recPrev.Body.String(), `"radarr"`) || strings.Contains(recPrev.Body.String(), `"sonarr"`) {
		t.Fatalf("unexpected whois preview: %s", recPrev.Body.String())
	}

	// Provision returns only Radarr
	recProv := httptest.NewRecorder()
	reqProv := httptest.NewRequest(http.MethodPost, "/api/v1/vpn/provision", strings.NewReader(`{"selectedServices":["radarr","sonarr"]}`))
	reqProv.RemoteAddr = "100.64.0.55:4444"
	handler.ServeHTTP(recProv, reqProv)
	if recProv.Code != http.StatusOK {
		t.Fatalf("provision code=%d body=%s", recProv.Code, recProv.Body.String())
	}
	var bundle ProvisioningBundle
	if err := json.Unmarshal(recProv.Body.Bytes(), &bundle); err != nil {
		t.Fatal(err)
	}
	if bundle.RadarrURL == "" || bundle.RadarrAPIKey != "rad-whois-key" || bundle.SonarrURL != "" {
		t.Fatalf("unexpected whois bundle: %+v", bundle)
	}
}

func TestProvisionExistingAccountStillUpdatesClientUrl(t *testing.T) {
	kavitaSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/Plugin/authenticate":
			_ = json.NewEncoder(w).Encode(map[string]any{"token": "admin-jwt"})
		case "/api/Library/libraries":
			_ = json.NewEncoder(w).Encode([]map[string]any{{"id": 1}})
		case "/api/Account/invite":
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"error":"Email already exists"}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer kavitaSrv.Close()

	tmpStore := filepath.Join(t.TempDir(), "store.json")
	cfg := &Config{
		Server: ServerConfig{StorePath: tmpStore, EmailDomainFallback: "home.lan"},
		Services: ServicesConfig{
			Kavita: KavitaServiceConfig{
				Enabled:        true,
				InternalURL:    kavitaSrv.URL,
				ClientURL:      "https://kavita.public.example.com",
				AdminAPIKey:    "admin-key",
				RequiredGroups: []string{"GG_Kavita"},
			},
		},
	}
	applyConfigDefaults(cfg)
	store, err := newStore(tmpStore)
	if err != nil {
		t.Fatal(err)
	}
	prov := newProvisioner(cfg, store)

	bundle := prov.ProvisionUserSelected(context.Background(), UserIdentity{
		Username: "alice",
		Email:    "alice@example.com",
		Groups:   []string{"GG_Kavita"},
	}, []string{"kavita"})

	if bundle.KavitaURL != "https://kavita.public.example.com" {
		t.Fatalf("expected KavitaURL to still be populated, got %q", bundle.KavitaURL)
	}
	if bundle.KavitaAPIKey != "" {
		t.Fatalf("expected empty KavitaAPIKey when existing account cannot be re-invited, got %q", bundle.KavitaAPIKey)
	}
	if len(bundle.ConfiguredServices) != 1 || bundle.ConfiguredServices[0] != "Kavita" {
		t.Fatalf("expected ConfiguredServices=[Kavita], got %+v", bundle.ConfiguredServices)
	}
	if len(bundle.Warnings) == 0 || !strings.Contains(bundle.Warnings[0], "URL mise à jour") {
		t.Fatalf("expected warning explaining URL update, got %+v", bundle.Warnings)
	}
}

func TestClearUrlFieldNamesAndLanUrls(t *testing.T) {
	// 1. New clear YAML field names (provisioner_url, lan_url, remote_url)
	newYAML := `
server:
  store_path: "/tmp/store-test.json"
services:
  kavita:
    enabled: true
    provisioner_url: "http://kavita:5000/"
    lan_url: "http://192.168.1.50:5000/"
    remote_url: "https://kavita.example.org/"
    admin_api_key: "adm"
    required_groups: ["GG_Kavita"]
  radarr:
    enabled: true
    lan_url: "http://192.168.1.50:7878/"
    remote_url: "http://100.64.0.10:7878/"
    api_key: "rad-key"
    required_groups: ["GG_Radarr"]
  romarr:
    enabled: true
    lan_url: "http://192.168.1.50:8888"
    remote_url: "http://100.64.0.10:8888"
    api_key: "rom-key"
    required_groups: ["GG_ROMarr"]
  suwayomi:
    enabled: true
    name: "Suwayomi"
    lan_url: "http://192.168.1.50:4567"
    remote_url: "http://100.64.0.10:4567"
    required_groups: ["GG_Suwayomi"]
`
	var cfg Config
	if err := yaml.Unmarshal([]byte(newYAML), &cfg); err != nil {
		t.Fatalf("unmarshal new YAML: %v", err)
	}
	applyConfigDefaults(&cfg)
	if cfg.Services.Kavita.InternalURL != "http://kavita:5000" {
		t.Fatalf("expected InternalURL mirrored from provisioner_url, got %q", cfg.Services.Kavita.InternalURL)
	}
	if cfg.Services.Kavita.ClientURL != "https://kavita.example.org" {
		t.Fatalf("expected ClientURL mirrored from remote_url, got %q", cfg.Services.Kavita.ClientURL)
	}
	if cfg.Services.Kavita.LanURL != "http://192.168.1.50:5000" {
		t.Fatalf("expected LanURL trimmed, got %q", cfg.Services.Kavita.LanURL)
	}

	tmpStore := filepath.Join(t.TempDir(), "store.json")
	store, err := newStore(tmpStore)
	if err != nil {
		t.Fatal(err)
	}
	prov := newProvisioner(&cfg, store)

	groups := []string{"GG_Kavita", "GG_Radarr", "GG_ROMarr", "GG_Suwayomi"}
	previews := prov.PreviewServices(groups)
	byID := make(map[string]ServicePreview, len(previews))
	for _, p := range previews {
		byID[p.ID] = p
	}
	if byID["kavita"].LanURL != "http://192.168.1.50:5000" || byID["kavita"].ClientURL != "https://kavita.example.org" {
		t.Fatalf("unexpected kavita preview: %+v", byID["kavita"])
	}
	if byID["radarr"].LanURL != "http://192.168.1.50:7878" || byID["radarr"].ClientURL != "http://100.64.0.10:7878" {
		t.Fatalf("unexpected radarr preview: %+v", byID["radarr"])
	}
	if byID["romarr"].LanURL != "http://192.168.1.50:8888" {
		t.Fatalf("unexpected romarr preview: %+v", byID["romarr"])
	}
	if byID["suwayomi"].LanURL != "http://192.168.1.50:4567" {
		t.Fatalf("unexpected suwayomi preview: %+v", byID["suwayomi"])
	}

	bundle := prov.ProvisionUserSelected(context.Background(), UserIdentity{
		Username: "alice",
		Email:    "alice@example.com",
		Groups:   groups,
	}, []string{"radarr", "romarr", "suwayomi"})

	if bundle.LanURLs["radarr"] != "http://192.168.1.50:7878" {
		t.Fatalf("expected radarr lanUrl, got %+v", bundle.LanURLs)
	}
	if bundle.LanURLs["romarr"] != "http://192.168.1.50:8888" {
		t.Fatalf("expected romarr lanUrl, got %+v", bundle.LanURLs)
	}
	if bundle.LanURLs["suwayomi"] != "http://192.168.1.50:4567" {
		t.Fatalf("expected suwayomi lanUrl, got %+v", bundle.LanURLs)
	}
	if bundle.Suwayomi == nil || bundle.Suwayomi.LanBaseURL != "http://192.168.1.50:4567" {
		t.Fatalf("expected suwayomi.LanBaseURL, got %+v", bundle.Suwayomi)
	}

	// 2. Legacy YAML aliases (internal_url, local_url, client_url)
	legacyYAML := `
services:
  kavita:
    enabled: true
    internal_url: "http://kavita-legacy:5000"
    local_url: "http://192.168.1.99:5000"
    client_url: "https://kavita-legacy.example.org"
    required_groups: ["GG_Kavita"]
  radarr:
    enabled: true
    local_url: "http://192.168.1.99:7878"
    client_url: "http://192.168.1.99:7878"
    api_key: "rad-legacy"
    required_groups: ["GG_Radarr"]
`
	var legacyCfg Config
	if err := yaml.Unmarshal([]byte(legacyYAML), &legacyCfg); err != nil {
		t.Fatalf("unmarshal legacy YAML: %v", err)
	}
	applyConfigDefaults(&legacyCfg)
	if legacyCfg.Services.Kavita.ProvisionerURL != "http://kavita-legacy:5000" ||
		legacyCfg.Services.Kavita.LanURL != "http://192.168.1.99:5000" ||
		legacyCfg.Services.Kavita.RemoteURL != "https://kavita-legacy.example.org" {
		t.Fatalf("legacy kavita mismatch: %+v", legacyCfg.Services.Kavita)
	}
	if legacyCfg.Services.Radarr.LanURL != "" {
		t.Fatalf("expected identical local_url/client_url to clear LanURL, got %q", legacyCfg.Services.Radarr.LanURL)
	}
}

func TestProvisionRomMMintsClientTokenWithMeWriteAndHandlesExpiredJWT(t *testing.T) {
	var tokenScopes []string
	var clientTokenCalls int
	rommSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/api/token":
			_ = r.ParseForm()
			tokenScopes = append(tokenScopes, r.Form.Get("scope"))
			_ = json.NewEncoder(w).Encode(map[string]any{"access_token": "jwt-temp"})
		case r.Method == http.MethodPost && r.URL.Path == "/api/users":
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(map[string]any{"id": 99})
		case r.Method == http.MethodPost && r.URL.Path == "/api/client-tokens":
			clientTokenCalls++
			if clientTokenCalls == 1 {
				w.WriteHeader(http.StatusForbidden)
				_, _ = w.Write([]byte(`{"detail":"Insufficient scope"}`))
				return
			}
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(map[string]any{"raw_token": "rmm_permanent_99"})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer rommSrv.Close()

	tmpStore := filepath.Join(t.TempDir(), "store.json")
	cfg := &Config{
		Server: ServerConfig{StorePath: tmpStore, EmailDomainFallback: "home.lan"},
		Services: ServicesConfig{
			RomM: RomMServiceConfig{
				Enabled:        true,
				ProvisionerURL: rommSrv.URL,
				InternalURL:    rommSrv.URL,
				ClientURL:      "https://romm.public.example.com",
				AdminToken:     "admin-tok",
				RequiredGroups: []string{"GG_RomM"},
			},
		},
	}
	applyConfigDefaults(cfg)
	store, err := newStore(tmpStore)
	if err != nil {
		t.Fatal(err)
	}
	prov := newProvisioner(cfg, store)

	// 1. Fresh user: requests me.write, retries on 403, persists permanent rmm_ token + password
	tok, err := prov.provisionRomM(context.Background(), "viewer1", "viewer1@home.lan", []string{"GG_RomM"})
	if err != nil {
		t.Fatalf("provisionRomM failed: %v", err)
	}
	if tok != "rmm_permanent_99" {
		t.Fatalf("expected rmm_permanent_99, got %q", tok)
	}
	if len(tokenScopes) == 0 || !strings.Contains(tokenScopes[0], "me.write") {
		t.Fatalf("expected me.write in /api/token scope, got %v", tokenScopes)
	}
	if clientTokenCalls != 2 {
		t.Fatalf("expected 2 /api/client-tokens calls (403 then 201), got %d", clientTokenCalls)
	}

	// 2. Expired JWT in store WITH password -> automatically re-mints permanent client token
	expiredJWT := "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiIxIiwiZXhwIjoxNzAwMDAwMDAwfQ.sig"
	_ = store.Update("viewer2", func(rec *UserCredentialRecord) {
		rec.RomMAPIToken = expiredJWT
		rec.RomMPassword = "saved-password"
	})
	tok2, err := prov.provisionRomM(context.Background(), "viewer2", "viewer2@home.lan", []string{"GG_RomM"})
	if err != nil {
		t.Fatalf("expected automatic renewal with saved password, got error: %v", err)
	}
	if tok2 != "rmm_permanent_99" {
		t.Fatalf("expected renewed rmm_permanent_99, got %q", tok2)
	}

	// 3. Expired JWT in store WITHOUT password -> returns explicit error instead of stale JWT
	_ = store.Update("viewer3", func(rec *UserCredentialRecord) {
		rec.RomMAPIToken = expiredJWT
	})
	_, err3 := prov.provisionRomM(context.Background(), "viewer3", "viewer3@home.lan", []string{"GG_RomM"})
	if err3 == nil || !strings.Contains(err3.Error(), "expiré") {
		t.Fatalf("expected expired JWT error, got: %v", err3)
	}
}

func TestRunStartupDiagnosticsAndHealthz(t *testing.T) {
	kavitaSecret := "super-secret-kavita-admin-key-xyz"
	rommAdminSecret := "super-secret-romm-admin-token-xyz"

	mockSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/api/Plugin/authenticate":
			w.WriteHeader(http.StatusUnauthorized)
		case r.Method == http.MethodGet && r.URL.Path == "/api/heartbeat":
			_ = json.NewEncoder(w).Encode(map[string]any{"SYSTEM": map[string]any{"VERSION": "5.5.2"}})
		case r.Method == http.MethodGet && r.URL.Path == "/api/users/me":
			if r.Header.Get("Authorization") == "Bearer "+rommAdminSecret {
				_ = json.NewEncoder(w).Encode(map[string]any{"username": "admin"})
				return
			}
			w.WriteHeader(http.StatusUnauthorized)
		case r.Method == http.MethodGet && r.URL.Path == "/ping":
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"success":true}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer mockSrv.Close()

	tmpStore := filepath.Join(t.TempDir(), "store.json")
	cfg := &Config{
		Server: ServerConfig{StorePath: tmpStore},
		Services: ServicesConfig{
			Kavita: KavitaServiceConfig{
				Enabled:     true,
				InternalURL: mockSrv.URL,
				AdminAPIKey: kavitaSecret,
			},
			RomM: RomMServiceConfig{
				Enabled:     true,
				InternalURL: mockSrv.URL,
				AdminToken:  rommAdminSecret,
			},
			Audiobookshelf: AudiobookshelfServiceConfig{
				Enabled:     true,
				InternalURL: mockSrv.URL,
			},
		},
	}
	applyConfigDefaults(cfg)
	store, err := newStore(tmpStore)
	if err != nil {
		t.Fatal(err)
	}
	srv := newServer(cfg, newProvisioner(cfg, store))
	checks := srv.RunStartupDiagnostics(context.Background())
	if len(checks) != 3 {
		t.Fatalf("expected 3 diagnostic checks, got %d: %+v", len(checks), checks)
	}
	byName := map[string]DiagnosticCheck{}
	for _, c := range checks {
		byName[c.Service] = c
		if strings.Contains(c.Detail, kavitaSecret) || strings.Contains(c.Detail, rommAdminSecret) {
			t.Fatalf("secret leaked in diagnostic detail for %s: %q", c.Service, c.Detail)
		}
	}
	if byName["kavita"].OK {
		t.Fatalf("expected kavita check to fail on 401")
	}
	if !byName["romm"].OK || !strings.Contains(byName["romm"].Detail, "v5.5.2") {
		t.Fatalf("expected romm check OK with v5.5.2, got %+v", byName["romm"])
	}
	if !byName["audiobookshelf"].OK {
		t.Fatalf("expected audiobookshelf check OK, got %+v", byName["audiobookshelf"])
	}

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	req.RemoteAddr = "100.64.0.42:1234"
	srv.routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"diagnostics"`) {
		t.Fatalf("expected /healthz with diagnostics, got %d %s", rec.Code, rec.Body.String())
	}
}

func TestProvisionRomMExpiredJWTOptInPasswordReset(t *testing.T) {
	var updatedFormPass string
	rommSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/api/users":
			_ = json.NewEncoder(w).Encode([]map[string]any{
				{"id": 42, "username": "legacyuser"},
			})
		case r.Method == http.MethodPut && r.URL.Path == "/api/users/42":
			if !strings.Contains(r.Header.Get("Content-Type"), "application/x-www-form-urlencoded") {
				t.Fatalf("expected form-urlencoded PUT /api/users/42, got %q", r.Header.Get("Content-Type"))
			}
			_ = r.ParseForm()
			updatedFormPass = r.FormValue("password")
			if updatedFormPass == "" {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"id": 42, "username": "legacyuser"})
		case r.Method == http.MethodPost && r.URL.Path == "/api/token":
			_ = r.ParseForm()
			if r.FormValue("password") != updatedFormPass {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"access_token": "jwt-after-reset"})
		case r.Method == http.MethodPost && r.URL.Path == "/api/client-tokens":
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(map[string]any{"raw_token": "rmm_after_reset_42"})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer rommSrv.Close()

	expiredJWT := "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiI0MiIsImV4cCI6MTcwMDAwMDAwMH0.sig"

	// 1. Default (allow_password_reset_for_expired_token: false) -> safe error
	tmpStore := filepath.Join(t.TempDir(), "store.json")
	cfgOff := &Config{
		Server: ServerConfig{StorePath: tmpStore},
		Services: ServicesConfig{
			RomM: RomMServiceConfig{
				Enabled:        true,
				InternalURL:    rommSrv.URL,
				AdminToken:     "admin-tok",
				RequiredGroups: []string{"GG_RomM"},
			},
		},
	}
	applyConfigDefaults(cfgOff)
	storeOff, _ := newStore(tmpStore)
	_ = storeOff.Update("legacyuser", func(r *UserCredentialRecord) { r.RomMAPIToken = expiredJWT })
	if _, err := newProvisioner(cfgOff, storeOff).provisionRomM(context.Background(), "legacyuser", "legacy@home.lan", []string{"GG_RomM"}); err == nil {
		t.Fatalf("expected error when allow_password_reset_for_expired_token is false")
	}

	// 2. Opt-in (true) -> resets password via form PUT /api/users/42 and mints permanent rmm_ token
	tmpStore2 := filepath.Join(t.TempDir(), "store2.json")
	cfgOn := &Config{
		Server: ServerConfig{StorePath: tmpStore2},
		Services: ServicesConfig{
			RomM: RomMServiceConfig{
				Enabled:                           true,
				InternalURL:                       rommSrv.URL,
				AdminToken:                        "admin-tok",
				AllowPasswordResetForExpiredToken: true,
				RequiredGroups:                    []string{"GG_RomM"},
			},
		},
	}
	applyConfigDefaults(cfgOn)
	storeOn, _ := newStore(tmpStore2)
	_ = storeOn.Update("legacyuser", func(r *UserCredentialRecord) { r.RomMAPIToken = expiredJWT })
	tok, err := newProvisioner(cfgOn, storeOn).provisionRomM(context.Background(), "legacyuser", "legacy@home.lan", []string{"GG_RomM"})
	if err != nil {
		t.Fatalf("expected reset & mint success, got: %v", err)
	}
	if tok != "rmm_after_reset_42" {
		t.Fatalf("expected rmm_after_reset_42, got %q", tok)
	}
	rec, ok := storeOn.Get("legacyuser")
	if !ok || rec.RomMPassword == "" || rec.RomMPassword != updatedFormPass {
		t.Fatalf("expected new password persisted in store")
	}
}

func TestProvisionRomMUsesRealRomsWriteScopeAndUpgradesNonAdAdmin(t *testing.T) {
	validRomMScopes := map[string]bool{
		"me.read": true, "me.write": true,
		"platforms.read": true, "platforms.write": true,
		"roms.read": true, "roms.write": true,
		"roms.user.read": true, "roms.user.write": true,
		"assets.read": true, "assets.write": true,
		"firmware.read": true, "firmware.write": true,
		"devices.read": true, "devices.write": true,
		"collections.read": true, "collections.write": true,
		"tasks.run": true, "users.read": true, "users.write": true,
	}
	var grantedJWTScopes map[string]bool
	var tokenScopes []string
	var clientTokenBodies []string
	rommSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/api/token":
			_ = r.ParseForm()
			scopeStr := r.Form.Get("scope")
			tokenScopes = append(tokenScopes, scopeStr)
			granted := make(map[string]bool)
			for _, sc := range strings.Fields(scopeStr) {
				if !validRomMScopes[sc] {
					w.WriteHeader(http.StatusForbidden)
					_ = json.NewEncoder(w).Encode(map[string]any{"detail": "Insufficient scope"})
					return
				}
				granted[sc] = true
			}
			grantedJWTScopes = granted
			_ = json.NewEncoder(w).Encode(map[string]any{"access_token": "jwt-romm-admin"})
		case r.Method == http.MethodPost && r.URL.Path == "/api/client-tokens":
			body, _ := io.ReadAll(r.Body)
			var req struct {
				Name   string   `json:"name"`
				Scopes []string `json:"scopes"`
			}
			if err := json.Unmarshal(body, &req); err != nil {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			for _, sc := range req.Scopes {
				if !grantedJWTScopes[sc] {
					w.WriteHeader(http.StatusForbidden)
					_ = json.NewEncoder(w).Encode(map[string]any{"detail": "Requested scopes exceed your permissions"})
					return
				}
			}
			clientTokenBodies = append(clientTokenBodies, string(body))
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(map[string]any{"raw_token": "rmm_upgraded_romm_admin"})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer rommSrv.Close()

	tmpStore := filepath.Join(t.TempDir(), "store.json")
	cfg := &Config{
		Server: ServerConfig{StorePath: tmpStore},
		Services: ServicesConfig{
			RomM: RomMServiceConfig{
				Enabled:        true,
				InternalURL:    rommSrv.URL,
				AdminToken:     "admin-tok",
				RequiredGroups: []string{"GG_RomM"},
				AdminGroups:    []string{"GG_Admins"},
			},
		},
	}
	applyConfigDefaults(cfg)
	store, _ := newStore(tmpStore)
	_ = store.Update("rommadmin", func(r *UserCredentialRecord) {
		r.RomMAPIToken = "rmm_legacy_v2_no_write"
		r.RomMPassword = "saved-romm-password"
		r.RomMTokenScopesVersion = 2
	})

	// User is NOT in Windows/AD GG_Admins, only GG_RomM — still upgrades from v2 to v3 and gets roms.write
	tok, err := newProvisioner(cfg, store).provisionRomM(context.Background(), "rommadmin", "rommadmin@home.lan", []string{"GG_RomM"})
	if err != nil {
		t.Fatalf("expected upgrade success, got: %v", err)
	}
	if tok != "rmm_upgraded_romm_admin" {
		t.Fatalf("expected rmm_upgraded_romm_admin, got %q", tok)
	}
	if len(tokenScopes) != 1 || !strings.Contains(tokenScopes[0], "roms.write") || strings.Contains(tokenScopes[0], "roms.delete") {
		t.Fatalf("expected single /api/token call with roms.write and no roms.delete, got %v", tokenScopes)
	}
	if len(clientTokenBodies) != 1 || !strings.Contains(clientTokenBodies[0], "roms.write") || strings.Contains(clientTokenBodies[0], "roms.delete") {
		t.Fatalf("expected single /api/client-tokens call with roms.write and no roms.delete, got %v", clientTokenBodies)
	}
	rec, ok := store.Get("rommadmin")
	if !ok || rec.RomMTokenScopesVersion != currentRomMTokenScopesVersion {
		t.Fatalf("expected RomMTokenScopesVersion=%d, got %d", currentRomMTokenScopesVersion, rec.RomMTokenScopesVersion)
	}
}
