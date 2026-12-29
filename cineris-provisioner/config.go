package main

import (
	"fmt"
	"os"
	"strings"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Server       ServerConfig       `yaml:"server"`
	VPN          VPNConfig          `yaml:"vpn"`
	TSNet        TSNetConfig        `yaml:"tsnet"`
	Headscale    HeadscaleConfig    `yaml:"headscale"`
	LDAP         LDAPConfig         `yaml:"ldap"`
	AutheliaOIDC AutheliaOIDCConfig `yaml:"authelia_oidc"`
	Services     ServicesConfig     `yaml:"services"`
}

type TSNetConfig struct {
	Enabled            bool                `yaml:"enabled"`
	Hostname           string              `yaml:"hostname"`
	ControlURL         string              `yaml:"control_url"`
	AuthKey            string              `yaml:"auth_key"`
	StateDir           string              `yaml:"state_dir"`
	Port               int                 `yaml:"port"`
	Ephemeral          bool                `yaml:"ephemeral"`
	UseNodeTagsAsGroup bool                `yaml:"use_node_tags_as_groups"`
	DefaultGroups      []string            `yaml:"default_groups"`
	UserGroups         map[string][]string `yaml:"user_groups"`
}

type ServerConfig struct {
	ListenAddr          string   `yaml:"listen_addr"`
	PublicURL           string   `yaml:"public_url"`
	StorePath           string   `yaml:"store_path"`
	DeviceCodeTTLSec    int      `yaml:"device_code_ttl_sec"`
	VPNOnly             *bool    `yaml:"vpn_only"`
	AllowedCIDRs        []string `yaml:"allowed_cidrs"`
	TrustedProxies      []string `yaml:"trusted_proxies"`
	TrustedHeaderUser   string   `yaml:"trusted_header_user"`
	TrustedHeaderEmail  string   `yaml:"trusted_header_email"`
	TrustedHeaderName   string   `yaml:"trusted_header_name"`
	TrustedHeaderGroups string   `yaml:"trusted_header_groups"`
	EmailDomainFallback string   `yaml:"email_domain_fallback"`
}

func (s ServerConfig) IsVPNOnly() bool {
	if s.VPNOnly == nil {
		return true
	}
	return *s.VPNOnly
}

type VPNConfig struct {
	TailscaleControlURL string `yaml:"tailscale_control_url"`
}

type HeadscaleConfig struct {
	Enabled            *bool               `yaml:"enabled"`
	URL                string              `yaml:"url"`
	APIKey             string              `yaml:"api_key"`
	UseNodeTagsAsGroup bool                `yaml:"use_node_tags_as_groups"`
	DefaultGroups      []string            `yaml:"default_groups"`
	UserGroups         map[string][]string `yaml:"user_groups"`
}

func (h HeadscaleConfig) IsEnabled() bool {
	if h.Enabled != nil {
		return *h.Enabled && h.URL != "" && h.APIKey != ""
	}
	return h.URL != "" && h.APIKey != ""
}

type LDAPConfig struct {
	Enabled            bool   `yaml:"enabled"`
	URL                string `yaml:"url"`
	StartTLS           bool   `yaml:"start_tls"`
	InsecureSkipVerify bool   `yaml:"insecure_skip_verify"`
	BindDN             string `yaml:"bind_dn"`
	BindPassword       string `yaml:"bind_password"`
	BaseDN             string `yaml:"base_dn"`
	UserFilter         string `yaml:"user_filter"`
	GroupFilter        string `yaml:"group_filter"`
}

type AutheliaOIDCConfig struct {
	Enabled       bool     `yaml:"enabled"`
	IssuerURL     string   `yaml:"issuer_url"`
	ClientID      string   `yaml:"client_id"`
	UserInfoURL   string   `yaml:"userinfo_url"`
	AuthURL       string   `yaml:"auth_url"`
	TokenURL      string   `yaml:"token_url"`
	DeviceAuthURL string   `yaml:"device_auth_url"`
	Scopes        []string `yaml:"scopes"`
}

type ServicesConfig struct {
	Plex           PlexServiceConfig           `yaml:"plex"`
	Jellyfin       JellyfinServiceConfig       `yaml:"jellyfin"`
	Kavita         KavitaServiceConfig         `yaml:"kavita"`
	Komga          KomgaServiceConfig          `yaml:"komga"`
	Audiobookshelf AudiobookshelfServiceConfig `yaml:"audiobookshelf"`
	RomM           RomMServiceConfig           `yaml:"romm"`
	Radarr         SharedArrServiceConfig      `yaml:"radarr"`
	Sonarr         SharedArrServiceConfig      `yaml:"sonarr"`
	Chaptarr       SharedArrServiceConfig      `yaml:"chaptarr"`
	Kapowarr       SharedArrServiceConfig      `yaml:"kapowarr"`
	Bazarr         SharedArrServiceConfig      `yaml:"bazarr"`
	ROMarr         SharedArrServiceConfig      `yaml:"romarr"`
	Suwayomi       SuwayomiServiceConfig       `yaml:"suwayomi"`
}

type PlexServiceConfig struct {
	Enabled        bool     `yaml:"enabled"`
	LanURL         string   `yaml:"lan_url"`
	LocalURL       string   `yaml:"local_url"`
	RemoteURL      string   `yaml:"remote_url"`
	ClientURL      string   `yaml:"client_url"`
	ServerName     string   `yaml:"server_name"`
	SharedToken    string   `yaml:"shared_token"`
	RequiredGroups []string `yaml:"required_groups"`
}

type JellyfinServiceConfig struct {
	Enabled        bool     `yaml:"enabled"`
	ProvisionerURL string   `yaml:"provisioner_url"`
	InternalURL    string   `yaml:"internal_url"`
	LanURL         string   `yaml:"lan_url"`
	LocalURL       string   `yaml:"local_url"`
	RemoteURL      string   `yaml:"remote_url"`
	ClientURL      string   `yaml:"client_url"`
	AdminAPIKey    string   `yaml:"admin_api_key"`
	RequiredGroups []string `yaml:"required_groups"`
	AdminGroups    []string `yaml:"admin_groups"`
}

type KavitaServiceConfig struct {
	Enabled          bool     `yaml:"enabled"`
	ProvisionerURL   string   `yaml:"provisioner_url"`
	InternalURL      string   `yaml:"internal_url"`
	LanURL           string   `yaml:"lan_url"`
	LocalURL         string   `yaml:"local_url"`
	RemoteURL        string   `yaml:"remote_url"`
	ClientURL        string   `yaml:"client_url"`
	AdminAPIKey      string   `yaml:"admin_api_key"`
	RequiredGroups   []string `yaml:"required_groups"`
	AdminGroups      []string `yaml:"admin_groups"`
	DefaultLibraries []int    `yaml:"default_libraries"`
	DefaultRoles     []string `yaml:"default_roles"`
}

type KomgaServiceConfig struct {
	Enabled        bool     `yaml:"enabled"`
	ProvisionerURL string   `yaml:"provisioner_url"`
	InternalURL    string   `yaml:"internal_url"`
	LanURL         string   `yaml:"lan_url"`
	LocalURL       string   `yaml:"local_url"`
	RemoteURL      string   `yaml:"remote_url"`
	ClientURL      string   `yaml:"client_url"`
	AdminEmail     string   `yaml:"admin_email"`
	AdminPassword  string   `yaml:"admin_password"`
	RequiredGroups []string `yaml:"required_groups"`
	AdminGroups    []string `yaml:"admin_groups"`
}

type AudiobookshelfServiceConfig struct {
	Enabled        bool     `yaml:"enabled"`
	ProvisionerURL string   `yaml:"provisioner_url"`
	InternalURL    string   `yaml:"internal_url"`
	LanURL         string   `yaml:"lan_url"`
	LocalURL       string   `yaml:"local_url"`
	RemoteURL      string   `yaml:"remote_url"`
	ClientURL      string   `yaml:"client_url"`
	AdminToken     string   `yaml:"admin_token"`
	RequiredGroups []string `yaml:"required_groups"`
	AdminGroups    []string `yaml:"admin_groups"`
}

type RomMServiceConfig struct {
	Enabled                           bool     `yaml:"enabled"`
	ProvisionerURL                    string   `yaml:"provisioner_url"`
	InternalURL                       string   `yaml:"internal_url"`
	LanURL                            string   `yaml:"lan_url"`
	LocalURL                          string   `yaml:"local_url"`
	RemoteURL                         string   `yaml:"remote_url"`
	ClientURL                         string   `yaml:"client_url"`
	AdminUsername                     string   `yaml:"admin_username"`
	AdminPassword                     string   `yaml:"admin_password"`
	AdminToken                        string   `yaml:"admin_token"`
	AllowPasswordResetForExpiredToken bool     `yaml:"allow_password_reset_for_expired_token"`
	RequiredGroups                    []string `yaml:"required_groups"`
	AdminGroups                       []string `yaml:"admin_groups"`
	EditorGroups                      []string `yaml:"editor_groups"`
}

type SharedArrServiceConfig struct {
	Enabled        bool     `yaml:"enabled"`
	LanURL         string   `yaml:"lan_url"`
	LocalURL       string   `yaml:"local_url"`
	RemoteURL      string   `yaml:"remote_url"`
	ClientURL      string   `yaml:"client_url"`
	APIKey         string   `yaml:"api_key"`
	RequiredGroups []string `yaml:"required_groups"`
}

type SuwayomiServiceConfig struct {
	Enabled         bool     `yaml:"enabled"`
	Name            string   `yaml:"name"`
	LanURL          string   `yaml:"lan_url"`
	LocalURL        string   `yaml:"local_url"`
	RemoteURL       string   `yaml:"remote_url"`
	ClientURL       string   `yaml:"client_url"`
	EndpointPath    string   `yaml:"endpoint_path"`
	AuthHeaderName  string   `yaml:"auth_header_name"`
	AuthHeaderValue string   `yaml:"auth_header_value"`
	RequiredGroups  []string `yaml:"required_groups"`
}

func loadConfig(path string) (*Config, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read config %s: %w", path, err)
	}
	var cfg Config
	if err := yaml.Unmarshal(raw, &cfg); err != nil {
		return nil, fmt.Errorf("parse config %s: %w", path, err)
	}
	applyConfigDefaults(&cfg)
	return &cfg, nil
}

func applyConfigDefaults(cfg *Config) {
	if strings.TrimSpace(cfg.Server.ListenAddr) == "" {
		cfg.Server.ListenAddr = ":8090"
	}
	cfg.Server.PublicURL = strings.TrimRight(strings.TrimSpace(cfg.Server.PublicURL), "/")
	if strings.TrimSpace(cfg.Server.StorePath) == "" {
		cfg.Server.StorePath = "/data/store.json"
	}
	if cfg.Server.DeviceCodeTTLSec <= 0 {
		cfg.Server.DeviceCodeTTLSec = 300
	}
	if cfg.Server.VPNOnly == nil {
		defaultTrue := true
		cfg.Server.VPNOnly = &defaultTrue
	}
	if len(cfg.Server.AllowedCIDRs) == 0 {
		cfg.Server.AllowedCIDRs = []string{"100.64.0.0/10", "fd7a:115c:a1e0::/48"}
	}
	if len(cfg.Server.TrustedProxies) == 0 {
		cfg.Server.TrustedProxies = []string{"127.0.0.1/32", "::1/128"}
	}
	if strings.TrimSpace(cfg.Server.TrustedHeaderUser) == "" {
		cfg.Server.TrustedHeaderUser = "Remote-User"
	}
	if strings.TrimSpace(cfg.Server.TrustedHeaderEmail) == "" {
		cfg.Server.TrustedHeaderEmail = "Remote-Email"
	}
	if strings.TrimSpace(cfg.Server.TrustedHeaderName) == "" {
		cfg.Server.TrustedHeaderName = "Remote-Name"
	}
	if strings.TrimSpace(cfg.Server.TrustedHeaderGroups) == "" {
		cfg.Server.TrustedHeaderGroups = "Remote-Groups"
	}
	if strings.TrimSpace(cfg.Server.EmailDomainFallback) == "" {
		cfg.Server.EmailDomainFallback = "local.lan"
	}
	cfg.VPN.TailscaleControlURL = strings.TrimRight(strings.TrimSpace(cfg.VPN.TailscaleControlURL), "/")

	if strings.TrimSpace(cfg.TSNet.Hostname) == "" {
		cfg.TSNet.Hostname = "cineris-provisioner"
	}
	cfg.TSNet.ControlURL = strings.TrimRight(strings.TrimSpace(cfg.TSNet.ControlURL), "/")
	if cfg.TSNet.ControlURL == "" {
		cfg.TSNet.ControlURL = cfg.VPN.TailscaleControlURL
	}
	if cfg.VPN.TailscaleControlURL == "" && cfg.TSNet.ControlURL != "" {
		cfg.VPN.TailscaleControlURL = cfg.TSNet.ControlURL
	}
	cfg.TSNet.AuthKey = strings.TrimSpace(cfg.TSNet.AuthKey)
	if cfg.TSNet.AuthKey == "" {
		if envKey := strings.TrimSpace(os.Getenv("CINERIS_TS_AUTHKEY")); envKey != "" {
			cfg.TSNet.AuthKey = envKey
		} else if envKey := strings.TrimSpace(os.Getenv("TS_AUTHKEY")); envKey != "" {
			cfg.TSNet.AuthKey = envKey
		}
	}
	if strings.TrimSpace(cfg.TSNet.StateDir) == "" {
		cfg.TSNet.StateDir = "/data/tsnet"
	}
	if cfg.TSNet.Port <= 0 {
		cfg.TSNet.Port = 8090
	}

	cfg.Headscale.URL = strings.TrimRight(strings.TrimSpace(cfg.Headscale.URL), "/")
	cfg.Headscale.APIKey = strings.TrimSpace(cfg.Headscale.APIKey)

	cfg.LDAP.URL = strings.TrimSpace(cfg.LDAP.URL)
	if strings.TrimSpace(cfg.LDAP.UserFilter) == "" {
		cfg.LDAP.UserFilter = "(&(objectClass=user)(|(sAMAccountName=%s)(userPrincipalName=%s)(mail=%s)))"
	}
	if strings.TrimSpace(cfg.LDAP.GroupFilter) == "" {
		cfg.LDAP.GroupFilter = "(&(objectClass=group)(member:1.2.840.113556.1.4.1941:=%s))"
	}

	cfg.AutheliaOIDC.IssuerURL = strings.TrimRight(strings.TrimSpace(cfg.AutheliaOIDC.IssuerURL), "/")
	cfg.AutheliaOIDC.ClientID = strings.TrimSpace(cfg.AutheliaOIDC.ClientID)
	cfg.AutheliaOIDC.UserInfoURL = strings.TrimRight(strings.TrimSpace(cfg.AutheliaOIDC.UserInfoURL), "/")
	cfg.AutheliaOIDC.AuthURL = strings.TrimRight(strings.TrimSpace(cfg.AutheliaOIDC.AuthURL), "/")
	cfg.AutheliaOIDC.TokenURL = strings.TrimRight(strings.TrimSpace(cfg.AutheliaOIDC.TokenURL), "/")
	cfg.AutheliaOIDC.DeviceAuthURL = strings.TrimRight(strings.TrimSpace(cfg.AutheliaOIDC.DeviceAuthURL), "/")
	if cfg.AutheliaOIDC.IssuerURL != "" {
		if cfg.AutheliaOIDC.UserInfoURL == "" {
			cfg.AutheliaOIDC.UserInfoURL = cfg.AutheliaOIDC.IssuerURL + "/api/oidc/userinfo"
		}
		if cfg.AutheliaOIDC.AuthURL == "" {
			cfg.AutheliaOIDC.AuthURL = cfg.AutheliaOIDC.IssuerURL + "/api/oidc/authorization"
		}
		if cfg.AutheliaOIDC.TokenURL == "" {
			cfg.AutheliaOIDC.TokenURL = cfg.AutheliaOIDC.IssuerURL + "/api/oidc/token"
		}
		if cfg.AutheliaOIDC.DeviceAuthURL == "" {
			cfg.AutheliaOIDC.DeviceAuthURL = cfg.AutheliaOIDC.IssuerURL + "/api/oidc/device-authorization"
		}
	}
	if len(cfg.AutheliaOIDC.Scopes) == 0 {
		cfg.AutheliaOIDC.Scopes = []string{"openid", "profile", "email", "groups"}
	}

	normalizeSimpleURLs(&cfg.Services.Plex.LanURL, &cfg.Services.Plex.LocalURL, &cfg.Services.Plex.RemoteURL, &cfg.Services.Plex.ClientURL)
	normalizeMultiUserURLs(&cfg.Services.Jellyfin.ProvisionerURL, &cfg.Services.Jellyfin.InternalURL, &cfg.Services.Jellyfin.LanURL, &cfg.Services.Jellyfin.LocalURL, &cfg.Services.Jellyfin.RemoteURL, &cfg.Services.Jellyfin.ClientURL)
	normalizeMultiUserURLs(&cfg.Services.Kavita.ProvisionerURL, &cfg.Services.Kavita.InternalURL, &cfg.Services.Kavita.LanURL, &cfg.Services.Kavita.LocalURL, &cfg.Services.Kavita.RemoteURL, &cfg.Services.Kavita.ClientURL)
	normalizeMultiUserURLs(&cfg.Services.Komga.ProvisionerURL, &cfg.Services.Komga.InternalURL, &cfg.Services.Komga.LanURL, &cfg.Services.Komga.LocalURL, &cfg.Services.Komga.RemoteURL, &cfg.Services.Komga.ClientURL)
	normalizeMultiUserURLs(&cfg.Services.Audiobookshelf.ProvisionerURL, &cfg.Services.Audiobookshelf.InternalURL, &cfg.Services.Audiobookshelf.LanURL, &cfg.Services.Audiobookshelf.LocalURL, &cfg.Services.Audiobookshelf.RemoteURL, &cfg.Services.Audiobookshelf.ClientURL)
	normalizeMultiUserURLs(&cfg.Services.RomM.ProvisionerURL, &cfg.Services.RomM.InternalURL, &cfg.Services.RomM.LanURL, &cfg.Services.RomM.LocalURL, &cfg.Services.RomM.RemoteURL, &cfg.Services.RomM.ClientURL)

	normalizeSimpleURLs(&cfg.Services.Radarr.LanURL, &cfg.Services.Radarr.LocalURL, &cfg.Services.Radarr.RemoteURL, &cfg.Services.Radarr.ClientURL)
	normalizeSimpleURLs(&cfg.Services.Sonarr.LanURL, &cfg.Services.Sonarr.LocalURL, &cfg.Services.Sonarr.RemoteURL, &cfg.Services.Sonarr.ClientURL)
	normalizeSimpleURLs(&cfg.Services.Chaptarr.LanURL, &cfg.Services.Chaptarr.LocalURL, &cfg.Services.Chaptarr.RemoteURL, &cfg.Services.Chaptarr.ClientURL)
	normalizeSimpleURLs(&cfg.Services.Kapowarr.LanURL, &cfg.Services.Kapowarr.LocalURL, &cfg.Services.Kapowarr.RemoteURL, &cfg.Services.Kapowarr.ClientURL)
	normalizeSimpleURLs(&cfg.Services.Bazarr.LanURL, &cfg.Services.Bazarr.LocalURL, &cfg.Services.Bazarr.RemoteURL, &cfg.Services.Bazarr.ClientURL)
	normalizeSimpleURLs(&cfg.Services.ROMarr.LanURL, &cfg.Services.ROMarr.LocalURL, &cfg.Services.ROMarr.RemoteURL, &cfg.Services.ROMarr.ClientURL)
	normalizeSimpleURLs(&cfg.Services.Suwayomi.LanURL, &cfg.Services.Suwayomi.LocalURL, &cfg.Services.Suwayomi.RemoteURL, &cfg.Services.Suwayomi.ClientURL)
	if strings.TrimSpace(cfg.Services.Suwayomi.Name) == "" {
		cfg.Services.Suwayomi.Name = "Suwayomi"
	}
	if strings.TrimSpace(cfg.Services.Suwayomi.EndpointPath) == "" {
		cfg.Services.Suwayomi.EndpointPath = "/api/graphql"
	}
	if strings.TrimSpace(cfg.Services.Suwayomi.AuthHeaderName) == "" {
		cfg.Services.Suwayomi.AuthHeaderName = "Authorization"
	}
}

func normalizeMultiUserURLs(provisionerURL, internalURL, lanURL, localURL, remoteURL, clientURL *string) {
	resolvedProv := fallbackURL(*provisionerURL, *internalURL)
	*provisionerURL = resolvedProv
	*internalURL = resolvedProv

	resolvedLan := fallbackURL(*lanURL, *localURL)
	resolvedRemote := fallbackURL(*remoteURL, fallbackURL(*clientURL, fallbackURL(resolvedLan, resolvedProv)))
	if strings.EqualFold(resolvedLan, resolvedRemote) {
		resolvedLan = ""
	}
	*lanURL = resolvedLan
	*localURL = resolvedLan
	*remoteURL = resolvedRemote
	*clientURL = resolvedRemote
}

func normalizeSimpleURLs(lanURL, localURL, remoteURL, clientURL *string) {
	resolvedLan := fallbackURL(*lanURL, *localURL)
	resolvedRemote := fallbackURL(*remoteURL, fallbackURL(*clientURL, resolvedLan))
	if strings.EqualFold(resolvedLan, resolvedRemote) {
		resolvedLan = ""
	}
	*lanURL = resolvedLan
	*localURL = resolvedLan
	*remoteURL = resolvedRemote
	*clientURL = resolvedRemote
}

func fallbackURL(primary, fallback string) string {
	p := strings.TrimRight(strings.TrimSpace(primary), "/")
	if p != "" {
		return p
	}
	return strings.TrimRight(strings.TrimSpace(fallback), "/")
}

func parseGroupsHeader(raw string) []string {
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	seen := make(map[string]struct{}, len(parts))
	for _, p := range parts {
		g := strings.TrimSpace(p)
		if g == "" {
			continue
		}
		key := strings.ToLower(g)
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		out = append(out, g)
	}
	return out
}

// matchesGroups returns true when requiredGroups is empty (all Authelia users allowed)
// or when at least one group overlaps (case-insensitive).
func matchesGroups(userGroups, requiredGroups []string) bool {
	if len(requiredGroups) == 0 {
		return true
	}
	set := make(map[string]struct{}, len(userGroups))
	for _, g := range userGroups {
		set[strings.ToLower(strings.TrimSpace(g))] = struct{}{}
	}
	for _, req := range requiredGroups {
		if _, ok := set[strings.ToLower(strings.TrimSpace(req))]; ok {
			return true
		}
	}
	return false
}
