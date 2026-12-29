package main

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/netip"
	"strings"
	"time"

	"github.com/go-ldap/ldap/v3"
	"tailscale.com/client/tailscale/apitype"
)

type whoIsResolver interface {
	WhoIs(ctx context.Context, remoteAddr string) (*apitype.WhoIsResponse, error)
}

type ctxKeyClientIP struct{}

func clientIPFromContext(ctx context.Context) (netip.Addr, bool) {
	ip, ok := ctx.Value(ctxKeyClientIP{}).(netip.Addr)
	return ip, ok && ip.IsValid()
}

func parsePrefixes(cidrs []string) []netip.Prefix {
	out := make([]netip.Prefix, 0, len(cidrs))
	for _, raw := range cidrs {
		s := strings.TrimSpace(raw)
		if s == "" {
			continue
		}
		if p, err := netip.ParsePrefix(s); err == nil {
			out = append(out, p)
		} else if a, err := netip.ParseAddr(s); err == nil {
			a = a.Unmap()
			out = append(out, netip.PrefixFrom(a, a.BitLen()))
		}
	}
	return out
}

func matchesAnyPrefix(ip netip.Addr, prefixes []netip.Prefix) bool {
	if !ip.IsValid() {
		return false
	}
	ip = ip.Unmap()
	for _, p := range prefixes {
		if p.Contains(ip) {
			return true
		}
	}
	return false
}

func parseRemoteAddrIP(remoteAddr string) netip.Addr {
	ra := strings.TrimSpace(remoteAddr)
	if ra == "" {
		return netip.Addr{}
	}
	host := ra
	if h, _, err := net.SplitHostPort(ra); err == nil {
		host = h
	}
	addr, err := netip.ParseAddr(strings.Trim(host, "[]"))
	if err != nil {
		return netip.Addr{}
	}
	return addr.Unmap()
}

// resolveClientIP trusts X-Forwarded-For / X-Real-IP strictly when r.RemoteAddr is inside trustedProxies.
func resolveClientIP(r *http.Request, trustedProxies []netip.Prefix) netip.Addr {
	remoteIP := parseRemoteAddrIP(r.RemoteAddr)
	if !remoteIP.IsValid() || !matchesAnyPrefix(remoteIP, trustedProxies) {
		return remoteIP
	}
	if xff := strings.TrimSpace(r.Header.Get("X-Forwarded-For")); xff != "" {
		parts := strings.Split(xff, ",")
		for i := len(parts) - 1; i >= 0; i-- {
			a, err := netip.ParseAddr(strings.TrimSpace(parts[i]))
			if err != nil {
				continue
			}
			a = a.Unmap()
			if !matchesAnyPrefix(a, trustedProxies) {
				return a
			}
		}
		if a, err := netip.ParseAddr(strings.TrimSpace(parts[0])); err == nil {
			return a.Unmap()
		}
	}
	if xri := strings.TrimSpace(r.Header.Get("X-Real-IP")); xri != "" {
		if a, err := netip.ParseAddr(xri); err == nil {
			return a.Unmap()
		}
	}
	return remoteIP
}

func (s *Server) vpnOnlyMiddleware(next http.Handler) http.Handler {
	allowed := parsePrefixes(s.cfg.Server.AllowedCIDRs)
	trusted := parsePrefixes(s.cfg.Server.TrustedProxies)
	vpnOnly := s.cfg.Server.IsVPNOnly()
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		clientIP := resolveClientIP(r, trusted)
		ctx := r.Context()
		if clientIP.IsValid() {
			ctx = context.WithValue(ctx, ctxKeyClientIP{}, clientIP)
		}
		r = r.WithContext(ctx)

		// Docker healthcheck loopback exception for /healthz only.
		if r.URL.Path == "/healthz" && clientIP.IsValid() && clientIP.IsLoopback() {
			next.ServeHTTP(w, r)
			return
		}
		if vpnOnly && !matchesAnyPrefix(clientIP, allowed) {
			writeJSON(w, http.StatusForbidden, map[string]any{
				"error":   "Accès réservé au VPN Headscale/Tailscale (connexion VPN requise).",
				"vpnOnly": true,
			})
			return
		}
		next.ServeHTTP(w, r)
	})
}

var errHeadscaleNotConfigured = errors.New("headscale api non configurée")
var errVpnNodeNotFound = errors.New("aucun noeud headscale associé à cette adresse VPN")

type headscaleNodesResponse struct {
	Nodes []struct {
		IPAddresses []string `json:"ipAddresses"`
		ForcedTags  []string `json:"forcedTags"`
		ValidTags   []string `json:"validTags"`
		User        struct {
			Name        string `json:"name"`
			Email       string `json:"email"`
			DisplayName string `json:"displayName"`
		} `json:"user"`
	} `json:"nodes"`
}

func (s *Server) resolveHeadscaleUserByIP(ctx context.Context, clientIP netip.Addr) (UserIdentity, error) {
	if !s.cfg.Headscale.IsEnabled() {
		return UserIdentity{}, errHeadscaleNotConfigured
	}
	if !clientIP.IsValid() {
		return UserIdentity{}, errVpnNodeNotFound
	}
	endpoint := s.cfg.Headscale.URL + "/api/v1/node"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return UserIdentity{}, err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Authorization", "Bearer "+s.cfg.Headscale.APIKey)

	client := &http.Client{Timeout: 10 * time.Second}
	if s.httpClient != nil {
		client = s.httpClient
	}
	resp, err := client.Do(req)
	if err != nil {
		return UserIdentity{}, fmt.Errorf("erreur appel Headscale API: %w", err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return UserIdentity{}, fmt.Errorf("Headscale API HTTP %d", resp.StatusCode)
	}

	var parsed headscaleNodesResponse
	if err := json.Unmarshal(body, &parsed); err != nil {
		return UserIdentity{}, fmt.Errorf("réponse Headscale invalide: %w", err)
	}

	target := clientIP.Unmap()
	for _, node := range parsed.Nodes {
		matched := false
		for _, rawIP := range node.IPAddresses {
			addr, err := netip.ParseAddr(strings.TrimSpace(rawIP))
			if err == nil && addr.Unmap() == target {
				matched = true
				break
			}
		}
		if !matched {
			continue
		}
		username := strings.TrimSpace(node.User.Name)
		email := strings.TrimSpace(node.User.Email)
		displayName := strings.TrimSpace(node.User.DisplayName)
		if username == "" && email != "" {
			username = strings.Split(email, "@")[0]
		}
		if username == "" {
			return UserIdentity{}, fmt.Errorf("utilisateur Headscale vide pour %s", target.String())
		}
		var groups []string
		if s.cfg.Headscale.UseNodeTagsAsGroup {
			for _, tag := range append(node.ForcedTags, node.ValidTags...) {
				cleanTag := strings.TrimSpace(strings.TrimPrefix(tag, "tag:"))
				if cleanTag != "" {
					groups = append(groups, cleanTag)
				}
			}
		}
		return UserIdentity{
			Username: username,
			Email:    email,
			Name:     displayName,
			Groups:   dedupStrings(groups),
		}, nil
	}
	return UserIdentity{}, errVpnNodeNotFound
}

func (s *Server) resolveWhoIsIdentity(ctx context.Context, clientIP netip.Addr) (UserIdentity, error) {
	if s.whoIs == nil {
		return UserIdentity{}, errors.New("tsnet WhoIs indisponible")
	}
	if !clientIP.IsValid() {
		return UserIdentity{}, errVpnNodeNotFound
	}
	wctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	res, err := s.whoIs.WhoIs(wctx, clientIP.String())
	if err != nil || res == nil || res.UserProfile == nil {
		if err != nil {
			return UserIdentity{}, fmt.Errorf("erreur WhoIs: %w", err)
		}
		return UserIdentity{}, errVpnNodeNotFound
	}
	login := strings.TrimSpace(res.UserProfile.LoginName)
	displayName := strings.TrimSpace(res.UserProfile.DisplayName)
	username := login
	email := ""
	if strings.Contains(login, "@") {
		email = login
		username = strings.Split(login, "@")[0]
	}
	if username == "" {
		return UserIdentity{}, fmt.Errorf("utilisateur WhoIs vide pour %s", clientIP.String())
	}
	var groups []string
	if (s.cfg.TSNet.UseNodeTagsAsGroup || s.cfg.Headscale.UseNodeTagsAsGroup) && res.Node != nil {
		for _, tag := range res.Node.Tags {
			clean := strings.TrimSpace(strings.TrimPrefix(tag, "tag:"))
			if clean != "" {
				groups = append(groups, clean)
			}
		}
	}
	return UserIdentity{
		Username: username,
		Email:    email,
		Name:     displayName,
		Groups:   dedupStrings(groups),
	}, nil
}

func (s *Server) resolveVpnIdentity(ctx context.Context, clientIP netip.Addr) (UserIdentity, error) {
	var id UserIdentity
	var err error
	if s.whoIs != nil {
		id, err = s.resolveWhoIsIdentity(ctx, clientIP)
	}
	if s.whoIs == nil || err != nil {
		if s.cfg.Headscale.IsEnabled() {
			id, err = s.resolveHeadscaleUserByIP(ctx, clientIP)
		} else if s.whoIs == nil {
			err = errHeadscaleNotConfigured
		}
	}
	if err != nil {
		return UserIdentity{}, err
	}

	groups := append([]string{}, id.Groups...)
	warnings := append([]string{}, id.Warnings...)
	if s.cfg.LDAP.Enabled && s.cfg.LDAP.URL != "" {
		ldapGroups, ldapEmail, ldapName, lerr := s.lookupADGroups(ctx, id.Username, id.Email)
		if lerr != nil {
			log.Printf("[provisioner] LDAP lookup failed for %s: %v", id.Username, lerr)
			warnings = append(warnings, "LDAP : "+lerr.Error())
		} else {
			groups = append(groups, ldapGroups...)
			if id.Email == "" && ldapEmail != "" {
				id.Email = ldapEmail
			}
			if id.Name == "" && ldapName != "" {
				id.Name = ldapName
			}
			if len(ldapGroups) == 0 {
				warnings = append(warnings, "Aucun groupe AD trouvé pour "+id.Username)
			}
		}
	}

	// Merge static per-user groups (case-insensitive username match) from both tsnet and headscale sections.
	for u, ug := range s.cfg.TSNet.UserGroups {
		if strings.EqualFold(strings.TrimSpace(u), strings.TrimSpace(id.Username)) {
			groups = append(groups, ug...)
		}
	}
	for u, ug := range s.cfg.Headscale.UserGroups {
		if strings.EqualFold(strings.TrimSpace(u), strings.TrimSpace(id.Username)) {
			groups = append(groups, ug...)
		}
	}
	groups = append(groups, s.cfg.TSNet.DefaultGroups...)
	groups = append(groups, s.cfg.Headscale.DefaultGroups...)
	id.Groups = dedupStrings(groups)
	id.Warnings = warnings
	return id, nil
}

func (s *Server) testLDAPConnection(ctx context.Context) error {
	cfg := s.cfg.LDAP
	if !cfg.Enabled || strings.TrimSpace(cfg.URL) == "" {
		return nil
	}
	_ = ctx
	tlsCfg := &tls.Config{InsecureSkipVerify: cfg.InsecureSkipVerify}
	conn, err := ldap.DialURL(cfg.URL, ldap.DialWithTLSConfig(tlsCfg))
	if err != nil {
		return fmt.Errorf("connexion LDAP impossible : %w", err)
	}
	defer conn.Close()
	if cfg.StartTLS {
		if err := conn.StartTLS(tlsCfg); err != nil {
			return fmt.Errorf("StartTLS LDAP échoué : %w", err)
		}
	}
	if cfg.BindDN != "" {
		if err := conn.Bind(cfg.BindDN, cfg.BindPassword); err != nil {
			return fmt.Errorf("bind LDAP refusé (vérifiez bind_dn / bind_password)")
		}
	}
	return nil
}

func (s *Server) lookupADGroups(ctx context.Context, username, email string) ([]string, string, string, error) {
	cfg := s.cfg.LDAP
	if !cfg.Enabled || cfg.URL == "" {
		return nil, "", "", nil
	}
	_ = ctx
	tlsCfg := &tls.Config{InsecureSkipVerify: cfg.InsecureSkipVerify}
	conn, err := ldap.DialURL(cfg.URL, ldap.DialWithTLSConfig(tlsCfg))
	if err != nil {
		return nil, "", "", fmt.Errorf("ldap dial: %w", err)
	}
	defer conn.Close()

	if cfg.StartTLS {
		if err := conn.StartTLS(tlsCfg); err != nil {
			return nil, "", "", fmt.Errorf("ldap starttls: %w", err)
		}
	}
	if cfg.BindDN != "" {
		if err := conn.Bind(cfg.BindDN, cfg.BindPassword); err != nil {
			return nil, "", "", fmt.Errorf("ldap bind: %w", err)
		}
	}

	escUser := ldap.EscapeFilter(strings.TrimSpace(username))
	escEmail := ldap.EscapeFilter(strings.TrimSpace(email))
	if escEmail == "" {
		escEmail = escUser
	}
	filter := fmt.Sprintf(cfg.UserFilter, escUser, escEmail, escEmail)
	searchReq := ldap.NewSearchRequest(
		cfg.BaseDN,
		ldap.ScopeWholeSubtree,
		ldap.NeverDerefAliases,
		5,
		10,
		false,
		filter,
		[]string{"dn", "sAMAccountName", "mail", "displayName", "memberOf"},
		nil,
	)
	sr, err := conn.Search(searchReq)
	if err != nil {
		return nil, "", "", fmt.Errorf("ldap user search: %w", err)
	}
	if len(sr.Entries) == 0 {
		return nil, "", "", nil
	}
	entry := sr.Entries[0]
	userDN := entry.DN
	foundEmail := strings.TrimSpace(entry.GetAttributeValue("mail"))
	foundName := strings.TrimSpace(entry.GetAttributeValue("displayName"))

	var groups []string
	for _, memberDN := range entry.GetAttributeValues("memberOf") {
		if cn := extractCNFromDN(memberDN); cn != "" {
			groups = append(groups, cn)
		}
	}

	if cfg.GroupFilter != "" && userDN != "" {
		gFilter := fmt.Sprintf(cfg.GroupFilter, ldap.EscapeFilter(userDN))
		gReq := ldap.NewSearchRequest(
			cfg.BaseDN,
			ldap.ScopeWholeSubtree,
			ldap.NeverDerefAliases,
			0,
			10,
			false,
			gFilter,
			[]string{"cn"},
			nil,
		)
		if gsr, gerr := conn.Search(gReq); gerr == nil {
			for _, g := range gsr.Entries {
				if cn := strings.TrimSpace(g.GetAttributeValue("cn")); cn != "" {
					groups = append(groups, cn)
				}
			}
		}
	}
	return dedupStrings(groups), foundEmail, foundName, nil
}

func extractCNFromDN(dn string) string {
	parsed, err := ldap.ParseDN(dn)
	if err == nil {
		for _, rdn := range parsed.RDNs {
			for _, attr := range rdn.Attributes {
				if strings.EqualFold(attr.Type, "CN") {
					return strings.TrimSpace(attr.Value)
				}
			}
		}
	}
	for _, part := range strings.Split(dn, ",") {
		p := strings.TrimSpace(part)
		if len(p) > 3 && strings.EqualFold(p[:3], "CN=") {
			return strings.TrimSpace(p[3:])
		}
	}
	return ""
}

func (s *Server) resolveIdentityFromOidcToken(ctx context.Context, bearerToken string) (UserIdentity, error) {
	if !s.cfg.AutheliaOIDC.Enabled || s.cfg.AutheliaOIDC.UserInfoURL == "" {
		return UserIdentity{}, errors.New("Authelia OIDC non configuré")
	}
	tok := strings.TrimSpace(bearerToken)
	if tok == "" {
		return UserIdentity{}, errors.New("jeton Bearer manquant")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, s.cfg.AutheliaOIDC.UserInfoURL, nil)
	if err != nil {
		return UserIdentity{}, err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Authorization", "Bearer "+tok)

	client := &http.Client{Timeout: 10 * time.Second}
	if s.httpClient != nil {
		client = s.httpClient
	}
	resp, err := client.Do(req)
	if err != nil {
		return UserIdentity{}, fmt.Errorf("erreur appel Authelia userinfo: %w", err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		return UserIdentity{}, fmt.Errorf("jeton Authelia refusé (HTTP %d)", resp.StatusCode)
	}
	var claims struct {
		PreferredUsername string   `json:"preferred_username"`
		Sub               string   `json:"sub"`
		Email             string   `json:"email"`
		Name              string   `json:"name"`
		Groups            []string `json:"groups"`
	}
	if err := json.Unmarshal(body, &claims); err != nil {
		return UserIdentity{}, fmt.Errorf("réponse userinfo invalide: %w", err)
	}
	username := strings.TrimSpace(claims.PreferredUsername)
	if username == "" {
		username = strings.TrimSpace(claims.Sub)
	}
	if username == "" {
		return UserIdentity{}, errors.New("identifiant utilisateur absent de userinfo")
	}
	return UserIdentity{
		Username: username,
		Email:    strings.TrimSpace(claims.Email),
		Name:     strings.TrimSpace(claims.Name),
		Groups:   dedupStrings(claims.Groups),
	}, nil
}

func dedupStrings(items []string) []string {
	if len(items) == 0 {
		return []string{}
	}
	out := make([]string, 0, len(items))
	seen := make(map[string]struct{}, len(items))
	for _, raw := range items {
		v := strings.TrimSpace(raw)
		if v == "" {
			continue
		}
		k := strings.ToLower(v)
		if _, ok := seen[k]; ok {
			continue
		}
		seen[k] = struct{}{}
		out = append(out, v)
	}
	return out
}
