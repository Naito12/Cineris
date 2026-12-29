package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/netip"
	"net/url"
	"strings"
	"time"
)

type UserIdentity struct {
	Username string
	Email    string
	Name     string
	Groups   []string
	Warnings []string
}

type SuwayomiBundle struct {
	Name            string `json:"name"`
	BaseURL         string `json:"baseUrl"`
	LanBaseURL      string `json:"lanBaseUrl,omitempty"`
	EndpointPath    string `json:"endpointPath"`
	AuthHeaderName  string `json:"authHeaderName"`
	AuthHeaderValue string `json:"authHeaderValue,omitempty"`
}

type ProvisioningBundle struct {
	Username            string            `json:"username"`
	Email               string            `json:"email"`
	Groups              []string          `json:"groups"`
	PlexURL             string            `json:"plexUrl,omitempty"`
	PlexServerName      string            `json:"plexServerName,omitempty"`
	PlexToken           string            `json:"plexToken,omitempty"`
	JellyfinURL         string            `json:"jellyfinUrl,omitempty"`
	JellyfinToken       string            `json:"jellyfinToken,omitempty"`
	JellyfinUserID      string            `json:"jellyfinUserId,omitempty"`
	JellyfinUsername    string            `json:"jellyfinUsername,omitempty"`
	KavitaURL           string            `json:"kavitaUrl,omitempty"`
	KavitaAPIKey        string            `json:"kavitaApiKey,omitempty"`
	KomgaURL            string            `json:"komgaUrl,omitempty"`
	KomgaAPIKey         string            `json:"komgaApiKey,omitempty"`
	AudiobookshelfURL   string            `json:"audiobookshelfUrl,omitempty"`
	AudiobookshelfToken string            `json:"audiobookshelfToken,omitempty"`
	RomMURL             string            `json:"rommUrl,omitempty"`
	RomMAPIToken        string            `json:"rommApiToken,omitempty"`
	RadarrURL           string            `json:"radarrUrl,omitempty"`
	RadarrAPIKey        string            `json:"radarrApiKey,omitempty"`
	SonarrURL           string            `json:"sonarrUrl,omitempty"`
	SonarrAPIKey        string            `json:"sonarrApiKey,omitempty"`
	ChaptarrURL         string            `json:"chaptarrUrl,omitempty"`
	ChaptarrAPIKey      string            `json:"chaptarrApiKey,omitempty"`
	KapowarrURL         string            `json:"kapowarrUrl,omitempty"`
	KapowarrAPIKey      string            `json:"kapowarrApiKey,omitempty"`
	BazarrURL           string            `yaml:"-" json:"bazarrUrl,omitempty"`
	BazarrAPIKey        string            `json:"bazarrApiKey,omitempty"`
	ROMarrURL           string            `json:"romarrUrl,omitempty"`
	ROMarrAPIKey        string            `json:"romarrApiKey,omitempty"`
	Suwayomi            *SuwayomiBundle   `json:"suwayomi,omitempty"`
	LanURLs             map[string]string `json:"lanUrls,omitempty"`
	TailscaleControlURL string            `json:"tailscaleControlUrl,omitempty"`
	ConfiguredServices  []string          `json:"configuredServices"`
	Warnings            []string          `json:"warnings,omitempty"`
}

type ServicePreview struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	ClientURL string `json:"clientUrl"`
	LanURL    string `json:"lanUrl,omitempty"`
	Category  string `json:"category"`
	ViaVPN    bool   `json:"viaVpn"`
}

type Provisioner struct {
	cfg   *Config
	store *Store
	http  *http.Client
}

func newProvisioner(cfg *Config, store *Store) *Provisioner {
	return &Provisioner{
		cfg:   cfg,
		store: store,
		http:  &http.Client{Timeout: 20 * time.Second},
	}
}

func isLikelyVpnURL(rawURL string) bool {
	u, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil {
		return false
	}
	host := strings.ToLower(strings.Trim(u.Hostname(), "[]"))
	if host == "" {
		return false
	}
	if strings.HasSuffix(host, ".ts.net") ||
		strings.HasSuffix(host, ".local") ||
		strings.HasSuffix(host, ".lan") ||
		strings.HasSuffix(host, ".internal") ||
		!strings.Contains(host, ".") {
		return true
	}
	addr, err := netip.ParseAddr(host)
	if err != nil {
		return false
	}
	addr = addr.Unmap()
	privatePrefixes := []string{
		"100.64.0.0/10",
		"fd7a:115c:a1e0::/48",
		"10.0.0.0/8",
		"172.16.0.0/12",
		"192.168.0.0/16",
	}
	for _, p := range privatePrefixes {
		if pref, perr := netip.ParsePrefix(p); perr == nil && pref.Contains(addr) {
			return true
		}
	}
	return false
}

func (p *Provisioner) PreviewServices(userGroups []string) []ServicePreview {
	sc := p.cfg.Services
	out := make([]ServicePreview, 0)
	add := func(id, name, clientURL, lanURL, category string) {
		effectiveLan := strings.TrimRight(strings.TrimSpace(lanURL), "/")
		if strings.EqualFold(effectiveLan, strings.TrimRight(strings.TrimSpace(clientURL), "/")) {
			effectiveLan = ""
		}
		out = append(out, ServicePreview{
			ID:        id,
			Name:      name,
			ClientURL: clientURL,
			LanURL:    effectiveLan,
			Category:  category,
			ViaVPN:    isLikelyVpnURL(clientURL),
		})
	}
	if sc.Plex.Enabled && sc.Plex.ClientURL != "" && matchesGroups(userGroups, sc.Plex.RequiredGroups) {
		add("plex", "Plex", sc.Plex.ClientURL, sc.Plex.LanURL, "Vidéo")
	}
	if sc.Jellyfin.Enabled && sc.Jellyfin.ClientURL != "" && matchesGroups(userGroups, sc.Jellyfin.RequiredGroups) {
		add("jellyfin", "Jellyfin", sc.Jellyfin.ClientURL, sc.Jellyfin.LanURL, "Vidéo")
	}
	if sc.Kavita.Enabled && sc.Kavita.ClientURL != "" && matchesGroups(userGroups, sc.Kavita.RequiredGroups) {
		add("kavita", "Kavita", sc.Kavita.ClientURL, sc.Kavita.LanURL, "Livres & Mangas")
	}
	if sc.Komga.Enabled && sc.Komga.ClientURL != "" && matchesGroups(userGroups, sc.Komga.RequiredGroups) {
		add("komga", "Komga", sc.Komga.ClientURL, sc.Komga.LanURL, "Livres & Mangas")
	}
	if sc.Audiobookshelf.Enabled && sc.Audiobookshelf.ClientURL != "" && matchesGroups(userGroups, sc.Audiobookshelf.RequiredGroups) {
		add("audiobookshelf", "Audiobookshelf", sc.Audiobookshelf.ClientURL, sc.Audiobookshelf.LanURL, "Livres audio")
	}
	if sc.RomM.Enabled && sc.RomM.ClientURL != "" && matchesGroups(userGroups, sc.RomM.RequiredGroups) {
		add("romm", "RomM", sc.RomM.ClientURL, sc.RomM.LanURL, "Jeux")
	}
	if sc.Radarr.Enabled && sc.Radarr.ClientURL != "" && matchesGroups(userGroups, sc.Radarr.RequiredGroups) {
		add("radarr", "Radarr", sc.Radarr.ClientURL, sc.Radarr.LanURL, "Téléchargements")
	}
	if sc.Sonarr.Enabled && sc.Sonarr.ClientURL != "" && matchesGroups(userGroups, sc.Sonarr.RequiredGroups) {
		add("sonarr", "Sonarr", sc.Sonarr.ClientURL, sc.Sonarr.LanURL, "Téléchargements")
	}
	if sc.Chaptarr.Enabled && sc.Chaptarr.ClientURL != "" && matchesGroups(userGroups, sc.Chaptarr.RequiredGroups) {
		add("chaptarr", "Chaptarr", sc.Chaptarr.ClientURL, sc.Chaptarr.LanURL, "Téléchargements")
	}
	if sc.Kapowarr.Enabled && sc.Kapowarr.ClientURL != "" && matchesGroups(userGroups, sc.Kapowarr.RequiredGroups) {
		add("kapowarr", "Kapowarr", sc.Kapowarr.ClientURL, sc.Kapowarr.LanURL, "Téléchargements")
	}
	if sc.Bazarr.Enabled && sc.Bazarr.ClientURL != "" && matchesGroups(userGroups, sc.Bazarr.RequiredGroups) {
		add("bazarr", "Bazarr", sc.Bazarr.ClientURL, sc.Bazarr.LanURL, "Téléchargements")
	}
	if sc.ROMarr.Enabled && sc.ROMarr.ClientURL != "" && matchesGroups(userGroups, sc.ROMarr.RequiredGroups) {
		add("romarr", "ROMarr", sc.ROMarr.ClientURL, sc.ROMarr.LanURL, "Téléchargements")
	}
	if sc.Suwayomi.Enabled && sc.Suwayomi.ClientURL != "" && matchesGroups(userGroups, sc.Suwayomi.RequiredGroups) {
		add("suwayomi", sc.Suwayomi.Name, sc.Suwayomi.ClientURL, sc.Suwayomi.LanURL, "Livres & Mangas")
	}
	return out
}

func (p *Provisioner) ProvisionUser(ctx context.Context, id UserIdentity) ProvisioningBundle {
	return p.ProvisionUserSelected(ctx, id, nil)
}

func (p *Provisioner) ProvisionUserSelected(ctx context.Context, id UserIdentity, selectedIDs []string) ProvisioningBundle {
	selected := make(map[string]struct{}, len(selectedIDs))
	filterBySelection := len(selectedIDs) > 0
	for _, s := range selectedIDs {
		k := strings.ToLower(strings.TrimSpace(s))
		if k != "" {
			selected[k] = struct{}{}
		}
	}
	isSelected := func(serviceID string) bool {
		if !filterBySelection {
			return true
		}
		_, ok := selected[strings.ToLower(serviceID)]
		return ok
	}

	email := strings.TrimSpace(id.Email)
	if email == "" {
		email = fmt.Sprintf("%s@%s", strings.ToLower(strings.TrimSpace(id.Username)), p.cfg.Server.EmailDomainFallback)
	}
	groups := id.Groups
	if groups == nil {
		groups = []string{}
	}
	bundle := ProvisioningBundle{
		Username:            id.Username,
		Email:               email,
		Groups:              groups,
		TailscaleControlURL: p.cfg.VPN.TailscaleControlURL,
		ConfiguredServices:  []string{},
	}
	sc := p.cfg.Services
	setLanURL := func(id, lanURL, remoteURL string) {
		cleanLan := strings.TrimRight(strings.TrimSpace(lanURL), "/")
		cleanRemote := strings.TrimRight(strings.TrimSpace(remoteURL), "/")
		if cleanLan == "" || strings.EqualFold(cleanLan, cleanRemote) {
			return
		}
		if bundle.LanURLs == nil {
			bundle.LanURLs = make(map[string]string)
		}
		bundle.LanURLs[id] = cleanLan
	}

	if isSelected("plex") && sc.Plex.Enabled && sc.Plex.ClientURL != "" && matchesGroups(groups, sc.Plex.RequiredGroups) {
		bundle.PlexURL = sc.Plex.ClientURL
		setLanURL("plex", sc.Plex.LanURL, sc.Plex.ClientURL)
		bundle.PlexServerName = sc.Plex.ServerName
		if strings.TrimSpace(sc.Plex.SharedToken) != "" {
			bundle.PlexToken = strings.TrimSpace(sc.Plex.SharedToken)
		}
		bundle.ConfiguredServices = append(bundle.ConfiguredServices, "Plex")
	}

	if isSelected("kavita") && sc.Kavita.Enabled && sc.Kavita.InternalURL != "" && matchesGroups(groups, sc.Kavita.RequiredGroups) {
		key, err := p.provisionKavita(ctx, id.Username, email, groups)
		bundle.KavitaURL = sc.Kavita.ClientURL
		setLanURL("kavita", sc.Kavita.LanURL, sc.Kavita.ClientURL)
		bundle.ConfiguredServices = append(bundle.ConfiguredServices, "Kavita")
		if err != nil {
			bundle.Warnings = append(bundle.Warnings, fmt.Sprintf("Kavita : compte déjà existant ou non provisionnable (%s) — URL mise à jour (clé API existante conservée dans Cineris).", err.Error()))
		} else {
			bundle.KavitaAPIKey = key
		}
	}

	if isSelected("romm") && sc.RomM.Enabled && sc.RomM.InternalURL != "" && matchesGroups(groups, sc.RomM.RequiredGroups) {
		tok, err := p.provisionRomM(ctx, id.Username, email, groups)
		bundle.RomMURL = sc.RomM.ClientURL
		setLanURL("romm", sc.RomM.LanURL, sc.RomM.ClientURL)
		bundle.ConfiguredServices = append(bundle.ConfiguredServices, "RomM")
		if err != nil {
			bundle.Warnings = append(bundle.Warnings, fmt.Sprintf("RomM : compte déjà existant ou non provisionnable (%s) — URL mise à jour (clé API existante conservée dans Cineris).", err.Error()))
		} else {
			bundle.RomMAPIToken = tok
		}
	}

	if isSelected("jellyfin") && sc.Jellyfin.Enabled && sc.Jellyfin.InternalURL != "" && matchesGroups(groups, sc.Jellyfin.RequiredGroups) {
		tok, uid, err := p.provisionJellyfin(ctx, id.Username, groups)
		bundle.JellyfinURL = sc.Jellyfin.ClientURL
		setLanURL("jellyfin", sc.Jellyfin.LanURL, sc.Jellyfin.ClientURL)
		bundle.ConfiguredServices = append(bundle.ConfiguredServices, "Jellyfin")
		if err != nil {
			bundle.Warnings = append(bundle.Warnings, fmt.Sprintf("Jellyfin : compte déjà existant ou non provisionnable (%s) — URL mise à jour (clé API existante conservée dans Cineris).", err.Error()))
		} else {
			bundle.JellyfinToken = tok
			bundle.JellyfinUserID = uid
			bundle.JellyfinUsername = id.Username
		}
	}

	if isSelected("komga") && sc.Komga.Enabled && sc.Komga.InternalURL != "" && matchesGroups(groups, sc.Komga.RequiredGroups) {
		key, err := p.provisionKomga(ctx, email, groups)
		bundle.KomgaURL = sc.Komga.ClientURL
		setLanURL("komga", sc.Komga.LanURL, sc.Komga.ClientURL)
		bundle.ConfiguredServices = append(bundle.ConfiguredServices, "Komga")
		if err != nil {
			bundle.Warnings = append(bundle.Warnings, fmt.Sprintf("Komga : compte déjà existant ou non provisionnable (%s) — URL mise à jour (clé API existante conservée dans Cineris).", err.Error()))
		} else {
			bundle.KomgaAPIKey = key
		}
	}

	if isSelected("audiobookshelf") && sc.Audiobookshelf.Enabled && sc.Audiobookshelf.InternalURL != "" && matchesGroups(groups, sc.Audiobookshelf.RequiredGroups) {
		tok, err := p.provisionAudiobookshelf(ctx, id.Username, email, groups)
		bundle.AudiobookshelfURL = sc.Audiobookshelf.ClientURL
		setLanURL("audiobookshelf", sc.Audiobookshelf.LanURL, sc.Audiobookshelf.ClientURL)
		bundle.ConfiguredServices = append(bundle.ConfiguredServices, "Audiobookshelf")
		if err != nil {
			bundle.Warnings = append(bundle.Warnings, fmt.Sprintf("Audiobookshelf : compte déjà existant ou non provisionnable (%s) — URL mise à jour (clé API existante conservée dans Cineris).", err.Error()))
		} else {
			bundle.AudiobookshelfToken = tok
		}
	}

	if isSelected("radarr") && sc.Radarr.Enabled && sc.Radarr.ClientURL != "" && sc.Radarr.APIKey != "" && matchesGroups(groups, sc.Radarr.RequiredGroups) {
		bundle.RadarrURL = sc.Radarr.ClientURL
		bundle.RadarrAPIKey = sc.Radarr.APIKey
		setLanURL("radarr", sc.Radarr.LanURL, sc.Radarr.ClientURL)
		bundle.ConfiguredServices = append(bundle.ConfiguredServices, "Radarr")
	}
	if isSelected("sonarr") && sc.Sonarr.Enabled && sc.Sonarr.ClientURL != "" && sc.Sonarr.APIKey != "" && matchesGroups(groups, sc.Sonarr.RequiredGroups) {
		bundle.SonarrURL = sc.Sonarr.ClientURL
		bundle.SonarrAPIKey = sc.Sonarr.APIKey
		setLanURL("sonarr", sc.Sonarr.LanURL, sc.Sonarr.ClientURL)
		bundle.ConfiguredServices = append(bundle.ConfiguredServices, "Sonarr")
	}
	if isSelected("chaptarr") && sc.Chaptarr.Enabled && sc.Chaptarr.ClientURL != "" && sc.Chaptarr.APIKey != "" && matchesGroups(groups, sc.Chaptarr.RequiredGroups) {
		bundle.ChaptarrURL = sc.Chaptarr.ClientURL
		bundle.ChaptarrAPIKey = sc.Chaptarr.APIKey
		setLanURL("chaptarr", sc.Chaptarr.LanURL, sc.Chaptarr.ClientURL)
		bundle.ConfiguredServices = append(bundle.ConfiguredServices, "Chaptarr")
	}
	if isSelected("kapowarr") && sc.Kapowarr.Enabled && sc.Kapowarr.ClientURL != "" && sc.Kapowarr.APIKey != "" && matchesGroups(groups, sc.Kapowarr.RequiredGroups) {
		bundle.KapowarrURL = sc.Kapowarr.ClientURL
		bundle.KapowarrAPIKey = sc.Kapowarr.APIKey
		setLanURL("kapowarr", sc.Kapowarr.LanURL, sc.Kapowarr.ClientURL)
		bundle.ConfiguredServices = append(bundle.ConfiguredServices, "Kapowarr")
	}
	if isSelected("bazarr") && sc.Bazarr.Enabled && sc.Bazarr.ClientURL != "" && sc.Bazarr.APIKey != "" && matchesGroups(groups, sc.Bazarr.RequiredGroups) {
		bundle.BazarrURL = sc.Bazarr.ClientURL
		bundle.BazarrAPIKey = sc.Bazarr.APIKey
		setLanURL("bazarr", sc.Bazarr.LanURL, sc.Bazarr.ClientURL)
		bundle.ConfiguredServices = append(bundle.ConfiguredServices, "Bazarr")
	}
	if isSelected("romarr") && sc.ROMarr.Enabled && sc.ROMarr.ClientURL != "" && matchesGroups(groups, sc.ROMarr.RequiredGroups) {
		bundle.ROMarrURL = sc.ROMarr.ClientURL
		bundle.ROMarrAPIKey = sc.ROMarr.APIKey
		setLanURL("romarr", sc.ROMarr.LanURL, sc.ROMarr.ClientURL)
		bundle.ConfiguredServices = append(bundle.ConfiguredServices, "ROMarr")
	}
	if isSelected("suwayomi") && sc.Suwayomi.Enabled && sc.Suwayomi.ClientURL != "" && matchesGroups(groups, sc.Suwayomi.RequiredGroups) {
		bundle.Suwayomi = &SuwayomiBundle{
			Name:            sc.Suwayomi.Name,
			BaseURL:         sc.Suwayomi.ClientURL,
			LanBaseURL:      sc.Suwayomi.LanURL,
			EndpointPath:    sc.Suwayomi.EndpointPath,
			AuthHeaderName:  sc.Suwayomi.AuthHeaderName,
			AuthHeaderValue: sc.Suwayomi.AuthHeaderValue,
		}
		setLanURL("suwayomi", sc.Suwayomi.LanURL, sc.Suwayomi.ClientURL)
		bundle.ConfiguredServices = append(bundle.ConfiguredServices, sc.Suwayomi.Name)
	}

	return bundle
}

func (p *Provisioner) provisionKavita(ctx context.Context, username, email string, groups []string) (string, error) {
	cfg := p.cfg.Services.Kavita
	if rec, ok := p.store.Get(username); ok && rec.KavitaAPIKey != "" {
		return rec.KavitaAPIKey, nil
	}
	if strings.TrimSpace(cfg.AdminAPIKey) == "" {
		return "", fmt.Errorf("admin_api_key manquant")
	}
	authURL := cfg.InternalURL + "/api/Plugin/authenticate?apiKey=" + url.QueryEscape(cfg.AdminAPIKey) + "&pluginName=CinerisProvisioner"
	code, body, err := p.doJSON(ctx, http.MethodPost, authURL, nil, nil)
	if err != nil || code < 200 || code >= 300 {
		return "", fmt.Errorf("auth admin échouée (HTTP %d)", code)
	}
	var authResp struct {
		Token string `json:"token"`
	}
	if err := json.Unmarshal(body, &authResp); err != nil || authResp.Token == "" {
		return "", fmt.Errorf("token admin Kavita invalide")
	}
	adminHdr := map[string]string{"Authorization": "Bearer " + authResp.Token}

	// Résoudre bibliothèques par défaut si non spécifiées
	libs := cfg.DefaultLibraries
	if len(libs) == 0 {
		lCode, lBody, _ := p.doJSON(ctx, http.MethodGet, cfg.InternalURL+"/api/Library/libraries", nil, adminHdr)
		if lCode >= 200 && lCode < 300 {
			var libArr []struct {
				ID int `json:"id"`
			}
			if json.Unmarshal(lBody, &libArr) == nil {
				for _, l := range libArr {
					libs = append(libs, l.ID)
				}
			}
		}
	}

	roles := cfg.DefaultRoles
	if len(roles) == 0 {
		roles = []string{"Login", "Download"}
	}
	if matchesGroups(groups, cfg.AdminGroups) {
		roles = append(roles, "Admin")
	}

	// Invite l'utilisateur
	invitePayload := map[string]any{
		"email":     email,
		"roles":     roles,
		"libraries": libs,
		"ageRestriction": map[string]any{
			"ageRating":       -1,
			"includeUnknowns": true,
		},
	}
	iCode, iBody, err := p.doJSON(ctx, http.MethodPost, cfg.InternalURL+"/api/Account/invite", invitePayload, adminHdr)
	if err != nil || iCode < 200 || iCode >= 300 {
		return "", fmt.Errorf("invite Kavita échouée (HTTP %d)", iCode)
	}
	var invResp struct {
		EmailLink string `json:"emailLink"`
	}
	_ = json.Unmarshal(iBody, &invResp)
	parsedLink, err := url.Parse(invResp.EmailLink)
	tokenParam := ""
	if err == nil {
		tokenParam = parsedLink.Query().Get("token")
	}
	if tokenParam == "" {
		return "", fmt.Errorf("token d'invitation Kavita introuvable (vérifiez si l'email existe déjà)")
	}

	password := randomSecret(24)
	confirmPayload := map[string]any{
		"email":    email,
		"token":    tokenParam,
		"password": password,
		"username": username,
	}
	cCode, _, err := p.doJSON(ctx, http.MethodPost, cfg.InternalURL+"/api/Account/confirm-email", confirmPayload, nil)
	if err != nil || cCode < 200 || cCode >= 300 {
		return "", fmt.Errorf("confirmation compte Kavita échouée (HTTP %d)", cCode)
	}

	loginPayload := map[string]any{
		"username": username,
		"password": password,
	}
	lCode, lBody, err := p.doJSON(ctx, http.MethodPost, cfg.InternalURL+"/api/Account/login", loginPayload, nil)
	if err != nil || lCode < 200 || lCode >= 300 {
		return "", fmt.Errorf("login compte Kavita échoué (HTTP %d)", lCode)
	}
	var loginResp struct {
		Token  string `json:"token"`
		APIKey string `json:"apiKey"`
	}
	if err := json.Unmarshal(lBody, &loginResp); err != nil {
		return "", fmt.Errorf("réponse login Kavita invalide")
	}
	apiKey := strings.TrimSpace(loginResp.APIKey)
	if apiKey == "" && loginResp.Token != "" {
		userHdr := map[string]string{"Authorization": "Bearer " + loginResp.Token}
		kCode, kBody, _ := p.doJSON(ctx, http.MethodPost, cfg.InternalURL+"/api/Users/auth-key", map[string]any{
			"name":       "Cineris",
			"expiresUtc": nil,
		}, userHdr)
		if kCode >= 200 && kCode < 300 {
			var kResp map[string]any
			if json.Unmarshal(kBody, &kResp) == nil {
				if v, ok := kResp["key"].(string); ok {
					apiKey = strings.TrimSpace(v)
				} else if v, ok := kResp["apiKey"].(string); ok {
					apiKey = strings.TrimSpace(v)
				}
			}
		}
	}
	if apiKey == "" {
		return "", fmt.Errorf("clé API Kavita vide")
	}
	_ = p.store.Update(username, func(rec *UserCredentialRecord) {
		rec.Email = email
		rec.KavitaAPIKey = apiKey
	})
	return apiKey, nil
}

func isExpiredJWT(tok string) bool {
	parts := strings.Split(strings.TrimSpace(tok), ".")
	if len(parts) != 3 {
		return false
	}
	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return false
	}
	var claims struct {
		Exp int64 `json:"exp"`
	}
	if err := json.Unmarshal(payload, &claims); err != nil || claims.Exp == 0 {
		return false
	}
	return claims.Exp <= time.Now().Unix()+60
}

const currentRomMTokenScopesVersion = 3

func (p *Provisioner) mintRomMClientToken(ctx context.Context, baseURL, userJWT, username, password, role string) (string, bool) {
	fullScopes := []string{
		"me.read", "platforms.read", "platforms.write",
		"roms.read", "roms.write",
		"roms.user.read", "roms.user.write",
		"assets.read", "assets.write",
		"firmware.read", "firmware.write",
		"devices.read", "devices.write",
		"collections.read", "collections.write",
		"tasks.run",
	}
	editorScopes := []string{
		"me.read", "platforms.read", "platforms.write",
		"roms.read", "roms.write",
		"roms.user.read", "roms.user.write",
		"assets.read", "assets.write",
		"firmware.read", "collections.read", "collections.write",
	}
	romWriteScopes := []string{
		"me.read", "platforms.read",
		"roms.read", "roms.write",
		"roms.user.read", "roms.user.write",
		"assets.read", "assets.write",
		"firmware.read", "collections.read",
	}
	editorFallbackScopes := []string{
		"me.read", "platforms.read", "roms.read",
		"roms.user.read", "roms.user.write",
		"assets.read", "assets.write",
		"firmware.read", "collections.read",
	}
	viewerScopes := []string{
		"me.read", "platforms.read", "roms.read",
		"roms.user.read", "assets.read", "firmware.read", "collections.read",
	}
	minimalScopes := []string{"me.read", "platforms.read", "roms.read"}

	// Always try the full waterfall regardless of Windows/AD group mapping:
	// RomM itself caps scopes to the user's real RomM account role/permissions.
	_ = role
	scopeTiers := [][]string{fullScopes, editorScopes, romWriteScopes, editorFallbackScopes, viewerScopes, minimalScopes, nil}

	tryMint := func(authHeader string, tiers [][]string) (string, bool, bool) {
		for _, scopes := range tiers {
			payload := map[string]any{"name": "Cineris"}
			if scopes != nil {
				payload["scopes"] = scopes
			}
			code, body, err := p.doJSON(ctx, http.MethodPost, baseURL+"/api/client-tokens", payload, map[string]string{
				"Authorization": authHeader,
			})
			if err != nil {
				return "", false, false
			}
			if code >= 200 && code < 300 {
				var tr struct {
					RawToken string `json:"raw_token"`
					Token    string `json:"token"`
				}
				if json.Unmarshal(body, &tr) == nil {
					if tok := strings.TrimSpace(tr.RawToken); tok != "" {
						return tok, true, false
					}
					if tok := strings.TrimSpace(tr.Token); tok != "" {
						return tok, true, false
					}
				}
			}
			if code == http.StatusNotFound || code == http.StatusMethodNotAllowed {
				return "", false, true
			}
			if code != http.StatusBadRequest && code != http.StatusForbidden && code != http.StatusUnprocessableEntity {
				return "", false, false
			}
		}
		return "", false, false
	}

	if tok, ok, unsupported := tryMint("Bearer "+userJWT, scopeTiers); ok || unsupported {
		return tok, ok
	}
	if strings.TrimSpace(username) != "" && password != "" {
		basicAuth := "Basic " + base64.StdEncoding.EncodeToString([]byte(strings.TrimSpace(username)+":"+password))
		if tok, ok, _ := tryMint(basicAuth, scopeTiers); ok {
			return tok, true
		}
	}
	return "", false
}

type DiagnosticCheck struct {
	Service string `json:"service"`
	OK      bool   `json:"ok"`
	Detail  string `json:"detail"`
}

func (s *Server) RunStartupDiagnostics(ctx context.Context) []DiagnosticCheck {
	var checks []DiagnosticCheck
	add := func(service string, ok bool, detail string) {
		checks = append(checks, DiagnosticCheck{Service: service, OK: ok, Detail: detail})
		status := "OK"
		if !ok {
			status = "FAIL"
		}
		log.Printf("[provisioner][diag] %s: %s (%s)", service, status, detail)
	}

	sc := s.cfg.Services
	if s.cfg.LDAP.Enabled && strings.TrimSpace(s.cfg.LDAP.URL) != "" {
		if err := s.testLDAPConnection(ctx); err != nil {
			add("ldap", false, err.Error())
		} else {
			add("ldap", true, "connexion & bind OK")
		}
	}
	if sc.Kavita.Enabled && strings.TrimSpace(sc.Kavita.InternalURL) != "" {
		if strings.TrimSpace(sc.Kavita.AdminAPIKey) == "" {
			add("kavita", false, "admin_api_key manquant")
		} else {
			authURL := sc.Kavita.InternalURL + "/api/Plugin/authenticate?apiKey=" + url.QueryEscape(sc.Kavita.AdminAPIKey) + "&pluginName=CinerisProvisioner"
			code, _, err := s.provisioner.doJSON(ctx, http.MethodPost, authURL, nil, nil)
			switch {
			case err != nil:
				add("kavita", false, "injoignable")
			case code >= 200 && code < 300:
				add("kavita", true, "auth admin OK")
			case code == http.StatusUnauthorized || code == http.StatusForbidden:
				add("kavita", false, fmt.Sprintf("HTTP %d — vérifiez admin_api_key", code))
			default:
				add("kavita", false, fmt.Sprintf("HTTP %d", code))
			}
		}
	}
	if sc.RomM.Enabled && strings.TrimSpace(sc.RomM.InternalURL) != "" {
		hbCode, hbBody, hbErr := s.provisioner.doJSON(ctx, http.MethodGet, sc.RomM.InternalURL+"/api/heartbeat", nil, nil)
		ver := ""
		if hbErr == nil && hbCode >= 200 && hbCode < 300 {
			var hb struct {
				System struct {
					Version string `json:"VERSION"`
				} `json:"SYSTEM"`
			}
			if json.Unmarshal(hbBody, &hb) == nil && hb.System.Version != "" {
				ver = "v" + hb.System.Version
			}
		}
		if hbErr != nil {
			add("romm", false, "injoignable")
		} else if adminTok := strings.TrimSpace(sc.RomM.AdminToken); adminTok != "" {
			mCode, _, mErr := s.provisioner.doJSON(ctx, http.MethodGet, sc.RomM.InternalURL+"/api/users/me", nil, map[string]string{
				"Authorization": "Bearer " + adminTok,
			})
			if mErr == nil && mCode >= 200 && mCode < 300 {
				add("romm", true, strings.TrimSpace("auth admin OK "+ver))
			} else {
				add("romm", false, fmt.Sprintf("admin_token invalide (HTTP %d)", mCode))
			}
		} else if strings.TrimSpace(sc.RomM.AdminUsername) != "" && sc.RomM.AdminPassword != "" {
			if _, err := s.provisioner.rommLogin(ctx, sc.RomM.InternalURL, sc.RomM.AdminUsername, sc.RomM.AdminPassword); err != nil {
				add("romm", false, "auth admin échouée ("+err.Error()+")")
			} else {
				add("romm", true, strings.TrimSpace("auth admin OK "+ver))
			}
		} else {
			add("romm", false, "admin_token / identifiants admin manquants")
		}
	}
	if sc.Jellyfin.Enabled && strings.TrimSpace(sc.Jellyfin.InternalURL) != "" {
		code, _, err := s.provisioner.doJSON(ctx, http.MethodGet, sc.Jellyfin.InternalURL+"/System/Info/Public", nil, nil)
		if err != nil || code < 200 || code >= 300 {
			add("jellyfin", false, fmt.Sprintf("HTTP %d", code))
		} else {
			add("jellyfin", true, "serveur joignable")
		}
	}
	if sc.Komga.Enabled && strings.TrimSpace(sc.Komga.InternalURL) != "" {
		hdr := map[string]string{
			"Authorization": "Basic " + base64.StdEncoding.EncodeToString([]byte(sc.Komga.AdminEmail+":"+sc.Komga.AdminPassword)),
		}
		code, _, err := s.provisioner.doJSON(ctx, http.MethodGet, sc.Komga.InternalURL+"/api/v1/users/me", nil, hdr)
		if err != nil {
			add("komga", false, "injoignable")
		} else if code >= 200 && code < 300 {
			add("komga", true, "auth admin OK")
		} else {
			add("komga", false, fmt.Sprintf("HTTP %d — vérifiez identifiants admin", code))
		}
	}
	if sc.Audiobookshelf.Enabled && strings.TrimSpace(sc.Audiobookshelf.InternalURL) != "" {
		code, _, err := s.provisioner.doJSON(ctx, http.MethodGet, sc.Audiobookshelf.InternalURL+"/ping", nil, nil)
		if err != nil || code < 200 || code >= 300 {
			add("audiobookshelf", false, fmt.Sprintf("HTTP %d", code))
		} else {
			add("audiobookshelf", true, "serveur joignable")
		}
	}

	s.diagMu.Lock()
	s.lastDiagnostics = checks
	s.diagMu.Unlock()
	return checks
}

func (p *Provisioner) provisionRomM(ctx context.Context, username, email string, groups []string) (string, error) {
	cfg := p.cfg.Services.RomM
	role := "viewer"
	if matchesGroups(groups, cfg.AdminGroups) {
		role = "admin"
	} else if matchesGroups(groups, cfg.EditorGroups) {
		role = "editor"
	}

	if rec, ok := p.store.Get(username); ok && rec.RomMAPIToken != "" {
		if !isExpiredJWT(rec.RomMAPIToken) {
			needsScopeUpgrade := rec.RomMTokenScopesVersion < currentRomMTokenScopesVersion &&
				rec.RomMPassword != ""
			if needsScopeUpgrade {
				if userJWT, err := p.rommLogin(ctx, cfg.InternalURL, username, rec.RomMPassword); err == nil {
					finalTok := userJWT
					if rawTok, minted := p.mintRomMClientToken(ctx, cfg.InternalURL, userJWT, username, rec.RomMPassword, role); minted {
						finalTok = rawTok
					}
					_ = p.store.Update(username, func(r *UserCredentialRecord) {
						r.Email = email
						r.RomMAPIToken = finalTok
						r.RomMTokenScopesVersion = currentRomMTokenScopesVersion
					})
					return finalTok, nil
				}
			}
			return rec.RomMAPIToken, nil
		}
		if rec.RomMPassword == "" {
			if !cfg.AllowPasswordResetForExpiredToken {
				return "", fmt.Errorf("token RomM expiré en cache — reconnectez-vous dans Cineris ou recréez un Client Token dans RomM (ou activez allow_password_reset_for_expired_token)")
			}
			adminTok := strings.TrimSpace(cfg.AdminToken)
			if adminTok == "" {
				var err error
				adminTok, err = p.rommLogin(ctx, cfg.InternalURL, cfg.AdminUsername, cfg.AdminPassword)
				if err != nil {
					return "", fmt.Errorf("auth admin RomM : %w", err)
				}
			}
			adminHdr := map[string]string{"Authorization": "Bearer " + adminTok}
			uCode, uBody, uErr := p.doJSON(ctx, http.MethodGet, cfg.InternalURL+"/api/users", nil, adminHdr)
			if uErr != nil || uCode < 200 || uCode >= 300 {
				return "", fmt.Errorf("liste utilisateurs RomM échouée (HTTP %d)", uCode)
			}
			var users []struct {
				ID       int    `json:"id"`
				Username string `json:"username"`
			}
			if err := json.Unmarshal(uBody, &users); err != nil {
				return "", fmt.Errorf("réponse /api/users RomM invalide")
			}
			userID := 0
			for _, u := range users {
				if strings.EqualFold(strings.TrimSpace(u.Username), strings.TrimSpace(username)) {
					userID = u.ID
					break
				}
			}
			if userID <= 0 {
				return "", fmt.Errorf("utilisateur RomM %q introuvable pour réinitialisation", username)
			}
			newPassword := randomSecret(24)
			form := url.Values{}
			form.Set("password", newPassword)
			putReq, err := http.NewRequestWithContext(
				ctx,
				http.MethodPut,
				fmt.Sprintf("%s/api/users/%d", cfg.InternalURL, userID),
				strings.NewReader(form.Encode()),
			)
			if err != nil {
				return "", err
			}
			putReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			putReq.Header.Set("Accept", "application/json")
			putReq.Header.Set("Authorization", "Bearer "+adminTok)
			putResp, err := p.http.Do(putReq)
			if err != nil {
				return "", fmt.Errorf("réinitialisation mot de passe RomM impossible : %w", err)
			}
			putResp.Body.Close()
			if putResp.StatusCode < 200 || putResp.StatusCode >= 300 {
				return "", fmt.Errorf("réinitialisation mot de passe RomM échouée (HTTP %d)", putResp.StatusCode)
			}
			userJWT, err := p.rommLogin(ctx, cfg.InternalURL, username, newPassword)
			if err != nil {
				return "", fmt.Errorf("reconnexion RomM après réinitialisation : %w", err)
			}
			finalTok := userJWT
			if rawTok, minted := p.mintRomMClientToken(ctx, cfg.InternalURL, userJWT, username, newPassword, role); minted {
				finalTok = rawTok
			}
			_ = p.store.Update(username, func(r *UserCredentialRecord) {
				r.Email = email
				r.RomMPassword = newPassword
				r.RomMAPIToken = finalTok
				r.RomMTokenScopesVersion = currentRomMTokenScopesVersion
			})
			return finalTok, nil
		}
		userJWT, err := p.rommLogin(ctx, cfg.InternalURL, username, rec.RomMPassword)
		if err != nil {
			return "", fmt.Errorf("renouvellement token RomM échoué : %w", err)
		}
		finalTok := userJWT
		if rawTok, minted := p.mintRomMClientToken(ctx, cfg.InternalURL, userJWT, username, rec.RomMPassword, role); minted {
			finalTok = rawTok
		}
		_ = p.store.Update(username, func(r *UserCredentialRecord) {
			r.Email = email
			r.RomMAPIToken = finalTok
			r.RomMTokenScopesVersion = currentRomMTokenScopesVersion
		})
		return finalTok, nil
	}
	adminTok := strings.TrimSpace(cfg.AdminToken)
	if adminTok == "" {
		var err error
		adminTok, err = p.rommLogin(ctx, cfg.InternalURL, cfg.AdminUsername, cfg.AdminPassword)
		if err != nil {
			return "", fmt.Errorf("auth admin RomM : %w", err)
		}
	}
	adminHdr := map[string]string{"Authorization": "Bearer " + adminTok}

	password := randomSecret(24)
	createPayload := map[string]any{
		"username": username,
		"email":    email,
		"password": password,
		"role":     role,
	}
	cCode, _, err := p.doJSON(ctx, http.MethodPost, cfg.InternalURL+"/api/users", createPayload, adminHdr)
	if err != nil || (cCode < 200 || cCode >= 300) {
		return "", fmt.Errorf("création utilisateur RomM échouée (HTTP %d)", cCode)
	}

	userJWT, err := p.rommLogin(ctx, cfg.InternalURL, username, password)
	if err != nil {
		return "", fmt.Errorf("login utilisateur RomM : %w", err)
	}
	finalTok := userJWT
	if rawTok, minted := p.mintRomMClientToken(ctx, cfg.InternalURL, userJWT, username, password, role); minted {
		finalTok = rawTok
	}
	_ = p.store.Update(username, func(rec *UserCredentialRecord) {
		rec.Email = email
		rec.RomMPassword = password
		rec.RomMAPIToken = finalTok
		rec.RomMTokenScopesVersion = currentRomMTokenScopesVersion
	})
	return finalTok, nil
}

func (p *Provisioner) rommLogin(ctx context.Context, baseURL, username, password string) (string, error) {
	scopeCandidates := []string{
		"me.read me.write platforms.read platforms.write roms.read roms.write roms.user.read roms.user.write assets.read assets.write firmware.read firmware.write devices.read devices.write collections.read collections.write tasks.run users.read users.write",
		"me.read me.write platforms.read platforms.write roms.read roms.write roms.user.read roms.user.write assets.read assets.write firmware.read collections.read collections.write tasks.run",
		"me.read me.write platforms.read roms.read roms.write roms.user.read roms.user.write assets.read assets.write firmware.read collections.read collections.write",
		"me.read me.write platforms.read roms.read roms.user.read roms.user.write assets.read assets.write firmware.read collections.read",
		"me.read me.write platforms.read roms.read roms.user.read assets.read firmware.read collections.read",
		"me.read me.write platforms.read roms.read",
		"me.read platforms.read roms.read",
		"",
	}
	var lastCode int
	for _, scope := range scopeCandidates {
		form := url.Values{}
		form.Set("grant_type", "password")
		form.Set("username", username)
		form.Set("password", password)
		if scope != "" {
			form.Set("scope", scope)
		}
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, baseURL+"/api/token", strings.NewReader(form.Encode()))
		if err != nil {
			return "", err
		}
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		req.Header.Set("Accept", "application/json")
		resp, err := p.http.Do(req)
		if err != nil {
			return "", err
		}
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		if resp.StatusCode >= 200 && resp.StatusCode < 300 {
			var obj struct {
				AccessToken string `json:"access_token"`
			}
			if err := json.Unmarshal(body, &obj); err != nil || obj.AccessToken == "" {
				return "", fmt.Errorf("access_token absent")
			}
			return obj.AccessToken, nil
		}
		lastCode = resp.StatusCode
		if resp.StatusCode != http.StatusBadRequest && resp.StatusCode != http.StatusForbidden && resp.StatusCode != http.StatusUnprocessableEntity {
			return "", fmt.Errorf("HTTP %d", resp.StatusCode)
		}
	}
	return "", fmt.Errorf("HTTP %d", lastCode)
}

func (p *Provisioner) provisionJellyfin(ctx context.Context, username string, groups []string) (string, string, error) {
	cfg := p.cfg.Services.Jellyfin
	if rec, ok := p.store.Get(username); ok && rec.JellyfinToken != "" && rec.JellyfinUserID != "" {
		return rec.JellyfinToken, rec.JellyfinUserID, nil
	}
	if strings.TrimSpace(cfg.AdminAPIKey) == "" {
		return "", "", fmt.Errorf("admin_api_key manquant")
	}
	adminHdr := map[string]string{"X-Emby-Token": cfg.AdminAPIKey}
	password := randomSecret(24)

	cCode, cBody, err := p.doJSON(ctx, http.MethodPost, cfg.InternalURL+"/Users/New", map[string]any{
		"Name":     username,
		"Password": password,
	}, adminHdr)
	if err != nil || cCode < 200 || cCode >= 300 {
		return "", "", fmt.Errorf("création utilisateur Jellyfin échouée (HTTP %d)", cCode)
	}
	var created struct {
		ID string `json:"Id"`
	}
	_ = json.Unmarshal(cBody, &created)

	if created.ID != "" && matchesGroups(groups, cfg.AdminGroups) {
		_, _, _ = p.doJSON(ctx, http.MethodPost, cfg.InternalURL+"/Users/"+created.ID+"/Policy", map[string]any{
			"IsAdministrator": true,
		}, adminHdr)
	}

	authHdr := map[string]string{
		"X-Emby-Authorization": `MediaBrowser Client="Cineris", Device="Provisioner", DeviceId="cineris-provisioner", Version="1.0"`,
	}
	aCode, aBody, err := p.doJSON(ctx, http.MethodPost, cfg.InternalURL+"/Users/AuthenticateByName", map[string]any{
		"Username": username,
		"Pw":       password,
	}, authHdr)
	if err != nil || aCode < 200 || aCode >= 300 {
		return "", "", fmt.Errorf("auth utilisateur Jellyfin échouée (HTTP %d)", aCode)
	}
	var authResp struct {
		AccessToken string `json:"AccessToken"`
		User        struct {
			ID string `json:"Id"`
		} `json:"User"`
	}
	if err := json.Unmarshal(aBody, &authResp); err != nil || authResp.AccessToken == "" {
		return "", "", fmt.Errorf("token Jellyfin absent")
	}
	uid := authResp.User.ID
	if uid == "" {
		uid = created.ID
	}
	_ = p.store.Update(username, func(rec *UserCredentialRecord) {
		rec.JellyfinToken = authResp.AccessToken
		rec.JellyfinUserID = uid
	})
	return authResp.AccessToken, uid, nil
}

func (p *Provisioner) provisionKomga(ctx context.Context, email string, groups []string) (string, error) {
	cfg := p.cfg.Services.Komga
	userKey := strings.Split(email, "@")[0]
	if rec, ok := p.store.Get(userKey); ok && rec.KomgaAPIKey != "" {
		return rec.KomgaAPIKey, nil
	}
	adminHdr := map[string]string{
		"Authorization": "Basic " + base64.StdEncoding.EncodeToString([]byte(cfg.AdminEmail+":"+cfg.AdminPassword)),
	}
	roles := []string{"USER"}
	if matchesGroups(groups, cfg.AdminGroups) {
		roles = append(roles, "ADMIN")
	}
	password := randomSecret(24)
	cCode, _, err := p.doJSON(ctx, http.MethodPost, cfg.InternalURL+"/api/v2/users", map[string]any{
		"email":    email,
		"password": password,
		"roles":    roles,
	}, adminHdr)
	if err != nil || cCode < 200 || cCode >= 300 {
		return "", fmt.Errorf("création utilisateur Komga échouée (HTTP %d)", cCode)
	}
	userHdr := map[string]string{
		"Authorization": "Basic " + base64.StdEncoding.EncodeToString([]byte(email+":"+password)),
	}
	kCode, kBody, err := p.doJSON(ctx, http.MethodPost, cfg.InternalURL+"/api/v2/users/me/api-keys", map[string]any{
		"comment": "Cineris",
	}, userHdr)
	if err != nil || kCode < 200 || kCode >= 300 {
		return "", fmt.Errorf("création clé API Komga échouée (HTTP %d)", kCode)
	}
	var kResp struct {
		Key string `json:"key"`
	}
	if err := json.Unmarshal(kBody, &kResp); err != nil || kResp.Key == "" {
		return "", fmt.Errorf("clé API Komga absente")
	}
	_ = p.store.Update(userKey, func(rec *UserCredentialRecord) {
		rec.Email = email
		rec.KomgaAPIKey = kResp.Key
	})
	return kResp.Key, nil
}

func (p *Provisioner) provisionAudiobookshelf(ctx context.Context, username, email string, groups []string) (string, error) {
	cfg := p.cfg.Services.Audiobookshelf
	if rec, ok := p.store.Get(username); ok && rec.AudiobookshelfToken != "" {
		return rec.AudiobookshelfToken, nil
	}
	if strings.TrimSpace(cfg.AdminToken) == "" {
		return "", fmt.Errorf("admin_token manquant")
	}
	adminHdr := map[string]string{"Authorization": "Bearer " + cfg.AdminToken}
	// Try to reuse token if the user already exists in Audiobookshelf.
	if lCode, lBody, lErr := p.doJSON(ctx, http.MethodGet, cfg.InternalURL+"/api/users", nil, adminHdr); lErr == nil && lCode >= 200 && lCode < 300 {
		var listResp struct {
			Users []struct {
				Username string `json:"username"`
				Email    string `json:"email"`
				Token    string `json:"token"`
			} `json:"users"`
		}
		if json.Unmarshal(lBody, &listResp) == nil {
			for _, u := range listResp.Users {
				if (strings.EqualFold(u.Username, username) || (email != "" && strings.EqualFold(u.Email, email))) && strings.TrimSpace(u.Token) != "" {
					tok := strings.TrimSpace(u.Token)
					_ = p.store.Update(username, func(rec *UserCredentialRecord) {
						rec.Email = email
						rec.AudiobookshelfToken = tok
					})
					return tok, nil
				}
			}
		}
	}
	userType := "user"
	if matchesGroups(groups, cfg.AdminGroups) {
		userType = "admin"
	}
	password := randomSecret(24)
	cCode, cBody, err := p.doJSON(ctx, http.MethodPost, cfg.InternalURL+"/api/users", map[string]any{
		"username": username,
		"email":    email,
		"password": password,
		"type":     userType,
		"isActive": true,
	}, adminHdr)
	if err != nil || cCode < 200 || cCode >= 300 {
		return "", fmt.Errorf("création utilisateur Audiobookshelf échouée (HTTP %d)", cCode)
	}
	var cResp struct {
		User struct {
			Token string `json:"token"`
		} `json:"user"`
	}
	_ = json.Unmarshal(cBody, &cResp)
	token := strings.TrimSpace(cResp.User.Token)
	if token == "" {
		lCode, lBody, err := p.doJSON(ctx, http.MethodPost, cfg.InternalURL+"/login", map[string]any{
			"username": username,
			"password": password,
		}, nil)
		if err == nil && lCode >= 200 && lCode < 300 {
			var lResp struct {
				User struct {
					Token string `json:"token"`
				} `json:"user"`
			}
			if json.Unmarshal(lBody, &lResp) == nil {
				token = strings.TrimSpace(lResp.User.Token)
			}
		}
	}
	if token == "" {
		return "", fmt.Errorf("token Audiobookshelf absent")
	}
	_ = p.store.Update(username, func(rec *UserCredentialRecord) {
		rec.Email = email
		rec.AudiobookshelfToken = token
	})
	return token, nil
}

func (p *Provisioner) doJSON(ctx context.Context, method, endpoint string, payload any, headers map[string]string) (int, []byte, error) {
	var bodyReader io.Reader
	if payload != nil {
		b, err := json.Marshal(payload)
		if err != nil {
			return 0, nil, err
		}
		bodyReader = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, endpoint, bodyReader)
	if err != nil {
		return 0, nil, err
	}
	req.Header.Set("Accept", "application/json")
	if payload != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := p.http.Do(req)
	if err != nil {
		return 0, nil, err
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, data, nil
}

func randomSecret(byteLen int) string {
	b := make([]byte, byteLen)
	_, _ = rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b)
}
