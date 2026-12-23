<p align="center">
  <img src="cineris-banner.png" alt="Cineris" width="760"/>
</p>

# Cineris

**Cineris** *(anciennement UniStream)* est une application multimédia unifiée (**Windows Desktop**, **Android Mobile/Tablette** et **Android TV / Google TV**) qui regroupe vos **13 services** (**Plex**, **Jellyfin**, **Kavita**, **Komga**, **Audiobookshelf**, **RomM**, **ROMarr**, **Suwayomi**, **Radarr**, **Sonarr**, **Bazarr**, **Chaptarr** et **Kapowarr**) ainsi qu'un **Bureau à distance / Stream PC 60+ fps** intégré, dans une interface moderne synchronisée via **Google Drive**.

> **Dernière version (`v0.7.13`) :** [Releases GitHub](https://github.com/Naito12/Cineris/releases/latest)
>
> - **Windows (Installeur)** : [`Cineris-v0.7.13-Windows-Setup.exe`](https://github.com/Naito12/Cineris/releases/download/v0.7.13/Cineris-v0.7.13-Windows-Setup.exe)
> - **Windows (Portable)** : [`Cineris-v0.7.13-Portable.zip`](https://github.com/Naito12/Cineris/releases/download/v0.7.13/Cineris-v0.7.13-Portable.zip)
> - **Android Mobile, Tablette & Android TV** : [`Cineris-v0.7.13-Android.apk`](https://github.com/Naito12/Cineris/releases/download/v0.7.13/Cineris-v0.7.13-Android.apk)
>
> *Numérotation pré-1.0 (`0.x.x`) : les versions historiques ont été renommées de `v1.x.x` vers `v0.x.x` en attendant la v1.0 stable. L'installeur Windows porte la version MSI interne `1.7.13` afin d'assurer la mise à jour sur place transparente.*

---

## Versions & Plateformes (`v0.7.13`)

| Plateforme | Version | Technologie | Prérequis | Points forts |
| :--- | :---: | :--- | :--- | :--- |
| **Windows Desktop** | `0.7.13` | Kotlin • Compose Desktop (JVM 17) • FFmpeg/JavaCV • Libretro JNA • KCEF | Windows 10 / 11 (64 bits) | Fond adaptatif sur toutes les fiches, **émulateurs fluides** (WinMM 1 ms, XInput 120 Hz, DRC audio 48 kHz, rewind adaptatif), **Favoris glisser-déposer**, **PiP amélioré**, **IronRDP interne**, chiffrement **DPAPI**, mise à jour **1-clic** |
| **Android Mobile & Tablette** | `0.7.13` | Kotlin • Jetpack Compose M3 • Media3/ExoPlayer • LibretroDroid | Android 8.0+ (API 26+) | Fond adaptatif, **melonDS** par défaut sur NDS (JIT ARM64), cross-save **SAF**, **livres audio hors-ligne**, **mini-barre RDP**, chiffrement **Android Keystore AES-GCM**, APK allégé (`R8` / `arm64-v8a` & `armeabi-v7a`) |
| **Android TV / Google TV** | `0.7.13` | Kotlin • Compose for TV • Media3/ExoPlayer • LibretroDroid | Android TV 8.0+ (API 26+) | Fond adaptatif, navigation **D-Pad**, **melonDS** par défaut sur NDS, **BIOS RomM** interactifs, **télécommande LAN**, **mode souris virtuelle** en bureau distant, menus verticaux `⋮` unifiés |

---

## Nouveautés `v0.7.13`

### 1. Fond dynamique adaptatif sur toutes les fiches médias (PC, Android Mobile & Android TV)
- Extraction en temps réel d'une **palette de couleurs ambiantes** à partir des affiches et jaquettes (`DynamicAccentExtractor` + cache mémoire).
- Le fond de chaque fiche s'adapte subtilement au thème du média : **Films**, **Séries**, **Mangas**, **Univers**, **Jeux RomM**, **Livres audio** et **Acteurs**.

### 2. Fluidité & performances des émulateurs rétro (Nintendo DS & cœurs Libretro)
- **Windows Desktop** :
  - Horloge système **WinMM 1 ms** couplée à une boucle hybride (`sleep` + spin-wait) pour éliminer les micro-saccades.
  - Polling manettes **XInput** déporté sur un thread dédié (~**120 Hz** pour les ports connectés).
  - Conversion pixels accélérée par **tables LUT 64K** (`RGB565` / `0RGB1555`) et copie directe `XRGB8888`.
  - **Rééchantillonneur audio 48 kHz** linéaire non bloquant avec **contrôle dynamique de dérive (DRC ±0,5 %)**.
  - **Rewind asynchrone** sur thread démon avec cadence adaptative et auto-suspension sur les cœurs lourds (`NDS`, `N64`, `PS1`, `PSP`, `Dreamcast`, `Saturn`).
  - Options de performance par cœur (**DeSmuME 2015** JIT 4 cœurs, **melonDS** JIT multi-thread, **N64**, **PS1**, **GBA**, **PSP**, **Dreamcast**), `GET_INPUT_BITMASKS`, `GET_FASTFORWARDING`, lecture OpenGL hors verrou et surface vidéo isolée pour limiter les recompositions 60 Hz.
- **Android Mobile & Android TV** :
  - **melonDS** sélectionné par défaut sur **Nintendo DS** (JIT ARM64, rendu multi-thread et FreeBIOS ; le choix manuel d'un autre cœur reste prioritaire).
  - Désactivation automatique de la boucle rewind périodique sur les consoles lourdes (`NDS`, `N64`, `PS1`, `PSP`, `Dreamcast`, `Saturn`) pour des performances stables.

### 3. Sélecteur de jaquette d'univers multi-plateformes (PC & Android)
- Regroupement de **toutes les jaquettes disponibles** sur l'ensemble de vos plateformes connectées (**Plex**, **Jellyfin**, **Kavita**, **Komga**, **Suwayomi**) directement dans la fenêtre *Jaquette de l'univers* (en plus de l'import local et de l'URL personnalisée).
- Suppression du bouton redondant *« Modifier la jaquette »* dans la barre d'actions de l'univers.

### 4. Réorganisation des Favoris à la souris par glisser-déposer (PC)
- Remplacement des boutons `<` / `>` qui se chevauchaient par un **glisser-déposer fluide** directement sur le carrousel **Favoris** de l'accueil.
- Poignée dédiée avec numérotation `#1…#N`, curseur de déplacement, animation fluide (`animateItem()`) et défilement automatique aux bords.

### 5. Interface, Watchlist Plex & Menus affinés
- **Watchlist Plex dynamique à 2 états (PC)** : les menus contextuels et fiches détaillées affichent désormais *« Retirer de la Watchlist Plex »* (signet jaune plein) lorsque le film ou la série y figure déjà, sinon *« Ajouter à la Watchlist Plex »* (signet vide), avec correspondance fiable par identifiant, GUID ou titre + année.
- **Bandeau supérieur PC épuré** : suppression de la capsule de navigation centrale redondante pour une barre plus aérée et un champ de recherche toujours lisible.
- **Recherche PC** : icône **Watchlist Plex** jaune déplacée en bouton circulaire juste à côté du badge `Global`.
- **Bibliothèque Univers** : suppression du sous-titre sous l'en-tête *Univers* pour gagner de la hauteur utile.
- **Menus verticaux `⋮` (PC, Android Mobile & Android TV)** : inversion de l'ordre des actions pour placer **« Corriger l'association »** juste au-dessus de **« Modifier »** / **« Éditer »** (Films, Séries, Jeux RomM et Séries dans Univers).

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
