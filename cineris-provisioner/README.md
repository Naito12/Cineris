# cineris-provisioner (1 conteneur Docker VPN-only — Headscale/Tailscale + Authelia/AD → Cineris)

Micro-service open-source ultra-léger **strictement réservé au VPN Headscale/Tailscale**.
Grâce au client `tsnet` intégré directement dans le binaire Go, il fonctionne **à l'identique** avec **1 seul conteneur Docker**, **0 port ouvert**, **0 `/dev/net/tun`**, **0 sidecar** et **0 problème de NAT** sur :
- **Windows Server 2025 / Windows 11** (Docker Desktop WSL2),
- **Linux** (Ubuntu, Debian, Proxmox, Synology, ARM64),
- **macOS** (Docker Desktop / OrbStack).

Dès qu'un utilisateur se connecte au VPN dans Cineris (PC, Android Mobile ou Android TV), l'application **détecte automatiquement `http://cineris-provisioner:8090`** via MagicDNS, identifie son compte via `tsnet WhoIs` (sans clé API Headscale !), récupère ses **groupes Active Directory** via **LDAP**, et propose en 1 clic de configurer les services autorisés.

## Déploiement rapide (identique Windows / Linux / macOS)

Aucun build local ni code source requis : l'image multi-arch (`linux/amd64` + `linux/arm64`) est publiée directement sur **GitHub Container Registry** (`ghcr.io/naito12/cineris-provisioner:latest`).

1. Créez un dossier avec **uniquement** `docker-compose.yml`, `config.yaml` (téléchargeable depuis [`config.example.yaml`](https://raw.githubusercontent.com/Naito12/Cineris/main/cineris-provisioner/config.example.yaml)) et un dossier vide `data/` :
   - `tsnet.enabled: true`
   - `tsnet.control_url` (URL de votre Headscale, ou vide pour Tailscale officiel)
   - `tsnet.auth_key`: laissez `""` (recommandé si vous n'avez pas d'accès CLI/`exec` sur Headscale) — le conteneur affichera simplement l'URL Headscale/Authelia dans ses logs ! *(Vous pouvez aussi passer une pre-auth key via `auth_key` ou `CINERIS_TS_AUTHKEY` / `TS_AUTHKEY`.)*
   - `ldap` (vos paramètres Active Directory pour lire les groupes, ou `tsnet.user_groups` en statique)
   - `services` :
     - `provisioner_url` : URL utilisée uniquement par ce conteneur Docker pour la création de compte / API admin *(alias rétrocompatible : `internal_url`)*
     - `lan_url` : optionnelle, utilisée par Cineris en local quand le VPN est coupé *(alias : `local_url`)*
     - `remote_url` : URL utilisée par Cineris à distance / via VPN *(alias rétrocompatible : `client_url`)*
2. Lancez l'unique conteneur :
   ```bash
   mkdir -p data
   docker compose pull
   docker compose up -d
   docker logs -f cineris-provisioner
   ```
3. *(Uniquement si `auth_key` est vide)* : ouvrez le lien `To authenticate, visit: https://...` affiché dans les logs, connectez-vous avec **Authelia**, et c'est terminé — la session est persistée dans `./data/tsnet`.

> **Note Linux** : si votre serveur Linux dispose déjà de Tailscale/Headscale et que vous préférez ne pas utiliser `tsnet`, passez simplement `tsnet.enabled: false`, décommentez `ports: - "100.64.0.10:8090:8090"` dans `docker-compose.yml`, et configurez la section `headscale:` (avec `api_key`).

## Modes d'identification supportés (priorité automatique)
1. **`vpn_identity` (recommandé)** : identifie nativement le nœud via `tsnet WhoIs` (ou via l'API Headscale si `tsnet.enabled: false`), puis lit les groupes **Active Directory** via **LDAP** (groupes imbriqués compris via `member:1.2.840.113556.1.4.1941`).
2. **`authelia_oidc`** : flux OAuth2 Device Authorization (RFC 8628) avec Authelia OIDC ; `/api/v1/oidc/preview` et `/api/v1/oidc/provision` restent strictement limités au VPN.
3. **`authelia_forward_auth`** (fallback) : flux device-code classique derrière Authelia Forward-Auth, toujours limité au VPN.

## Auto-détection dans Cineris
Lorsque le VPN est connecté, Cineris sonde en parallèle (exclusivement via le tunnel VPN) :
1. L'URL sauvegardée si renseignée.
2. Les noms courts MagicDNS : `http://cineris-provisioner:8090`, `https://cineris-provisioner`, `http://cineris-auth:8090`, `https://cineris-auth`.
3. Les FQDN MagicDNS (`*.<magicDnsSuffix>`) et le domaine dérivé de Headscale.
4. `http://100.64.0.1:8090` et les IPs `100.64.x.x` déjà configurées.

## Sécurité VPN-only
- En mode `tsnet`, **aucun port API n'est publié sur l'hôte** : seul `/healthz` écoute sur `127.0.0.1:8090` à l'intérieur du conteneur pour le `HEALTHCHECK` Docker.
- Toutes les routes API (hors `/healthz` loopback) renvoient **HTTP 403** si l'IP cliente n'appartient pas à `allowed_cidrs` (`100.64.0.0/10`, `fd7a:115c:a1e0::/48`).
- Les en-têtes `X-Forwarded-For` / `X-Real-IP` ne sont **jamais** crus sauf si `RemoteAddr` appartient à `trusted_proxies`.
- Côté Cineris, toutes les requêtes vers le provisioner passent exclusivement par `CinerisVpnProxyRegistry.buildVpnOnlyClient(...)`.
