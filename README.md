<p align="center">
  <img src="cineris-banner.png" alt="Cineris" width="760"/>
</p>

# Cineris

**Cineris** *(anciennement UniStream)* est une application multimédia unifiée (**Windows Desktop**, **Android Mobile/Tablette** et **Android TV / Google TV**) qui regroupe vos **13 services** (**Plex**, **Jellyfin**, **Kavita**, **Komga**, **Audiobookshelf**, **RomM**, **ROMarr**, **Suwayomi**, **Radarr**, **Sonarr**, **Bazarr**, **Chaptarr** et **Kapowarr**) ainsi qu'un **Bureau à distance / Stream PC 60+ fps** intégré, dans une interface moderne synchronisée via **Google Drive**.

> **Dernière version (`v0.7.32`) :** [Releases GitHub](https://github.com/Naito12/Cineris/releases/latest)
>
> - **Windows (Installeur)** : [`Cineris-v0.7.32-Windows-Setup.exe`](https://github.com/Naito12/Cineris/releases/download/v0.7.32/Cineris-v0.7.32-Windows-Setup.exe)
> - **Windows (Portable)** : [`Cineris-v0.7.32-Portable.zip`](https://github.com/Naito12/Cineris/releases/download/v0.7.32/Cineris-v0.7.32-Portable.zip)
> - **Android Mobile, Tablette & Android TV** : [`Cineris-v0.7.32-Android.apk`](https://github.com/Naito12/Cineris/releases/download/v0.7.32/Cineris-v0.7.32-Android.apk)
> - **Provisioner SSO (Docker)** : [`cineris-provisioner-docker.zip`](https://github.com/Naito12/Cineris/releases/download/v0.7.32/cineris-provisioner-docker.zip) *(inchangé depuis `v0.7.23`)*
>
> *Numérotation pré-1.0 (`0.x.x`) : les versions historiques ont été renommées de `v1.x.x` vers `v0.x.x` en attendant la v1.0 stable. L'installeur Windows porte la version MSI interne `1.7.32` afin d'assurer la mise à jour sur place transparente.*

---

## Versions & Plateformes (`v0.7.32`)

| Plateforme | Version | Technologie | Prérequis | Points forts |
| :--- | :---: | :--- | :--- | :--- |
| **Windows Desktop** | `0.7.32` | Kotlin • Compose Desktop (JVM 17) • FFmpeg/JavaCV • Libretro JNA • KCEF | Windows 10 / 11 (64 bits) | **Tone-mapping HDR PQ/HLG**, **badges HDR**, **préchargement Kavita** |
| **Android Mobile & Tablette** | `0.7.32` | Kotlin • Jetpack Compose M3 • Media3/ExoPlayer • LibretroDroid | Android 8.0+ (API 26+) | **HDR auto-SDR & badges**, **molette MoonlightWeb**, **Kavita plus rapide** |
| **Android TV / Google TV** | `0.7.32` | Kotlin • Compose for TV • Media3/ExoPlayer • LibretroDroid | Android TV 8.0+ (API 26+) | **Fluidité & anti-crash D-Pad**, **HDR auto-SDR**, **molette MoonlightWeb** |

---

## Nouveautés `v0.7.32`

### 1. Correctif vidéos HDR trop sombres & badges HDR (TV, Mobile & Desktop)
- **Détection unifiée du format HDR** (`VideoHdrKind` : `HDR10`, `HLG`, `DOVI_HDR10`, `DOVI_ONLY`) affichée sous forme de badge sur les fiches film/série et dans le lecteur (Android Mobile, Android TV et Windows Desktop).
- **Android Mobile & TV** : `SurfaceView` par défaut pour un rendu HDR matériel optimal (`TextureView` conservé uniquement si des réglages d'image ou le recadrage ultrawide sont actifs), détection `Display.mode.supportedHdrTypes`, transcodage SDR automatique pour les flux HDR10/HLG/Dolby Vision non supportés, `KEY_COLOR_TRANSFER_REQUEST = COLOR_TRANSFER_SDR_VIDEO` (Android 12+) et sélecteur rapide de mode HDR (`Auto` / `Forcer SDR` / `Direct`).
- **Windows Desktop** : tone-mapping Mobius **PQ (HDR10) / HLG → sRGB** temps réel via LUT (`HdrToneMapLut`) avec compensation de saturation GPU (`×1.18`), appliqué aussi au mini-lecteur, et sélecteur manuel (`Auto` / `HDR10` / `HLG` / `Off`).

### 2. Molette de la souris MoonlightWeb & RDP (Android TV & Mobile)
- **Nouvel helper `sendWheel(deltaX, deltaY)`** compatible MoonlightWeb et RDP natif.
- **Android TV** : interception native des événements `ACTION_SCROLL` (`AXIS_VSCROLL` / `AXIS_HSCROLL`) sur la `WebView` et boutons `▲`/`▼` en mode curseur reliés à la molette.
- **Android Mobile** : défilement molette au trackpad à 2 doigts.

### 3. Android TV — Fluidité accrue & durcissement anti-crash en navigation rapide
- **Réduction des recompositions & décodages** : `lastFocusedIndex`/`lastFilterKey` sortis du state réactif dans les bibliothèques, `isTopBarFocused` en lambda, mémoïsation des rangées d'accueil, pause auto-rotation Hero quand masqué, réutilisation des formes/pinceaux, décodage Hero `960×540`, `crossfade(false)` sur Suwayomi et limitation parallèle Coil sur TV/faible RAM (`maxRequests = 16`, `maxRequestsPerHost = 6`, 3 décodeurs).
- **Anti-crash en navigation D-Pad rapide / pendant le chargement** : déduplication des clés `LazyList`, suppression des `!!` restants et des `.first()` non protégés, garde `runCatching` sur `scrollToItem`/`animateScrollToItem`/`clearFocus`, indexation sécurisée dans le carrousel Hero et capture ciblée des exceptions transitoires de focus dans `TvActivity.dispatchKeyEvent`.

### 4. Kavita — Chargement et lecture plus fluides
- En-tête `Accept-Encoding: identity` sur les requêtes d'images Kavita (Android & Desktop) pour éviter une compression gzip inutile sur les JPEG/WebP.
- **Warm-up de la page de reprise** dès l'ouverture d'une fiche manga Kavita (Mobile, TV & Desktop).
- **Préchargement des 2 premières pages du chapitre suivant** dans le lecteur manga Android (avec priorité aux fichiers hors ligne).

---

## Nouveautés précédentes (`v0.7.31`)

### 1. Bureau à distance, Moonlight Web & Plex OAuth Mobile
- **Bouton *Réveiller* conditionnel** (masqué sans WoL) et **Portail interne unifié** sur Desktop Moonlight Web.
- **Configuration Apollo par PC simplifiée** : suppression du bloc global redondant, ajout des boutons **`Tester`** & **`Ouvrir`**, adresse MAC WoL par PC avec **`Auto MAC`**, menu `⋮` sur `AndroidMoonlightAppPosterCard` et reconnexion LAN ↔ VPN en direct dans le lecteur Moonlight Android.
- **Connexion Plex OAuth navigateur sur Android Mobile** (Android TV conserve `plex.tv/link`).

### 2. Audit complet & corrections de bugs (`core`, `desktop`, Android)
- `proxyAuthenticator` VPN (fix HTTP 407), fermeture propre des sockets/WebSockets SSL, correction deadlock `arp -a` WoL, pagination/stop scan RomM thread-safe, `lanBaseUrl`/`tailscaleControlUrl` dans la synchro Google Drive.
- Éviction bitmaps lecteur Desktop, préservation du proxy Moonlight actif, suppression différée KCEF, `touchRemoteDesktopHostLastConnected`, nettoyage des URLs LAN à la déconnexion, `adjustResize`, conservation `@JavascriptInterface` R8/ProGuard et corrections Z-order overlays TV.

### 3. Audit cosmétique & thèmes clair/sombre
- Adaptation complète aux thèmes clairs (`LIGHT_CLEAN` / `WARM_PAPER`), contrastes par luminance, alignement des tuiles PC/Moonlight, suppression des chevauchements (TopBar Desktop, listes perso), `Ellipsis`, harmonisation du français (vouvoiement, pluriels, espaces typographiques, `…`) et suppression des warnings `GoogleDriveUniverseSync`.

### 4. Navigation D-Pad Android TV améliorée
- Bords bloqués sur TopBar et Hero, infobulles instantanées (`80 ms`), `Haut`/`Bas`/`Retour` prévisibles (Accueil, Bibliothèques, Calendrier, Recherche, Bureau à distance, Paramètres deux volets).
- `cursorMode` limité au RDP natif, `MENU`/`Retour` sécurisés dans le lecteur Bureau à distance TV, ergonomie des lecteurs Vidéo/Manga/Audiobook TV, suppression des pièges clavier (`UniOutlinedTextField`) et des doubles arrêts `Checkbox`, focus fiable sur **Jouer** dans RomM et à chaque étape de l'Onboarding TV.

---

## Nouveautés précédentes (`v0.7.30`)

### 1. Serveur Apollo / Sunshine par PC dans Moonlight Web & logo Apollo
- **Configuration indépendante par PC** (`moonlightPeerApolloUrls` / `MoonlightPeerApolloConfig`) exposant un accès Apollo dédié à chaque machine présente dans Moonlight Web.
- **Logo solaire Apollo** affiché directement à côté du nom de chaque PC (`● PST-TTOURNIER [logo Apollo]`) — ambre si configuré, gris sinon — sur Desktop, Android Mobile et Android TV.
- **Ouverture rapide & configuration intuitive** : clic gauche (PC) / appui court (Mobile) / sélection D-Pad (TV) pour ouvrir Apollo dans le lecteur interne ; clic droit (PC) / appui long (Mobile) / section *« Serveurs Apollo par PC »* du dialogue *Modifier* pour configurer ou effacer les URLs distante/VPN et LAN (avec dérivation **`Auto :47990`** depuis l'adresse du PC).

### 2. Menu `⋮` harmonisé en bas à droite des tuiles PC à distance & Moonlight Web
- Le bouton menu `⋮` a été déplacé du coin supérieur droit vers le **coin inférieur droit (`BottomEnd`)** sur `DesktopRemotePcPosterCard`, `DesktopMoonlightAppPosterCard` et `AndroidRemotePcPosterCard` (mobile/tablette), pour s'aligner avec les autres tuiles média. Les boutons **Favori** et **Liste** restent en haut à droite.

### 3. Connexion Plex OAuth navigateur sur PC
- Sur **Windows Desktop**, la connexion Plex passe désormais par la vraie page OAuth navigateur (`https://app.plex.tv/auth#?...` avec `strong=true`) au lieu de l'écran d'association TV à 4 caractères (`plex.tv/link`), avec détection automatique du retour.
- **Android TV** conserve le flux `plex.tv/link` adapté à la télécommande.

---

## Nouveautés précédentes (`v0.7.29`)

### 1. PC Chrome `--app` — HUD supérieur Liquid Glass & fermeture automatique de la fenêtre
- **Barre supérieure Liquid Glass (`#cineris-ml-topbar`)** injectée directement dans la fenêtre dédiée Chrome/Edge `--app` (avec masquage systématique de la flèche latérale Moonlight Web sur toutes les plateformes et repli automatique après 5 s).
- **Contrôles intégrés** : tiroir `Raccourcis` + champ d'envoi de texte brut, `Verrouiller souris`, sélecteur de mode souris **persistant** (`Suivi / Relatif / Local` via `localStorage`), `Stats`, `Son / Muet`, `Plein écran`, `Quitter`.
- **Fermeture automatique de la fenêtre dédiée** au clic sur `Quitter` / `Exit` via interception locale `POST /__cineris/close-window` / `GET /?cineris_exit=1` (sans toucher aux autres fenêtres Chrome de l'utilisateur).
- **Option plein écran automatique (`--start-fullscreen`)** au lancement sur PC dans *Paramètres Bureau à distance*.

### 2. Profils qualité automatiques `LAN` / `VPN` & rafraîchissement du catalogue
- **Sélection automatique du débit et du FPS** selon la route détectée : valeurs par défaut **`35 Mbps / 60 fps` en LAN** et **`12 Mbps / 60 fps` en VPN** (entièrement configurables dans *Paramètres Bureau à distance*).
- **Rafraîchissement automatique du catalogue Moonlight Web** après la fermeture d'une session (délai court de synchronisation pour refléter immédiatement l'état réel sur PC, Mobile et TV).

### 3. Pliable (Z Fold 6), transfert Cast Moonlight Web & raccourci `Win+L`
- **Réadaptation à chaud de l'écran (Android Mobile / Z Fold 6)** : détection automatique des changements de ratio/orientation (`LocalConfiguration`) et bouton **`Réadapter`** / **`Réadapter l'écran`** dans la barre supérieure pour relancer le stream à la bonne résolution sans couper Apollo (`stopStreamOnly()`).
- **Cast / Transfert de session Moonlight Web (`MOONLIGHT_APP`)** sur le réseau local entre PC, Mobile et Android TV (sélecteur d'appareil depuis les tuiles et transfert en 1 clic depuis le HUD mobile sans arrêter l'hôte Apollo).
- **Raccourci `Win+L`** ajouté dans la barre de raccourcis clavier Android.

---

## Nouveautés précédentes (`v0.7.28`)

### 1. Moonlight Web — Expérience de streaming & UI Liquid Glass (PC, Android Mobile & Android TV)
- **Thème Cineris Liquid Glass** injecté sur la barre latérale et les modales Moonlight Web (dans Chrome `--app` externe) avec accent sémantique sur `Exit`.
- **Menu unique dans le lecteur interne (Android & PC KCEF)** : masquage du menu latéral à flèche de Moonlight Web pour ne garder que la barre supérieure Cineris (avec bouton `Stats` dans `Raccourcis`), et fermeture complète de la session Apollo/Sunshine (`POST /api/host/cancel` + arrêt WebRTC) depuis le bouton `✕` / `Exit`.
- **Résolution adaptative automatique (`Virtual Display` sans bandes noires)** : requête automatique des dimensions exactes de l'écran/fenêtre (ex. Galaxy Z Fold 6 déplié `1856×2160` / `2160×1856`, tablettes, écrans ultrawide PC) via `videoSize=custom`.
- **Statut « En cours » exact par application** : résolution de `current_game` via `/api/host?host_id=...` pour ne marquer que l'application réellement active (plus toutes les tuiles du PC en même temps), avec badge d'état dans l'en-tête à côté de `Arrêter`.

### 2. Clavier virtuel Android & raccourcis clavier Moonlight Web
- **Barre de raccourcis collée au-dessus du clavier virtuel Android** (`Esc`, `Tab`, `Win`, `Alt+Tab`, `Ctrl+C/V/Z`, flèches, `Suppr`, `Alt+F4`, `Gest. tâches`, `Ctrl+Alt+Suppr`, `Coller`) avec bouton de fermeture rapide à droite.
- **Fermeture du clavier en 1 seule fois** : synchronisation `WindowInsets.ime` + `visualViewport` + masquage du bouton flottant `⌨×` pour empêcher la réouverture intempestive du clavier.
- **Raccourcis fiabilisés (`KeyboardEvent`)** compatibles Moonlight Web v2.x et v3.x avec envoi séquencé des modificateurs.

### 3. Accès rapide Apollo / Sunshine intégré dans Moonlight Web (PC & Android)
- Nouveaux champs optionnels **URL Apollo distante/VPN** et **URL Apollo locale LAN** (avec bouton **`Auto :47990`**) dans la configuration d'un hôte Moonlight Web.
- Bouton **`Apollo`** en 1 clic dans l'en-tête Moonlight Web pour ouvrir l'interface d'administration Apollo (appareils appairés & applications) directement dans le lecteur interne.

---

## Nouveautés précédentes (`v0.7.27`)

### 1. Tuiles Moonlight Web harmonisées & affichage à plat (PC, Android Mobile & Android TV)
- **Visuel uniforme `2:3`** identique aux tuiles PC (`Mes PC (RDP, Apollo & Web)`) : fond dégradé, icône centrée, badges, nom d'hôte et pastille de statut.
- **Suppression du grand bloc conteneur Moonlight Web** : les tuiles s'affichent directement à plat sous un en-tête léger (en grille `FlowRow` sur PC/Mobile et en `LazyRow` sur TV).

### 2. Clavier Moonlight Web corrigé (PC & Android) + raccourcis rapides
- **PC (Chrome `--app` & lecteur interne KCEF)** : helper JS injecté via le proxy local Cineris (et en secours dans KCEF `onLoadEnd`) pour restaurer automatiquement le focus clavier après clic sur la vidéo ou la barre latérale, et transférer les frappes si le focus reste piégé dans `#sidebar-root`.
- **Android** : saisie **IME temps réel** (Gboard / clavier Samsung) sans attendre la fermeture du clavier, bouton **Clavier** en 1 tap sur la pastille supérieure repliée, et correctif de perte de focus `WebView`.
- **Barre de raccourcis** étendue à Moonlight Web sur PC et Android (`Ctrl+Alt+Suppr`, `Win`, `Alt+Tab`, `Gest. tâches`, `Ctrl+C/V/Z`, `Alt+F4`, `Win+D/L`, envoi de texte brut pour mots de passe et caractères spéciaux AZERTY).

### 3. Android TV — Bandeau Hero au démarrage & correctif crash D-Pad
- **Affichage garanti du bandeau Hero dès le démarrage** avec recalage automatique tout en haut de l'accueil lors de l'hydratation du catalogue et stabilisation du `LazyColumn`.
- **Correctif du crash en appuyant sur Bas depuis `Accueil`** : `firstContentFocusRequester` toujours attaché à une cible unique sur la première rangée visible et isolation du `HorizontalPager` décoratif du bandeau Hero (`focusProperties { canFocus = false }`).

---

## Nouveautés précédentes (`v0.7.26`)

### 1. Tuiles poster 2:3 pour Moonlight Web & tous les PC distants + Favoris / Listes perso (PC, Android Mobile & Android TV)
- **Apps Moonlight Web (`MOONLIGHT_APP`)** affichées en tuiles poster 2:3 avec jaquette authentifiée (`/api/app/image` mise en cache) ou visuel stylisé, badges `PC`/`STREAM` + `HDR`.
- **Tous les PC distants (`REMOTE_PC`)** — *Windows RDP*, *Apollo / Sunshine*, *Guacamole*, *Web* — affichés en tuiles poster 2:3 color-codées avec pastille en ligne/veille, badges preset/route et menu d'actions rapides (*Ouvrir*, *mstsc.exe* / *Windows App*, *Wake-on-LAN*, *Modifier*, *Supprimer*).
- **Favoris & Listes personnalisées** : ajout direct depuis la tuile et lancement en **1 clic** depuis l'accueil (PC, Mobile & focus D-Pad sur Android TV), avec filtrage automatique si `hideRemoteDesktop` est activé.

### 2. Connexion automatique Moonlight Web (PC, Android Mobile & Android TV)
- **Proxy loopback HTTP + WebSocket (`MoonlightAutoAuthProxyServer`)** sur PC : injecte automatiquement `Authorization: Bearer` + `Cookie: mlSession=…`, se relogue sur `HTTP 401/403` et **supprime le bandeau d'avertissement Chrome** `--unsafely-treat-insecure-origin-as-secure`.
- **Auto-login garanti sur Android WebView** avant le premier chargement de la page.

### 3. Mini menu Paramètres dans la page Bureau à distance (PC, Android Mobile & Android TV)
- Bouton engrenage + raccourci **« Ports… »** dans le scanner LAN : **ports personnalisables** pour RDP, Apollo/Sunshine et Moonlight Web/Guacamole (vérification HTTP anti-faux-positifs, plus de port `8095` codé en dur).
- Options de vitesse du scan LAN, délai Wake-on-LAN, proxy auto-auth, fenêtre dédiée Chrome/Edge, ping automatique à l'ouverture et taille des tuiles.

---

## Nouveautés précédentes (`v0.7.25`)

### 1. Intégration directe des hôtes & applications Moonlight Web (PC, Android Mobile & Android TV)
- **PC appairés & applications 1 clic** (`Desktop`, `Virtual Display`, `Steam`, jeux…) affichés directement dans les cartes Moonlight Web (`<baseUrl>/stream.html?hostId=…&appId=…`), avec badge `HDR` et boutons *Réveiller* / *Arrêter*.
- **Connexion inline** sur `HTTP 401`, champs d'identifiants optionnels dans la fenêtre d'ajout/édition, injection automatique du cookie `mlSession` (WebView Android & KCEF) et chiffrement DPAPI Windows au repos.
- **Scan LAN étendu au port `8095`** (en plus de `8080`, avec filtrage anti-faux-positifs) et **correction des boutons tronqués** sur les cartes PC.

### 2. Thèmes visuels multi-palettes (PC, Android Mobile & Android TV)
- **6 thèmes intégrés** : *Cinéma Sombre*, *Noir AMOLED*, *Bleu Minuit*, *Ardoise Graphite*, *Clair Épuré* et *Papier Chaud*, avec sélecteur visuel dans *Paramètres → Apparence* et à l'étape 4 de l'assistant.
- Synchronisation **Google Drive** et adaptation dynamique des contrastes, de la couleur d'accent et des barres système Android.

### 3. Nouvel assistant de démarrage en 4 étapes & réglages par défaut (PC, Android Mobile & Android TV)
- Parcours structuré : **1. Compte Google / QR / PIN / LAN** → **2. VPN & Provisioner SSO** (passage automatique dès détection) → **3. Services** → **4. Organisation & Affichage** (retour direct à l'accueil).
- Nouveaux réglages par défaut Cineris appliqués à la première ouverture.

### 4. Pings services optimisés & ouverture rapide des chapitres Kavita (PC, Android Mobile & Android TV)
- Requêtes de santé légères pour **Kavita**, **ROMarr** et **Plex**.
- **Ouverture de chapitres accélérée** : écriture disque asynchrone après affichage mémoire sur PC, préchargement du chapitre suivant et appels parallèles sur Android.

---

## Nouveautés précédentes (`v0.7.24`)

### 1. Déduplication de la bibliothèque RomM & sélecteur de versions (PC, Android Mobile & Android TV)
- Regroupement serveur **`group_by_meta_id=true`** par défaut et déduplication client Union-Find (`sibling_roms`, ID fournisseurs partagés ou titre normalisé sans fusionner des éditions distinctes).
- **Sélecteur de versions cliquable** dans *« Autres versions disponibles »* (focusable au D-Pad sur Android TV) avec conservation des variantes fusionnées après `loadRommDetail`.

### 2. Fenêtre de streaming dédiée Moonlight Web / Apollo (PC)
- Ouverture automatique dans une **fenêtre dédiée Chrome / Edge / Brave (`--app`)** avec profil isolé (`H.264 • Manettes`), support HTTP LAN/VPN, HTTPS auto-signé, proxy VPN et Wake-on-LAN optionnel.
- Bouton principal **`Ouvrir le stream`** et bouton secondaire **`Interne`** (repli KCEF automatique si aucun navigateur Chromium n'est installé).

### 3. Correctifs KCEF Bureau à distance (PC)
- Ajout de **`--disable-features=WebRtcHideLocalIpsWithMdns`** (fix timeouts mDNS WebRTC) et redirection des popups `window.open` dans le navigateur intégré (`onBeforePopup`).

---

## Nouveautés précédentes (`v0.7.23`)

### 1. Fluidité du lecteur vidéo Windows (PC) — suppression des saccades
- **Horloge Windows `1 ms`** (`winmm` `timeBeginPeriod(1)`), **horloge maître atomique `DesktopMasterClock`** avec asservissement audio lissé (PLL `≤ 5 ms`), et **monotonie PTS** (`normalizeMonotonicVideoPtsUs`).
- **Files élargies** (`videoQueue` 18 / `audioQueue` 320), upload Skia anticipé avant l'attente PTS, seuil de drop relevé à `-65 ms`, et `VideoFrameSurface` en `Canvas` sans recomposition Compose par image.

### 2. Correction définitive de la suppression de jeux RomM (`HTTP 403`) + `cineris-provisioner`
- Remplacement du scope inexistant `roms.delete` par **`roms.write`** (+ `firmware.write`) dans `RommRepository` et `cineris-provisioner` (`currentRomMTokenScopesVersion = 3`).
- Retrait du filtrage par groupes Windows/AD dans `cineris-provisioner` pour les clés RomM (un admin RomM non admin Windows reçoit bien `roms.write`), et régénération forcée de clé `rmm_...` à la saisie d'identifiants dans *Paramètres → RomM*.

### 3. Fondu sans démarcation sur les fiches détail Windows (PC)
- Voiles de lisibilité, vignette latérale et halo d'accent intégrés dans le masque `BlendMode.DstIn` progressif jusqu'à `0.98f`–`1.00f` (`DesktopDetailHeroBackdrop` & `DesktopRommScreens`).

---

## Nouveautés précédentes (`v0.7.22`)

### 1. Correction des couleurs Dolby Vision (Profil 5) — PC, Android Mobile & Android TV
- **Détection automatique Dolby Vision Profil 5 / non-HDR10** sur **Plex** et **Jellyfin** (`DOVIProfile`, `DOVIBLCompatID`, `VideoRangeType`, `AVCOL_SPC_ICTCP`, `AV_PKT_DATA_DOVI_CONF`, `dvhe.05` / `dvh1.05`).
- **Bascule automatique vers le transcodage SDR 1080p** sur PC et sur les appareils Android sans décodeur/écran Dolby Vision (en respectant un choix manuel *Original* et les fichiers hors-ligne).

### 2. Correction de la suppression de jeux RomM (`HTTP 403 Forbidden`) + `cineris-provisioner`
- Ajout des scopes **`roms.write`**, **`roms.delete`**, **`platforms.write`**, **`collections.write`** et **`tasks.run`** lors de la connexion et de la création des client tokens **`rmm_...`** dans Cineris et `cineris-provisioner`.
- Renouvellement automatique des anciens tokens en cache dans `cineris-provisioner` (`RomMTokenScopesVersion = 2`), repli JWT/Basic Auth sur `403` et message d'erreur explicite.

### 3. Refonte des fonds de pages cinéma sur Windows (PC)
- Fonds adaptatifs plus profonds (`#05070C`, halos studio maîtrisés, vignette latérale subtile) et voiles de lisibilité déplacés hors du masque `DstIn` dans `DesktopDetailHeroBackdrop`.

### 4. Paramètres, Navigation & Scanner LAN
- **Sous-onglets haute visibilité** (`DesktopSettingsSubTabBar` & `SettingsSubTabBar`) : barre segmentée sombre à fond plein accentué, contraste automatique et anneau de focus TV.
- **Tuiles d'aperçu & sous-menu Paramètres PC** : fix de navigation/`key` des panneaux (*Services* `X / 13 actifs`, *Google Drive*, *Cache & Stockage* + *Mises à jour*) et ajout du raccourci direct **`Cache`** (grille 6×2).
- **Onglet `Chronologie` déplacé tout à droite (en dernier)** dans les fiches Univers / Sagas (PC, Android Mobile & Android TV).
- **Scanner réseau local (LAN)** : empreinte HTTP stricte sur le port **`8080`** (*Moonlight Web Stream* / *Apache Guacamole* uniquement) évitant les faux positifs (ex. qBittorrent).

---

## Nouveautés précédentes (`v0.7.21`)

### 1. Audit complet & fiabilisation d'Android TV
- **Stabilité anti-crash** : remplacement des `focusProperties` directionnels par `safeFocusNavigation` (`TvFocusSafety`) pour éliminer `IllegalStateException: FocusRequester is not initialized`.
- **Accueil & fiches Séries / Univers** : affichage fiable du **bandeau Hero** au démarrage (`KeepCarouselAtStartOnPrepend` + snap initial) et chargement découplé des **saisons & épisodes** avec états d'erreur et bouton *Réessayer*.
- **27 correctifs d'audit Android TV** : bannières haut d'accueil accessibles au D-Pad, TopBar & Hero compacts sur 960×540dp, Onboarding QR/PIN fixe + liste LAN scrollable, suppression de tous les `LazyColumn` multi-racines (Univers, Mangas, Audiobooks, RomM, Acteur), fiches Films/Univers ajustées pour 540dp, HUD/curseur/champs/toggles Bureau à distance TV, `TvCinemaSeekBar` & `TvPlexQuickActionsBar`, dialogues *Chapitres*/*Vitesse* livre audio, anneaux de focus & restauration de focus TV/Bibliothèques/Paramètres.

### 2. Refonte visuelle & structurelle de la Télécommande virtuelle (Mobile, TV & PC)
- **Android Mobile** : nouvelle interface à **3 onglets** (*Télécommande* avec D-Pad circulaire / Trackpad + rockers Volume/Épisode, *Lecture* avec sliders seek/volume + grille 2×2 pistes/sync `0 ms`, *Clavier* avec recherches récentes et lanceur de sections).
- **Windows Desktop** : dialogue **2 colonnes** en verre fumé avec suivi d'état en direct (`fetchRemoteStatus`) et relais clavier PC.
- **Android TV** : prise en charge du saut direct vers n'importe quelle section (`NAV_SECTION`).

---

## Nouveautés précédentes (`v0.7.20`)

### 1. Refonte complète du Bureau à distance (PC, Android Mobile & Android TV)
- **Réseau & VPN intégré (`LAN` / `VPN`)** : double adresse `LAN` / `VPN` avec bascule automatique selon l'état du tunnel, routage TCP des sessions RDP **et** des sondes de latence à travers le VPN intégré (`openTcpSocket` HTTP `CONNECT`).
- **Connexion RDP 1 clic** : identifiants mémorisés, préférences audio / presse-papiers / NLA (CredSSP), profil de qualité **Full HD 1080p**, et correction de la sourdine audio Web Audio.
- **Découverte & réveil intelligents** : **Scanner réseau local (LAN)** détectant RDP (`3389`), Sunshine/Apollo (`47990`), Moonlight Web Stream (`8080`) + adresse MAC ARP best-effort ; bouton **Réveiller & Ouvrir** avec attente automatique de mise en ligne après Wake-on-LAN.
- **Hub & formulaire modernisés** : favoris ⭐, tri par utilisation récente, badges `LAN`/`VPN` + latence (`ms`) + `1 clic`, formulaire regroupé (RDP / Jeux / Web) avec **Tester la connexion** intégré.
- **Contrôles en session enrichis** :
  - **Android Mobile** : mode **Trackpad tactile** (tap = clic G, 2 doigts = clic D, glisser 2 doigts = molette, pilule flottante *Clic G / Clic D / Glisser / ↑↓*), barre secondaire de **raccourcis** et dialogue **Coller texte**.
  - **Android TV** : curseur D-Pad accéléré avec **Clic droit** et **Défilement ↑/↓**.
  - **Windows Desktop** : barre supérieure enrichie (`LAN`/`VPN`, `720p`/`900p`/`1080p`/`Natif`, échelle `Ajuster`/`Remplir`/`1:1`, `Ctrl+Alt+Suppr`, `Win`, `Alt+Tab`, reconnexion) + ligne **`+ Raccourcis`** dépliable au-dessus du `SwingPanel` avec envoi de texte inline.

### 2. Paramètres réorganisés & plus fluides (PC, Android Mobile & Android TV)
- **Sous-onglets thématiques** dans les pages de paramètres pour une navigation plus rapide.
- **Services connectés remontés en tête** et services non configurés repliés dans *« Ajouter un autre service »* (avec auto-ouverture lors d'une recherche).
- **Barre de santé rapide** sur Android (`LAN`/`VPN` + bouton **Tout tester** + latence) et vue d'ensemble des Paramètres épurée.

### 3. Correctifs & `cineris-provisioner`
- **Ancrage automatique des bandeaux** *Ajouts récents* et *Reprendre la lecture* lors de l'arrivée de nouveaux mangas en tête de liste (PC, Mobile & TV).
- **RomM** : renouvellement automatique du client token permanent (`rmm_`) lorsqu'un JWT expiré est présent et que l'identifiant/mot de passe est saisi dans *Tester et enregistrer*.
- **Android Mobile** : raccourcissement automatique de *Nouvelle partie* en *Relancer* sur cartes étroites.
- **`cineris-provisioner` (Docker)** : diagnostics non-bloquants au démarrage (exposés sur `/healthz`) + option opt-in `allow_password_reset_for_expired_token` pour régénérer les tokens RomM expirés.

---

## Nouveautés précédentes (`v0.7.19`)

### 1. VPN, Provisioner SSO & RomM
- **Actualisation automatique des services au basculement du VPN** (PC & Android/TV) : purge du pool de connexions, mise à jour du proxy et sonde automatique pour afficher/masquer les services accessibles selon l'état du tunnel.
- **Correction de l'erreur RomM `HTTP 401: {"detail":"Not authenticated"}`** : ajout du scope `me.write`, création de **client token permanent (`rmm_`)** avec repli Basic Auth et renouvellement automatique des JWT expirés dans `cineris-provisioner`.
- **Modale de configuration SSO épurée** (Mobile, TV & PC) : retrait de l'affichage des badges de groupes Authelia / AD détectés sous le nom du compte.
- **Éditeur de profils** (Mobile, TV & PC) : retrait du bloc de création/liaison manuelle Kavita (géré via `cineris-provisioner`).

### 2. Interface & Parité PC / Android
- **Cartes « Reprendre la lecture » unifiées** (PC & Android) : style Android (`RoundedCornerShape(10.dp)`, bouton principal translucide teinté, secondaire `SurfaceElevated`/`GlassElevated`) avec les actions PC (**`Reprendre`** + **`Recommencer`** / **`Nouvelle partie`**), titre cliquable avec chevron `›` et reprise manga forcée à la page 1 au redémarrage.
- **Bouton Retour flottant / sticky** en haut à gauche sur toutes les pages de détail (PC & Android).
- **Menu Paramètres PC aligné sur Android** (ordre des raccourcis et de la grille), lien *« Tout ouvrir »* remplacé par l'en-tête **`PARAMÈTRES` cliquable** (PC & Mobile).
- **Correction du crash `DesktopImageLoader not provided`** sur la fenêtre Compte Google PC.
- **Android Mobile** : navigation par **swipe horizontal tactile** entre *Univers* et *Jeux rétro*, et correction du retour à la ligne déformant le badge **`avis`** sur écran étroit.
- **Nettoyage** : suppression de tous les boutons **« Surprends-moi »** (et leurs modales / entrée palette de commandes) sur PC, Android Mobile et Android TV.

---

## Nouveautés précédentes (`v0.7.18`)

### 1. VPN Headscale/Tailscale & Auto-configuration SSO (`cineris-provisioner`)
- **Menu VPN repensé en accordéon** (replié automatiquement à la connexion) avec section **Options avancées** (clé pre-auth, etc.) et **bouton interrupteur VPN** rapide sur l'accueil.
- **Double URL LAN / VPN** sur les services avec **liseré** indiquant l'URL sélectionnée automatiquement et **badges d'IP/hôte actifs** (`LAN · host:port` / `VPN · host:port`) à côté des 13 noms de services dans les Paramètres.
- **Carte Auto-configuration SSO épurée** (URL masquée quand le provisioner est détecté, bouton *URL manuelle*) ajoutée également dans **Acquisitions** (PC, Android Mobile & Android TV).
- **Corrections RomM, Suwayomi & Kavita** : prise en charge complète de ROMarr et Suwayomi dans le provisioner, gestion des redirections HTTP et clés API Kavita, plus de pop-up automatique du provisioner une fois configuré, et retrait de la liaison/création auto Kavita lors de l'import des profils Plex/Jellyfin.

### 2. Compte Google, Télécommande TV & QR TV (Parité Mobile, TV & PC)
- **Gestion complète du compte Google** accessible directement en cliquant sur l'en-tête du compte en haut du menu (Mobile & PC) ou dans la modale profil (Android TV) : connexion, synchronisation manuelle, changement de compte, annulation et suppression/déconnexion avec confirmation.
- **Bouton Télécommande TV / PC** dans la barre supérieure (Mobile & PC) affiché **uniquement lorsqu'une TV / appareil Cineris compatible est détecté** sur le réseau local (scan LAN silencieux au démarrage, au retour et toutes les 60 s hors lecture plein écran).
- **Bouton `Télécommande` permanent** dans le pied du menu profil (entre *Synchro* et *QR TV* sur Mobile, entre *Synchro* et *Profils* sur PC) + raccourcis **`Bureau distant`** & **`VPN`** en tête de grille (avec `VPN` retiré de la grille des paramètres pour un équilibre parfait).
- **Modale QR TV enrichie** sur Android : onglet **Détection & PIN** avec scan LAN automatique et saisie manuelle `IP:port` + code PIN à 6 chiffres.

---

## Nouveautés précédentes (`v0.7.14`)

### 1. Fond dynamique diffus, bandeau teinté & Favoris stabilisés
- **Transition diffuse** entre l'image d'en-tête et le fond adaptatif sur les fiches médias pour éliminer la ligne de démarcation.
- **Bandeau supérieur teinté** automatiquement selon la couleur de la page active (hors accueil).
- **Glisser-déposer des Favoris (PC)** stabilisé même lors de déplacements rapides de la souris.

### 2. Audit & fiabilisation complète — Android Mobile & Android TV
- **Navigation & stabilité** : corrections D-Pad sur Android TV, déduplication des clés dans les listes/grilles, gestion propre des annulations de coroutines et protection des caches de thème dynamique.
- **Émulation & RomM** : exclusion stricte du lecteur web pour les consoles non prises en charge (`PS3`, `PS Vita`) et normalisation complète des slugs.
- **Watchlist Plex** : pagination complète au-delà de **100 éléments**, correspondance fiable via `originalTitle` et déduplication des affiches disponibles.
- **Contrôle parental & lecteurs** : respect cohérent de `readOnlyMode`, `hideGames` et du code PIN sur l'ensemble des écrans mobiles et TV, et corrections visuelles/techniques sur les lecteurs vidéo, manga et livres audio.

### 3. Audit & fiabilisation complète — Windows Desktop (PC)
- **Progression & données protégées** : les chapitres manga déjà lus ne sont plus rétrogradés à la page 1 lors d'une relecture (et le retour depuis la page 1 ouvre bien la dernière page du chapitre précédent) ; le statut *terminé* des livres audio est préservé à la réécoute et à la fermeture ; conservation des identifiants `Kavita` principaux et des métadonnées ROM hors-ligne pour les consoles désélectionnées.
- **Cache hors-ligne Windows sécurisé** : préservation des couvertures de livres audio lors du nettoyage vidéos/mangas, `.callTimeout(0)` sur les téléchargements volumineux (avec `.callTimeout(45s)` sur l'API), fichiers temporaires `.part_<nanoTime>` anti-verrous Windows, fermeture automatique des médias en cours avant suppression et section *Livres audio* intégrée dans les Paramètres et la page Hors-ligne.
- **Webtoons haute netteté** : `DesktopImageLoader.decodeBounded` plafonne désormais par budget total de pixels (**4,5 MP**) et limite texture GPU (**8192 px**) afin de ne plus réduire les bandes Webtoon verticales (`600×4000`).
- **Raccourcis clavier & touches multimédia** : protection de la saisie dans tous les champs texte (`isTextFieldFocused`), et routage des touches multimédia matérielles / manette vers le lecteur de livres audio quand aucune vidéo n'est active.
- **Contrôle parental, RomM & Univers** : application cohérente de `readOnlyMode`, `hideGames` et du PIN Admin (`DesktopApp`, `Univers`, `Bazarr`, `Calendrier`, `Téléchargements`, `Bureau à distance`) ; déduplication des consoles RomM, overlay de téléchargement / badge *En file* et actions d'annulation dans le menu `⋮` ; onglet **Chronologie** à nouveau accessible dans les Univers et sélecteur de jaquettes scrollable adapté au **720p**.
- **Cohérence visuelle** : badge `ANIMÉ` (`AnimePink`) sur les films d'animation, labels `Komga`/`Kavita` exacts, masquage de la Watchlist Plex sans token Plex, voile sombre retiré sans image hero, clic bloqué sous le lecteur audio plein écran et libération propre des prévisualisations vidéo.

---

## Historique récent (`v0.7.x`)

> L'historique complet et tous les changelogs détaillés sont disponibles sur [Releases GitHub](https://github.com/Naito12/Cineris/releases).

- **`v0.7.12`** — Passage en numérotation pré-1.0 (`0.x.x`), refonte du **mini-lecteur vidéo PiP** (`S`/`M`/`L` via bouton ou `Ctrl + Molette`, barre de progression cliquable/glissable, `−10 s / +10 s`, sous-titres et double-clic), bandeau de consoles RomM défilable horizontalement, focus automatique de la recherche et croix circulaire épurée sur *Reprendre la lecture*.
- **`v0.7.11`** — **Livres audio hors-ligne** (PC & Android) avec resynchronisation de la progression, scanner d'émulateurs Android en 1 clic, **Smart Offline** (nettoyage auto des vidéos vues), **chiffrement au repos** (**Win32 DPAPI** / **Android Keystore AES-GCM 256 bits**), `SecretRedactor`, rapport de crash local anonymisé, **APK réduit de 42 %** (R8/ProGuard + filtrage ABI/langues), cache HTTP 24 Mo et fichier `compose_stability.conf`.
- **`v0.7.8 – v0.7.10`** — Menus verticaux **`⋮` unifiés** + clic droit contextuel sur PC, design **glassmorphism** unifié (`DesktopStyledDropdownMenu`), **sélecteur hors-ligne** précis (saisons/épisodes et chapitres manga), boutons **« Voir l'univers »** et **« Recommencer »** à côté de Lecture/Reprendre, détection **1-clic** des émulateurs Windows, exclusion des consoles incompatibles d'EmulatorJS (PS3/Vita), badge **`ANIMÉ`** dans *Ajouts récents*, filtres de saisons et jaquettes d'univers personnalisables.
- **`v0.7.5 – v0.7.7`** — Remplacement complet du système d'épinglage par **Favoris ❤️** multi-médias (Univers, Jeux, Films, Séries, Mangas) avec migration automatique, **overlays au survol PC** (icône centrale adaptée au type de média + menu `⋮` unique), démarrage en **lecture seule** avec détection réseau progressive des services d'acquisition, **refonte complète du Scanner RomM** (fournisseurs, proxys, gestion de bibliothèque, arrêt réel côté serveur et jaquettes dans *Corriger l'association*) et listes personnalisées atomiques.
- **`v0.7.1 – v0.7.4`** — **Cross-save PC ↔ Android** pour émulateurs externes (RomM + SAF + `.cineris_bak`), **BIOS / Firmwares RomM automatiques** avec envoi direct depuis l'application, **lecteur RDP interne IronRDP** (client WebAssembly + passerelle `RDCleanPath` Kotlin), **contrôle parental** (4 droits par profil), **listes personnalisées & rangées intelligentes**, **notifications système natives**, **mise à jour intégrée 1-clic PC**, navigation **manette Big Picture PC**, **langues de jeux en français**, progression temps réel **Radarr / Sonarr** et réassociation **Plex / RomM**.

---

## Services pris en charge

| Service | Rôle dans Cineris | Plateformes |
| :--- | :--- | :--- |
| **Plex** | Streaming vidéo (films, séries, animes), reprise, marqueurs Intro/Ending, aperçus BIF, **Watchlist Plex**, édition/réassociation serveur, profils **Plex Home** & PIN | Windows, Android Mobile, Android TV |
| **Jellyfin** | Streaming vidéo seul ou fusionné avec Plex, reprise, pistes audio/sous-titres, édition serveur, profils multi-utilisateurs | Windows, Android Mobile, Android TV |
| **Kavita** | Bibliothèque **Livres & Mangas**, tomes/chapitres avec jaquettes, progression par utilisateur, compte dédié synchronisé par profil | Windows, Android Mobile, Android TV |
| **Komga** | Bibliothèque comics, BD et mangas (seule ou fusionnée avec Kavita) avec suivi de lecture, séries et tomes | Windows, Android Mobile, Android TV |
| **Audiobookshelf** | Bibliothèque et lecteur interne complet de **Livres audio & Podcasts** (chapitres, vitesse, minuterie, mode **hors-ligne**) | Windows, Android Mobile, Android TV |
| **RomM** | Bibliothèque **Jeux rétro**, cache disque, **BIOS/Firmwares auto**, **scanner complet**, **cross-save cloud**, moteur **Libretro natif** & routage vers émulateurs externes | Windows, Android Mobile, Android TV |
| **ROMarr** | Recherche multi-consoles, ajout et suivi de jeux (mises à jour/DLC, plateformes, tags), recherche interactive des releases, calendrier **Jeux** et file active | Windows, Android Mobile, Android TV |
| **Suwayomi** | Recherche, ajout, suivi par catégories, téléchargement auto/manuel de chapitres mangas (**API GraphQL** + **Explorateur GraphQL** intégré) | Windows, Android Mobile, Android TV |
| **Radarr** | Recherche, ajout, suivi, déplacement de dossier racine (`moveFiles`), recherche interactive des releases et progression temps réel | Windows, Android Mobile, Android TV |
| **Sonarr** | Recherche, ajout, gestion par saisons, déplacement de dossier racine, recherche interactive des releases et calendrier des sorties | Windows, Android Mobile, Android TV |
| **Bazarr** | Liste des sous-titres manquants, recherche manuelle et téléchargement direct depuis les fiches films/épisodes ou l'onglet dédié | Windows, Android Mobile, Android TV |
| **Chaptarr** | Recherche, ajout et suivi de livres / ebooks dans la recherche unifiée et la file de téléchargements | Windows, Android Mobile, Android TV |
| **Kapowarr** | Recherche, ajout et suivi de comics avec progression en direct et gestion des téléchargements | Windows, Android Mobile, Android TV |
| **Bureau à distance / Stream PC** | Client **IronRDP** intégré (`RDCleanPath` + NLA/CredSSP), **Moonlight-Web / Apollo / Sunshine / Guacamole / noVNC**, Wake-on-LAN et sonde live | Windows, Android Mobile, Android TV |
| **Google Drive** | Sauvegarde et synchronisation automatique multi-appareils des serveurs, univers, favoris, listes, temps de jeu et réglages (`drive.appdata`) | Windows, Android Mobile, Android TV |

---

## Fonctionnalités détaillées

### 1. Catalogue, Univers, Favoris & Listes
- **Univers unifiés & Chronologie intelligente** : regroupement automatique par franchise/collection réunissant films, séries (**Plex** / **Jellyfin**) et mangas (**Kavita** / **Komga**), tri chronologique intelligent (*SagaChronologyEngine*), édition en ligne du nom et **sélecteur de jaquette multi-plateformes** (avec import local et URL personnalisée).
- **Favoris ❤️ & Listes personnalisées** : rangée **Favoris** unifiée sur l'accueil acceptant tous types de médias (Univers, Jeux, Films, Séries, Mangas) avec **glisser-déposer à la souris sur PC**, plus des **listes multi-médias personnalisées** synchronisées via Google Drive et des rangées intelligentes (*Films rapides < 1h45*, *Jeux prêts à jouer*, *Mangas • Nouveaux chapitres*).
- **Overlays PC & Menus verticaux `⋮` unifiés** : icône centrale adaptée au média (lecture, livre, manette, casque — aucune sur Univers), cœur de favori unique, clic droit contextuel sur les cartes, et menu `⋮` complet à côté du bouton principal sur toutes les fiches (**Corriger l'association**, **Modifier**, **Télécharger hors-ligne**, **Favoris**, **Liste**, **Supprimer**).
- **Fond dynamique adaptatif & Fiches Acteurs** : palette ambiante extraite des affiches sur toutes les fiches médias et filmographie complète par acteur/réalisateur depuis votre bibliothèque.
- **Découverte, Watchlist Plex & Ajouts récents** : **Watchlist Plex** à deux états (ajout/retrait dynamique), badge **`ANIMÉ`** sur les films d'animation, regroupement des saisons complètes, recherche globale unifiée, **6 modes de tri**, filtre **`4K`**, bouton **« Surprends-moi »** et carrousels **« Similaires »**.

### 2. Lecteur Vidéo & Mini-lecteur PiP (Plex & Jellyfin)
- **Lecture directe & Transcodage HLS** : bascule rapide `Auto ON / Auto OFF` et choix manuel de qualité (Originale → 360p).
- **Enchaînement multi-saisons & Marqueurs** : file continue sur toutes les saisons avec carte **« Épisode suivant »** et saut manuel ou automatique de **4 types de marqueurs** (**Intro**, **Opening**, **Ending**, **Preview**) repérés en couleur sur la barre de lecture.
- **Audio, Sous-titres & Image** : mémorisation des pistes par série, synchro audio/sous-titres en direct (`±50 ms / ±250 ms`), support **SRT / ASS / SSA / VTT / PGS / VobSub**, réglages image (luminosité, contraste, saturation), **Cinémascope 21:9**, aperçu miniature BIF, capture d'écran PNG (`~/Pictures/Cineris/`), amplification dialogue, minuterie de veille et *Stats for Nerds*.
- **Gestes & PiP amélioré** : double-tap, balayage luminosité/volume et appui long `2.0x` sur Mobile ; **mini-lecteur PiP** flottant **3 tailles mémorisées (`S` / `M` / `L`)** redimensionnable via bouton ou `Ctrl + Molette`, barre de progression interactive, boutons `−10 s / +10 s`, sous-titres et double-clic pour agrandir (utilisable en parallèle du lecteur de jeux et du lecteur manga).

### 3. Lecteur Livres & Mangas (Kavita, Komga & Suwayomi)
- **4 modes de lecture** : **Manga (D→G)**, **Classique (G→D)**, **Webtoon (vertical)** et **Double Page** (décalage couverture et sens réglables).
- **Confort visuel & Rythme** : zoom fluide, 4 filtres image (**Normal**, **Contraste élevé**, **Noir & Blanc**, **OLED Inversé**), 3 fonds (**Noir OLED**, **Gris sombre**, **Sépia**), grille visuelle des pages, suivi du rythme de lecture et marqueur **« Lu »** fiable en lecture continue.
- **Suwayomi intégré** : badge **« NOUVEAU CHAPITRE »**, téléchargement auto/manuel des nouveaux chapitres, sélecteur de jaquettes (**Kavita/Komga** ou **Suwayomi**), suppression automatique après lecture et sélection multiple de chapitres pour le hors-ligne.

### 4. Livres audio (Audiobookshelf)
- **Bibliothèque & Lecteur complets** : filtres (statut, tri, genre), chapitres, sauts `−15 s / +30 s`, vitesse variable, minuterie de veille, reprise exacte synchronisée et **mini-lecteur persistant** pilotable par la télécommande virtuelle.
- **Mode hors-ligne** : téléchargement local des livres audio sur PC et Android avec resynchronisation automatique de la progression à la reconnexion.

### 5. Jeux rétro, Libretro natif & Émulateurs externes (RomM)
- **Moteur Libretro natif haute performance** : **JNA** sur Windows x86_64 (horloge WinMM 1 ms, XInput 4 joueurs 120 Hz, OpenGL hors-écran, rééchantillonneur audio 48 kHz DRC, LUT pixels 64K) et **LibretroDroid** sur Android/TV (**melonDS** par défaut sur NDS avec JIT ARM64, cœurs `arm64-v8a` embarqués).
- **Confort de jeu** : shaders par console (**Pixel net**, **CRT**, **LCD Portable**, **Lissé/CUT**), rewind asynchrone adaptatif (désactivé automatiquement sur consoles lourdes), **5 slots d'états visuels**, codes de triche **`.cht`**, support **Multi-Disques (`CD x/y`, `.m3u`, `.nsz`, `.xcz`)**, **RetroAchievements** (avec mode Hardcore) et suivi précis du **temps de jeu réel** synchronisé entre appareils.
- **Émulateurs externes & Cross-save PC ↔ Android** : filtrage strict des consoles hors Libretro (**Switch, 3DS, GameCube, Wii, Wii U, PS2, PS3, Vita**), détection **1-clic** (Windows & Android), **BIOS/Firmwares RomM automatiques** (avec dialogue interactif d'envoi direct en cas de fichier manquant), restauration/upload auto `.zip` à la fermeture sur PC, liaison **SAF** sur Android, sauvegardes de sécurité `.cineris_bak_*`, résolution de conflits cloud/local et détection **Update/DLC**.
- **Cache, File multi-ROM & Scanner RomM** : budget cache configurable (défaut **Illimité**), pré-téléchargement et file multi-jeux avec annulation instantanée, export ROM Android, **Scanner RomM complet** (fournisseurs, proxys, compteurs temps réel, arrêt serveur) et **Corriger l'association** avec aperçu des jaquettes et langues en français.

### 6. Bureau à distance & Stream PC 60+ fps
- **Client RDP interne (IronRDP WebAssembly + passerelle `RDCleanPath` Kotlin)** : connexion directe au Bureau à distance Windows (`3389`, NLA/CredSSP, H.264/32 bits, audio distant, FR/US, presse-papiers) avec `mstsc.exe` / Windows App en option secondaire.
- **Hub multi-hôtes** : préréglages **Moonlight-Web**, **Apollo / Sunshine**, **Apache Guacamole** et **Custom Web / noVNC**, sonde de disponibilité live, **Wake-on-LAN**, cible **60 / 120 / 144 / 240 fps**, préréglages qualité (`Rapide` / `Équilibré` / `Natif`), HUD discret repliable (PC), **mini-barre flottante** (Android) et **mode souris virtuelle au D-Pad** (TV).
- **Raccourcis & Multitâche** : `Alt+Tab`, `Win`, `Ctrl+Alt+Suppr`, bouton Muet, *Game Mode* clavier PC et maintien des mini-lecteurs vidéo/audio au premier plan.

### 7. Profils, Contrôle parental & Sécurité
- **Profils serveur natifs** : importation directe des profils **Plex Home** / **Jellyfin** avec historique, favoris, listes et comptes **Kavita** séparés, écran *« Qui regarde ? »*, code **PIN 4 chiffres** et restriction des bibliothèques visibles.
- **Contrôle parental (4 permissions par profil)** : *Mode lecture seule*, *Masquer le Bureau à distance*, *Masquer les jeux rétro*, et *Verrouiller les Paramètres par PIN*.
- **Sécurité au repos** : chiffrement automatique des tokens et mots de passe (**Win32 DPAPI** sur Windows, **Android Keystore AES-GCM 256 bits** sur Android), `allowBackup="false"` et masquage systématique des secrets dans les journaux (`SecretRedactor`).

### 8. Réseau local, Clonage, Cast & Télécommande TV / PC
- **Appairage & Clonage LAN** : découverte automatique UDP/LAN, **QR Code + PIN 6 chiffres** pour cloner une configuration entre PC, Mobile et TV sans saisir d'IP.
- **Cast LAN & Télécommande virtuelle** : *« Lire sur ma TV »* à l'instant exact et télécommande virtuelle complète (D-Pad, lecture, volume / HDMI-CEC, pistes, synchro A/V, clavier distant) accessible depuis PC et Mobile.
- **Navigation manette PC (Big Picture)** : pilotage intégral de l'interface Desktop à la manette activable dans les Paramètres.

### 9. Synchronisation Google Drive & Mode Hors-Ligne
- **Google Drive (`drive.appdata`)** : sauvegarde privée et automatique de vos configurations, univers, favoris, listes, préférences émulation et temps de jeu monotone (`maxOf`).
- **Hors-ligne complet** : téléchargement sélectif de films, saisons/épisodes, chapitres manga, livres audio et ROMs, avec option **Smart Offline** (suppression auto après lecture/visionnage) et file de resynchronisation différée au retour du réseau.

### 10. Acquisitions, Paramètres, Diagnostics & Mises à jour
- **Démarrage progressif** : démarrage en lecture seule avec détection réseau parallèle des services d'acquisition (**Radarr, Sonarr, ROMarr, Suwayomi, Chaptarr, Kapowarr, Bazarr**) ; chaque bouton/onglet apparaît automatiquement dès que le serveur répond.
- **File active & Recherche interactive** : suivi temps réel avec widget flottant, bouton *« Vider les échecs »*, **sélection manuelle des releases** et **Explorateur GraphQL** intégré.
- **Paramètres unifiés, Notifications & Diagnostics** : recherche instantanée dans les paramètres, **notifications système natives** (Windows Tray & Android), **Statistiques & Stockage**, **Diagnostics & latence serveurs**, **rapport de crash local anonymisé**, export/import JSON (PC) et **System Tray Windows**.
- **Mises à jour intégrées** : canal **Stable / Dev**, téléchargement et installation **1-clic** de l'installeur Windows (`.exe > .msi > .zip`), signature APK verrouillée et export dans `Téléchargements/Cineris/`.

---

## Architecture du projet

- **`:core`** — Modèles partagés, clients API pour les **13 services**, `DynamicAccentExtractor`, moteurs d'émulation/routage et de cross-save, découverte LAN/appairage, `SecretRedactor` et synchronisation Google Drive.
- **`:desktop`** — Application Windows Desktop (**Compose Multiplatform**, **FFmpeg/JavaCV**, **Libretro JNA** + XInput + WinMM, **KCEF / IronRDP**, chiffrement **DPAPI** et System Tray).
- **`:app`** — Application Android Mobile, Tablette et Android TV (**Jetpack Compose M3 & TV**, **Media3/ExoPlayer**, **LibretroDroid**, **Room/DataStore**, **Android Keystore AES-GCM**, optimisation **R8/ProGuard** et `compose_stability.conf`).

---

## Confidentialité

Cineris accède uniquement à votre adresse e-mail Google (`userinfo.email`) et au dossier caché d'application Google Drive (`drive.appdata`) afin de synchroniser vos propres données entre vos appareils. Aucune donnée n'est partagée avec des tiers.

Consultez la politique complète ici : **[Politique de confidentialité (`PRIVACY.md`)](PRIVACY.md)**
