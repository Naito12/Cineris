<p align="center">
  <img src="cineris-banner.png" alt="Cineris" width="760"/>
</p>

# Cineris

**Cineris** *(anciennement UniStream)* est une application multimédia unifiée (**Windows Desktop**, **Android Mobile/Tablette** et **Android TV**) qui rassemble vos serveurs **Plex**, **Jellyfin**, **Kavita**, **Komga**, **Audiobookshelf**, **RomM**, **ROMarr**, **Suwayomi**, **Radarr**, **Sonarr**, **Bazarr**, **Chaptarr** et **Kapowarr** ainsi qu'un **Bureau à distance / Stream PC 60+ fps** intégré, au sein d'une interface moderne personnalisable, avec synchronisation automatique via **Google Drive**.

> **Dernière version stable (`v1.7.1`) :** [Releases GitHub](https://github.com/Naito12/Cineris/releases/latest)
>
> - **Windows (Installeur)** : [`Cineris-v1.7.1-Windows-Setup.exe`](https://github.com/Naito12/Cineris/releases/download/v1.7.1/Cineris-v1.7.1-Windows-Setup.exe)
> - **Windows (Portable)** : [`Cineris-v1.7.1-Portable.zip`](https://github.com/Naito12/Cineris/releases/download/v1.7.1/Cineris-v1.7.1-Portable.zip)
> - **Android Mobile, Tablette & Android TV** : [`Cineris-v1.7.1-Android.apk`](https://github.com/Naito12/Cineris/releases/download/v1.7.1/Cineris-v1.7.1-Android.apk)

---

## Versions & Plateformes (`v1.7.1`)

| Plateforme | Version | Technologie | Prérequis | Points forts |
| :--- | :---: | :--- | :--- | :--- |
| **Windows Desktop** | `1.7.1` | Kotlin • Compose Desktop (JVM 17) | Windows 10 / 11 (64 bits) | **BIOS / Firmware RomM auto + envoi direct**, émulateurs externes filtrés hors Libretro, **HUD discret RDP + optimisations 60 fps**, onglets **Suwayomi / ROMarr**, menu **Paramètres** regroupé |
| **Android Mobile & Tablette** | `1.7.1` | Kotlin • Jetpack Compose Material 3 | Android 8.0+ (API 26+) | **BIOS / Firmware RomM auto + import & envoi direct**, émulateurs externes filtrés hors Libretro, **mini-barre & HUD discret RDP**, onglets **Suwayomi / ROMarr / Radarr / Sonarr**, recherche **ROMarr** multi-consoles |
| **Android TV / Google TV** | `1.7.1` | Kotlin • Compose for TV | Android TV 8.0+ (API 26+) | **Dialogue BIOS manquant + envoi RomM**, émulateurs externes filtrés hors Libretro, **optimisations RDP**, onglets de gestion dédiés |

---

## Nouveautés & améliorations `v1.7.1`

- **BIOS & Firmware RomM automatiques + envoi direct (PC, Android Mobile & Android TV)** :
  - **Synchronisation & installation automatiques** des BIOS/firmwares/clés depuis RomM au lancement d'un émulateur externe : `prod.keys` / `title.keys` / firmware `.nca`/`.zip` pour **Sudachi, Eden, Citron, Suyu, Yuzu & Ryujinx**, `bios/` pour **PCSX2**, **Dolphin**, **Azahar / Lime3DS / Citra**, **Cemu** (`keys.txt`), **RPCS3** & **Vita3K** sur PC ; export automatique dans `Téléchargements/Cineris/BIOS/<console>/` sur Android.
  - **Invite interactive en cas de BIOS manquant** avant le lancement (cœurs **Libretro internes** *et* **émulateurs externes**) : affiche les fichiers attendus, permet de choisir un ou plusieurs fichiers locaux et de les **envoyer directement sur RomM** (`POST /api/firmware?platform_id=...`) pour les partager entre PC et Android.
  - **Carte dédiée « BIOS & Firmware RomM »** dans les paramètres Jeux (PC & Android) pour importer des BIOS/firmwares à tout moment.
- **Émulateurs externes strictement limités aux consoles hors Libretro (PC & Android)** :
  - Seules les consoles non prises en charge nativement par Libretro (**Switch, 3DS, GameCube, Wii, Wii U, PS2, PS3, Vita**) proposent des émulateurs externes, avec filtrage dynamique des modèles et profils selon la console sélectionnée.
- **Bureau à distance RDP — HUD discret & performances (PC & Android)** :
  - **PC Desktop** : barre discrète repliable au-dessus du lecteur KCEF, tampons proxy **256 Ko** et écriture WebSocket optimisée.
  - **Android Mobile** : mode plein écran immersif, pilule discrète toujours accessible et **réduction en mini-barre flottante**.
  - **Préréglages qualité** (`Rapide` 720p/16 bits, `Équilibré` 900p/16 bits, `Natif` 32 bits), disposition clavier **FR / US**, synchronisation presse-papiers et correction de dérive audio PCM.
- **Onglets de gestion dédiés & recherche ROMarr multi-consoles (PC & Android)** :
  - Gestion **Suwayomi** (mangas), **ROMarr** (jeux), **Radarr** (films) et **Sonarr** (séries) déplacées dans des onglets dédiés pour des fiches plus lisibles.
  - **Recherche globale ROMarr multi-consoles** avec puces de consoles triées intelligemment selon votre bibliothèque RomM et pagination (**Charger plus**).
- **Ergonomie PC & jaquettes Jeux** :
  - **Menu déroulant Paramètres** dans la barre supérieure PC regroupant **Paramètres**, **Calendrier** et **Téléchargements** (avec badge du nombre de téléchargements actifs).
  - Badge vert **« Téléchargé »** ancré à l'intérieur des jaquettes de jeux étroites (PC & Android).

---

## Nouveautés & améliorations `v1.7.0`

- **Lecteur RDP Windows interne (PC Desktop, Android Mobile & Android TV)** :
  - Client **IronRDP WebAssembly** embarqué avec passerelle locale **`RDCleanPath`** en Kotlin pur (`127.0.0.1`) — plus besoin d'application externe obligatoire pour le Bureau à distance Windows (port `3389`).
  - Authentification **NLA / CredSSP** (ou écran de connexion Windows), graphismes **H.264 / 32 bits**, **audio distant** (Web Audio API), redimensionnement dynamique et raccourcis **Ctrl+Alt+Suppr** / **Win**.
  - L'ouverture externe via **`mstsc.exe`** (PC) ou **Windows App** (Android / TV) reste disponible en bouton secondaire optionnel.
- **Gestion Suwayomi sur les pages de mangas (PC, Android Mobile & Android TV)** :
  - Carte complète **« Gestion Suwayomi »** sur le modèle de **Gestion Radarr** : badges source & statut, interrupteur de suivi (`inLibrary`), gestion des **catégories Suwayomi** (avec création), boutons **Gérer sur Suwayomi**, **Modifier**, **Scanner** (`fetchManga` + `fetchChapters`) et **Télécharger manquants (N)**.
  - Carte de repli **« Rechercher sur Suwayomi »** lorsqu'un manga n'est pas encore lié dans votre bibliothèque Suwayomi.
  - Les pages `AcquisitionDetail` et dialogues d'édition gèrent désormais aussi **Suwayomi** (bibliothèque & catégories).
- **Modification & suppression sur RomM depuis les fiches jeux (PC & Android)** :
  - Bouton circulaire **Modifier** en haut à droite des pages de jeux RomM : édition du titre, résumé et jaquette (`PUT /api/roms/{id}`), ainsi que suppression (`POST /api/roms/delete` avec repli `DELETE`).
- **Corrections & ergonomie ROMarr / PC** :
  - Correction du bouton **« Non surveillé sur ROMarr »** : prise en charge des **mises à jour / DLC** (`parts: ["update", "dlc"]`) pour les jeux déjà présents dans la bibliothèque sur plateformes à paquets (Switch, PS3/4/5, PSP, Vita, 3DS, Wii U, Xbox 360, PC), vérification de `"ok": false` sur HTTP 200, et masquage de l'interrupteur sur les ROMs rétro possédées.
  - Retrait du bouton redondant **`Page ROMarr`** / **`ROMarr`** dans la rangée d'actions principale des jeux (la carte dédiée **Gestion ROMarr** reste intacte).
  - Réorganisation des icônes en haut à droite sur PC : **Recherche → Bureau à distance → Actualiser → Calendrier → Téléchargements → Paramètres → Profil**.

---

## Nouveautés & améliorations `v1.6.9`

- **Parité complète ROMarr avec Radarr & Sonarr (PC, Android Mobile & Android TV)** :
  - **Suivi automatique** (`/api/v1/wanted/monitor` avec repli `/api/v1/wanted/add`), **affichage des versions** en bibliothèque et **actualisation serveur** (`RefreshLibrary`).
  - **Édition complète ROMarr** : changement de **plateforme**, **parties recherchées** (`Jeu de base`, `Mises à jour`, `DLC` sur Switch, PS3/4/5, PSP, Vita, 3DS, Wii U, X360, PC), **groupe de release préféré** (`+50 pts`) et **tags** (avec création).
  - **Calendrier des sorties « Jeux »** (`/api/v1/calendar`) et nouvelle section **`ROMarr — Jeux`** dans la recherche globale Android Mobile & Android TV.
- **Pages ROMarr dans les fiches de jeux RomM (PC, Android Mobile & Android TV)** :
  - Nouveau bouton direct **`Page ROMarr`** en 1 clic dans la barre d'actions principale + carte complète **« Gestion ROMarr »** (interrupteur de suivi, **Gérer**, **Modifier**, **Scanner**, **Recherche interactive** / **Rechercher**).
  - Correspondance serveur complète `findGame` (`/api/v1/game/detail` + `/api/v1/game?q=...` + Wanted) sans limite de 500 jeux.
- **Bureau à distance Windows natif (RDP)** :
  - Nouveau type de serveur **« Bureau à distance Windows (RDP) »** (port `3389`), sonde TCP `3389` en direct, **Wake-on-LAN** automatique, nom d'utilisateur optionnel et plein écran.
  - Lance **`mstsc.exe`** (via fichier `.rdp`) sur Windows et **Windows App (Microsoft Remote Desktop)** via `rdp://` sur Android Mobile & Android TV.

---

## Nouveautés & améliorations `v1.6.8`

- **Intégration ROMarr (`BlizzHacker/romarr`, API v1 — PC, Android Mobile & Android TV)** :
  - Configuration dédiée dans *Paramètres → Serveurs → ROMarr* (URL + clé API optionnelle), avec synchronisation **Google Drive** et **appairage TV**.
  - **Recherche & ajout guidé par plateforme** (IGDB + fallback `/api/v1/release`), **recherche interactive des releases** avec score et téléchargement (*grab*).
  - **File de téléchargement ROMarr** intégrée avec suivi en direct et **rafraîchissement automatique de RomM**.
- **Bureau à distance & Stream PC 60+ fps — Lecteur intégré (PC, Android Mobile & Android TV)** :
  - **Hub multi-hôtes** avec préréglages pour **Moonlight-Web**, **Moonlight Web Stream**, **Apollo / Sunshine**, **Apache Guacamole** et **Custom Web / noVNC**.
  - **Sonde de disponibilité** en direct (en ligne / veille), **Wake-on-LAN** (auto-réveil optionnel), option **certificat HTTPS auto-signé LAN** et cible FPS (`60 / 120 / 144 fps`).
  - **PC Desktop** : lecteur **KCEF Chromium** intégré avec `--enable-unsafe-webgpu` / WebRTC et transmission directe du clavier au PC distant en plein écran.
  - **Android Mobile & TV** : lecteur **WebView** accéléré matériellement avec permissions WebRTC, HUD auto-masqué et **mode souris virtuelle au D-Pad** sur TV.
- **Radarr & Sonarr — Déplacement de dossier racine (`moveFiles`)** :
  - Correction du déplacement automatique des fichiers via les endpoints `/api/v3/movie/editor` et `/api/v3/series/editor` avec frontière stricte des chemins (`G:\Film` vs `G:\Film Animation`).
  - **Suivi réel des commandes serveur** (`/api/v3/command`) avec remontée explicite des erreurs, aperçu *De / Vers* avant validation et **rafraîchissement automatique Plex / Jellyfin**.
- **Accueil (PC, Android Mobile & Android TV)** :
  - Remplacement du bouton **« Ma Liste »** par **« Épingler »** sur la bannière principale d'accueil.

---

## Nouveautés & améliorations `v1.6.7`

- **Cache ROMs individuel, pré-téléchargement & conservation aux mises à jour (PC, Android Mobile & Android TV)** :
  - Correction de la purge automatique au démarrage après mise à jour : budget du cache ROM réglé par défaut sur **Illimité** (`romCacheMaxMb = 0`, auto-purge désactivée) avec paliers étendus (`Illimité / 4 / 8 / 16 / 32 / 64 Go`), détection directe sur disque et nettoyage automatique des fichiers `.tmp` orphelins.
  - **Annulation instantanée** des téléchargements de ROM (fermeture réseau immédiate, écriture interrompable et suppression du `.tmp`).
  - Boutons **Télécharger** (pré-téléchargement sans lancer) et **Supprimer (taille)** sur les fiches de jeux, filtre rapide **Téléchargés (N)** dans la bibliothèque Jeux, et liste détaillée des ROMs en cache triée par taille avec suppression unitaire (sans toucher aux sauvegardes) dans *Paramètres → Stockage*.
- **Switch / Sudachi sur PC (`prod.keys`)** :
  - Vérification automatique du dossier des clés Sudachi (`user\keys` en mode portable ou `%APPDATA%\sudachi\keys`), récupération automatique de `prod.keys` / `title.keys` depuis les firmwares Switch de RomM s'ils sont disponibles, ou avertissement explicite avant le lancement.
- **Scanner RomM (PC, Android Mobile & Android TV)** :
  - Correction de l'affichage de la fenêtre Desktop : boutons **Scanner** et **Actualiser le catalogue** épinglés en bas du panneau gauche (toujours accessibles même sur petit écran).
  - **Annulation réelle côté serveur** (`DELETE /api/tasks/{id}` avec fallback `POST /api/tasks/{id}/cancel`) et **mémorisation des derniers paramètres** du scanner entre deux redémarrages.
- **Actualisation serveur avec résumé des ajouts (PC & Android)** :
  - Le bouton *Actualiser* attend la fin du rechargement des catalogues et affiche le bilan précis des nouveaux médias détectés (ex. `+2 films, +1 jeu, +1 manga`).
- **Mangas & Hors-ligne (PC & Android)** :
  - Nouvelle option **« Supprimer le hors-ligne après lecture »** dans les paramètres du lecteur Manga (purge automatique des chapitres téléchargés dès qu'ils sont marqués comme lus).
  - Bouton en un clic **« Télécharger nouveaux (N) »** / **« Nouveaux (N) »** sur les fiches mangas lorsque des chapitres Suwayomi non téléchargés sont disponibles.

---

## Nouveautés & améliorations `v1.6.6`

- **Scanner RomM complet (PC, Android Mobile & Android TV)** :
  - Nouveau sous-menu **Scanner** juste à côté d'*Actualiser* sur la page **Jeux** avec tous les paramètres du scanner officiel **RomM** : **Plateformes** (multi-sélection), **Fournisseurs Général** (`IGDB`, `ScreenScraper`, `MobyGames`, `SteamGridDB`, `LaunchBox`, `TheGamesDB`, `Flashpoint`, `Gamelist`, `Libretro`) et **Spécifique** (`RetroAchievements`, `HowLongToBeat`), **Proxys** (`# Hasheous`, `Playmatch`, `LaunchBox distant`), **Type d'analyse** (`Scan rapide`, `Scan complet`, `Nouvelles plateformes`, `Non identifiés`, `Mise à jour`, `Hachages`).
  - **Suivi en direct** (statut, badges `plateformes` / `jeux`, barre de progression, journal des ROMs scannées) compatible **REST** (`POST /api/tasks/scan` + polling), **Socket.IO** (`/ws/socket.io/`) et repli legacy, avec détection des sources actives via `GET /api/config`.
- **Bouton « Actualiser » serveur sur toutes les bibliothèques (PC, Mobile & TV)** :
  - Déclenche un **scan serveur ciblé** selon la page active (**Plex + Jellyfin** pour Films/Séries, **Kavita + Komga + Suwayomi** pour Mangas, les quatre pour Univers, **Audiobookshelf** pour Livres audio, **RomM** pour Jeux rétro), recharge automatiquement le catalogue et affiche un spinner + notification récapitulative.
- **Refonte complète de la page Paramètres (PC, Mobile & TV)** :
  - **Accents sémantiques** par section, **bandeau de synthèse rapide** (Profil, Drive, serveurs), **recherche directe** dans tous les paramètres avec saut automatique vers la carte correspondante.
  - **Filtres par catégorie** dans *Serveurs* (`Tous`, `Médias & Jeux`, `Acquisitions`, `Connectés`) avec pastilles d'état cliquables.
  - **Jauge multi-segments de stockage**, fusion de la gestion hors-ligne, **Sauvegarde locale JSON (export/import) & Diagnostic sanitisé** (PC).
  - Options émulation & manga ajoutées (*Sauvegarde auto SRAM*, *disposition NDS*, *masquage auto HUD*, *Temps de jeu réel (RomM)* avec réinitialisation, *filtre couleur manga*, *espace mini-lecteur*).
- **Univers & Cartes Jeux** :
  - Fenêtre **« Gérer l'univers »** enrichie : affichage de l'**univers actuel** (avec détachement rapide) et **barre de recherche** parmi les univers existants.
  - Remplacement global des mentions **« saga »** par **« univers »** dans toute l'application.
  - Cartes Jeux dans *Reprendre la lecture* : libellés mis à jour en **« Reprendre »** et **« Nouvelle partie »**.

---

## Nouveautés & améliorations `v1.6.5`

- **Temps de jeu réel sur les jeux (PC, Android Mobile & Android TV)** :
  - **Suivi précis du temps actif** (hors pause, minimisation, arrière-plan et menus/dialogues ouverts) sur le lecteur **Libretro natif**, le lecteur **WebView / EmulatorJS** et les **émulateurs externes** (suivi du processus sous Windows et retour au premier plan sous Android).
  - **Affichage partout** : pastille **`Joué Xh Ym`** et sous-titre **`Console • Xh Ym`** dans *Reprendre la lecture* (PC, Mobile & TV, supprimant la répétition du nom de console), badge **`Temps de jeu : Xh Ym`** + ligne dédiée sur la fiche jeu, et temps de jeu affiché sur les cartes de la bibliothèque de jeux.
  - **Persistance & synchronisation** : sauvegarde locale par jeu, fusion automatique avec les éventuels champs `playtime` / `play_time` / `time_played` de **RomM**, et synchronisation **Google Drive** monotone (`maxOf`) sans déclencher de sync intempestive (enregistrement toutes les 5 min, à la pause et à la fermeture).
- **Mangas — Marquage « Lu » en lecture continue & ergonomie** :
  - **Correction du blocage à `N-1 / N` pages** lors de l'enchaînement de plusieurs chapitres d'affilée (PC & Android) : suivi de fin de chapitre corrigé en mode **Webtoon**, sauvegarde de la dernière page du spread en **Double-Page**, enregistrement immédiat à la fermeture (flush `DisposableEffect`) et validation séquentielle garantie du chapitre sortant (`N / N`) avant d'enregistrer le chapitre suivant.
  - **Correction de l'endpoint Kavita** `/api/Reader/continue-point` (avec repli sur le détail de la série et nettoyage de la valeur sentinelle `-100000`) pour afficher de façon fiable le **numéro du chapitre en cours** (`Ch. X` / `Chapitre X • p. Y/Z`) dans *Reprendre la lecture*.
  - **Barre d'actions des fiches Manga alignée sur Films & Séries** (PC & Android) : seuls *Cast* et *Éditer* restent visibles en haut à droite, avec **Gérer la saga** et **Supprimer** regroupés dans la fenêtre *Éditer*.
  - **Lignes de chapitres PC épurées** : *Téléchargement hors-ligne* et *Cacher ce chapitre de la liste* déplacés dans le menu `⋮` avec indicateur discret `• Hors-ligne` ; bouton *Sélectionner* remplacé par une **case à cocher compacte** à droite de *Croissant / Décroissant*.
- **Finitions Films, Univers & Jeux** :
  - **Bouton « Hors-ligne » redessiné** (PC & Android) : pilule verre/émeraude avec icône circulaire, jauge de progression intégrée, taille du fichier et retour visuel rouge au survol pour supprimer.
  - **Badge « Épinglé » des jeux harmonisé** sur celui des films, séries et mangas (pastille circulaire sombre + épingle dorée).
  - **Suppression de l'onglet redondant « Chronologie »** sur les fiches Univers / Sagas (PC & Android) en conservant le filtre `Tri : Chrono`.

---

## Nouveautés & améliorations `v1.6.4`

- **Suwayomi & Mangas (PC, Android Mobile & Android TV)** :
  - **Bandeau « NOUVEAU CHAPITRE »** affiché en bas des jaquettes des mangas et des univers lorsqu'un manga **entièrement lu** (`isWatched`) dispose de nouveaux chapitres sortis sur **Suwayomi** non encore téléchargés — actif **même en mode jaquettes Kavita**, avec rafraîchissement automatique après maintenance ou fin de téléchargement.
  - **Numéro du chapitre en cours dans « Reprendre la lecture »** (`Ch. XXX`, `Sp. X`, ou titre du tome) affiché à la place du nombre de pages restantes, chargé de façon asynchrone et non bloquante depuis Kavita/Komga avec conservation de la barre de progression de la série.
- **Jeux Rétro & RomM (PC, Android Mobile & Android TV)** :
  - **Barre de progression de téléchargement de ROM** avec bouton **Annuler** sur la fiche jeu + **badge vert « Téléchargé »** sur les pochettes et cartes dès que la ROM est présente en cache local.
  - **Bandeau d'accueil « Jeux Rétro » trié par derniers ajouts** par défaut (`addedAtEpochSec`, puis `id`).
  - **Durcissement Switch / Sudachi sur Android** : `CinerisFileProvider` en lecture seule pour `/retro_roms/`, purge du cache mémoire avant lancement externe, plafond du cache ROM étendu à **32 Go** (paliers **8 Go / 16 Go**) et bouton **« Exporter ROM »** vers `Téléchargements/Cineris/ROMs/`.
- **Univers, Sagas & Fiches Médias** :
  - **Mode épinglage rapide** : accéder à *Sagas & Univers* depuis **« Vos Univers Épinglés »** ouvre directement la grille en mode sélection (clic/validation D-Pad pour épingler/retirer immédiatement, mise en évidence dorée, filtre *Épinglés* sur PC et bouton **Terminer**).
  - **Organisation des sagas PC améliorée** : croix rouge de retrait dans l'onglet *Chronologie*, bouton **+ Ajouter un titre** déplacé à côté d'**Organiser** et **nom de saga modifiable en ligne**.
  - **Fiches Films, Séries & Mangas épurées** (PC & Android) : icône **Watchlist** déplacée en haut à droite de la jaquette, **Gérer la saga** et **Supprimer** regroupés dans **Éditer**, et bouton **Lire sur ma TV** en icône compacte à côté d'*Éditer*.
- **Navigation, Barre supérieure & Ergonomie** :
  - **Onglet « Univers & Jeux » dynamique** sur PC, Android Mobile & Android TV lorsque **RomM** est configuré.
  - **Barre supérieure PC réorganisée** (`Actualiser → Recherche → Calendrier → Téléchargements → Paramètres → Profil`), avec la **télécommande TV virtuelle** et l'aide **raccourcis clavier (F1)** déplacées dans les Paramètres.
  - **Page Téléchargements PC** filtrée automatiquement aux services configurés.
  - **Flèche « remonter en haut » anti-chevauchement** : décalage automatique et animé sur PC (`LocalDesktopScrollToTopAvoidance`) et Android mobile pour ne plus être masquée par le mini-lecteur / PiP.

---

## Nouveautés & améliorations `v1.6.3`

- **Parité complète PC Desktop / Android Mobile / Android TV** :
  - **Paramètres Material 3 en accordéons** sur Windows Desktop, Android Mobile & Android TV : cartes dépliables avec chevron animé, **barre de recherche**, boutons **« Tout déplier / Tout replier »**, compteur **`/12 actifs`** avec les 12 badges de statut et boutons **« Déconnecter »** sur tous les serveurs.
  - **Télécommande TV virtuelle sur Windows Desktop** : bouton dédié dans la barre supérieure pour contrôler vos Android TV / PC sur le réseau local (D-Pad, Retour/Accueil/Stop, lecture, volume/muet, sous-titres).
  - **Android TV enrichi** : mode **« Réorganiser »** (`◄` / `►`) sur le bandeau des univers & jeux épinglés, filtres **Genre**, **4K UHD** et bouton **« Surprends-moi »** dans les bibliothèques TV, champ de recherche dans le mode hors-ligne.
  - **RomM & Livres audio** : épinglage rapide sur les cartes RomM, **tri (`A→Z`, `Z→A`, `Année`, `Note`) + filtre par genre** et horodatage des sauvegardes ; filtres **Statut / Tri / Genre** sur la bibliothèque de livres audio.
  - **Profils & Cache** : restriction des bibliothèques visibles (**Plex**, **Jellyfin**, **Kavita** et **Komga**) par profil sur PC & Android ; gestion des **budgets cache images & ROMs/Libretro** + purge des ROMs, bouton **« Scanner Plex & Kavita »**, aperçu des **notes de version GitHub**, bannière de thème profil actif, vitesses vidéo `0.5x`/`1.75x`, langue **Espagnol (`es`/`spa`)**, options double-page manga et **réinitialisation de l'interface par défaut**.
- **Radarr, Sonarr & Acquisitions avancées** :
  - **Matching multi-critères amélioré** (identifiants externes **TMDB / TVDB / IMDB**, chemins disque + repli nom de dossier inter-OS, titres originaux & alternatifs / traductions).
  - **Gestion inline** dans les fiches Film / Série / Univers sur PC, Android & Android TV : switch de surveillance, métadonnées qualité/profil/taille, boutons **Modifier**, **Scanner** et carte fallback **« Rechercher sur Radarr / Sonarr »**.
  - **Suivi temps réel des téléchargements** (polling live, bannière active, barres de progression, annulation et état optimiste) sur **Suwayomi**, **Sonarr** et **Kapowarr** avec suppression individuelle des fichiers téléchargés.
  - **Sonarr sur PC** : regroupement par **saisons dépliables** avec progression et **téléchargement par lot** ; case d'exclusion d'import à la suppression et bouton 1-clic **« Ajouter & Recherche interactive »** ; horizon **`+60 jours`** dans le calendrier et **« Supprimer toute la série »** pour les mangas hors-ligne.
- **Interface, Recherche globale & Cohérence visuelle** :
  - **Jaquettes de jeux RomM unifiées au format 2:3** sur toutes les plateformes (les pochettes portrait remplissent le cadre, les formats carrés/paysage restent non rognés sur fond atmosphérique).
  - **Affiches non-cliquables** sur toutes les fiches médias (Films, Séries, Mangas, Univers) et bouton **« Voir l'univers »** harmonisé (suppression du doublon sur `TvMovieDetailScreen`).
  - **Recherche globale épurée** : masquage automatique des services non configurés (dont watchlists / Discover Plex si Plex n'est pas connecté), filtre `Mangas` étendu à Chaptarr/Kapowarr, résultats **Plex Discover** unifiés avec fiche détaillée (tagline, durée) et boutons **« Gérer / Acquérir sur Radarr/Sonarr »**.

---

## Nouveautés & améliorations `v1.6.2`

- **Lecteur rétro natif Libretro haute performance (PC, Android Mobile & Android TV)** :
  - Remplacement du lecteur WebView par un moteur **Libretro natif** (**JNA** sur Windows x86_64 avec téléchargement auto des cœurs + rendu matériel OpenGL hors-écran et repli logiciel Angrylion sur N64 ; **LibretroDroid** sur Android avec 10 cœurs `arm64-v8a` embarqués dont **N64** `Mupen64Plus-Next` / `ParaLLEl N64`).
  - **Confort & rendu visuel** : **Shaders vidéo persistés par console** (**Défaut**, **Pixel net**, **CRT**, **LCD Portable**, **Lissé / CUT**), **rembobinage (Rewind)** par buffer circulaire compressé sur PC & Android/TV, **auto-sauvegarde SRAM périodique**, **5 slots d'états instantanés visuels avec aperçus**, import de codes de triche **`.cht`**, accès rapide à la **résolution interne 3D** et aux **options du cœur**, disposition d'écrans **NDS** mémorisée, support **Multi-Disques (`CD x/y`)** sur PC, Android & Android TV (avec `.nsz`, `.xcz` Switch et `.m3u` PS1), et **masquage automatique de la barre & du curseur** (3 s sur PC).
  - **Manettes, clavier & RetroAchievements** : support **4 joueurs XInput** sur PC, remapping clavier par console / global et remapping manette, ainsi que **RetroAchievements** en temps réel avec toasts de déblocage et mode **Hardcore**.
- **Routage hybride vers émulateurs externes & Synchronisation Drive** :
  - Profils configurables par console et par jeu (Android : détection automatique et **sélecteur « Rechercher une app installée »** avec recherche par nom/package pour **Sudachi**, **Eden / Eden Legacy**, **Ryujinx**, **Dolphin**, **Cemu**, **Flycast**, **M64Plus FZ / Pro**, **NetherSX2**… ; Windows : profils `.exe` + CLI), avec synchronisation complète des réglages rétro via **Google Drive**.
- **Suwayomi & Jaquettes Manga au choix** :
  - Rafraîchissement automatique des chapitres téléchargeables à l'ouverture des fiches mangas + **mise à jour automatique des extensions et de la bibliothèque Suwayomi** (silencieuse toutes les 6 h et bouton en 1 clic dans les Paramètres).
  - **Choix de la source des jaquettes manga** (**Kavita / Komga** ou **Suwayomi** avec repli automatique), appliqué sur tout le catalogue, les bannières Univers et les fiches séries, et synchronisé via **Google Drive** & appairage LAN TV.
- **Accueil, Recherche, Lecteur Vidéo & Cache optimisé** :
  - Correctif lecture vidéo Windows (**FFmpegFrameGrabber** / JavaCPP + préchargement au démarrage), intégration des jeux RomM dans la **Recherche globale** avec **filtres par console**, **dock segmenté `[ Sagas & Univers | Jeux ]`** unifié sur PC, Android Mobile et Android TV, tri par **récents** sur *Jeux Rétro*, focus **D-Pad TV** renforcé et plafonds de cache optimisés.

---

## Correctifs & améliorations `v1.6.1`

- **RomM multi-appareils & rafraîchissement JWT automatique** : renouvellement automatique des jetons JWT expirés / 401 sur RomM (plus de redirection vers `/login`), chargement fiable des sauvegardes et états entre appareils, lancement accéléré des jeux et avance rapide `x1`→`x10` corrigée sur **Nintendo DS (NDS)** et autres émulateurs.
- **Univers & Jeux Épinglés réorganisables** : choisissez librement l'ordre exact de vos univers et jeux épinglés directement depuis l'accueil (**Réorganiser**) et dans les **Paramètres** (Windows Desktop, Android Mobile & Android TV).
- **Correction de fuite RAM sur Windows Desktop** : recyclage sécurisé des bitmaps vidéo Skia et limitation mémoire des miniatures pour stabiliser l'empreinte RAM lors de lectures prolongées.
- **Audit complet Core, Desktop & Android/TV** : sécurisation renforcée de l'appairage LAN (PIN sur `/api/pair`), gestion LIFO du bouton Retour sur Android/TV avec lecteurs plein écran, fermeture propre WebView/KCEF avec synchronisation de sauvegarde (`SAVE_ROMM`), correction gzip/cookies `shouldInterceptRequest`, synchro Google Drive complétée et filtrage/tri harmonisés.

---

## Nouveautés majeures depuis la `v1.4`

- **Nouveaux serveurs pris en charge** : **Komga** (BD / comics / mangas), **Audiobookshelf** (livres audio & podcasts avec lecteur dédié), **RomM** (jeux rétro & émulation EmulatorJS intégrée), **Bazarr** (sous-titres manquants & recherche), **Chaptarr** (livres/ebooks) et **Kapowarr** (comics).
- **Jeux rétro & multitâche PiP (`RomM`)** : bibliothèque avec icônes consoles SVG, jaquettes aux proportions d'origine, cache disque instantané, épinglage sur l'accueil, rangée configurable **Jeux Rétro**, barre unique de lecture, avance rapide **`x1`→`x10`**, sauvegarde cloud RomM, vidéo en **PiP flottant** au-dessus du jeu avec **décalage automatique dans les marges noires** et mini-lecteur jeu 4 coins.
- **Découverte & Interface intelligente** : **Thème dynamique adaptatif** extrait des affiches, **Chronologie de saga intelligente**, **Fiches Acteurs & Filmographie**, **Watchlist Plex**, édition directe des métadonnées & jaquettes serveur, **Calendrier des sorties**, **« Surprends-moi »** (*Surprise Me*), **« Similaires dans votre bibliothèque »** et chargement propre des bibliothèques au démarrage.
- **Lecteurs enrichis** : réglages **colorimétriques image** en direct (luminosité, contraste, saturation), **Cinémascope 21:9**, **synchro audio & sous-titres ±50 ms / ±250 ms**, **mémorisation des pistes par série**, **filtres image manga** (Contraste élevé, Noir & Blanc, OLED Inversé) et **estimation intelligente du rythme de lecture** (*MangaReadingPaceTracker*).
- **Acquisition avancée & GraphQL** : recherche **interactive des releases** (*qualité, taille, indexeur, seeders*), onglets **Recherchés / Sous-titres Bazarr** et **Explorateur GraphQL** intégré avec requêtes sauvegardées.
- **Système, Télécommande & Mises à jour** : **Télécommande virtuelle TV / PC** repensée avec **pavé D-Pad**, contrôle **volume global / HDMI-CEC** & statut en direct, **Diagnostics & latence serveurs**, **Statistiques d'activité**, **System Tray Windows**, canal **Stable vs Dev**, priorisation `.exe > .msi > .zip` et APK Android à signature verrouillée + export `Téléchargements/Cineris/`.

---

## Services pris en charge

| Service | Rôle dans Cineris | Plateformes |
| :--- | :--- | :--- |
| **Plex** | Streaming vidéo (films, séries, animes), reprise de lecture, marqueurs Intro/Générique, aperçus BIF, **Watchlist Plex**, édition métadonnées/affiches, profils **Plex Home** & PIN | Windows, Android Mobile, Android TV |
| **Jellyfin** | Streaming vidéo seul ou fusionné avec Plex, reprise de lecture, pistes audio/sous-titres, édition serveur, profils serveur multi-utilisateurs | Windows, Android Mobile, Android TV |
| **Kavita** | Bibliothèque **Livres & Mangas**, tomes/chapitres avec jaquettes, progression par utilisateur, compte dédié synchronisé par profil | Windows, Android Mobile, Android TV |
| **Komga** | Bibliothèque comics, BD et mangas (seule ou fusionnée avec Kavita) avec suivi de lecture, séries et tomes | Windows, Android Mobile, Android TV |
| **Audiobookshelf** | Bibliothèque et lecteur interne complet de **Livres audio** avec chapitres, vitesse, reprise, minuterie et progression synchronisée | Windows, Android Mobile, Android TV |
| **RomM** | Bibliothèque **Jeux rétro** (cache disque instantané, consoles SVG, fiches détaillées, saves/états cloud) et **lecteur de jeux unifié** (EmulatorJS, avance rapide `x1`→`x10`, PiP vidéo simultané) | Windows, Android Mobile, Android TV |
| **Suwayomi** | Recherche, ajout à la bibliothèque et téléchargement de chapitres mangas (**API GraphQL** + **Explorateur GraphQL** intégré) | Windows, Android Mobile, Android TV |
| **Radarr / Sonarr / Bazarr / Chaptarr / Kapowarr** | Recherche unifiée et **recherche interactive des releases**, gestion des téléchargements et **gestion/téléchargement des sous-titres manquants (Bazarr)** | Windows, Android Mobile, Android TV |
| **Google Drive** | Sauvegarde et synchronisation automatique multi-appareils des serveurs, univers et préférences (`drive.appdata`) | Windows, Android Mobile, Android TV |

---

## Fonctionnalités & Options détaillées

### 1. Catalogue, Univers & Découverte
- **Univers & Sagas unifiés + Chronologie de saga** : regroupement automatique par franchise/collection (et création/organisation manuelle) réunissant sur une même page films, séries, saisons, épisodes (**Plex** / **Jellyfin**) et mangas (**Kavita** / **Komga**), avec **tri chronologique intelligent** (*SagaChronologyEngine*).
- **Fiches Acteurs & Filmographie** : cliquez sur un acteur ou réalisateur depuis une fiche film/série pour afficher sa **filmographie disponible** dans toute votre bibliothèque.
- **Thème dynamique adaptatif** : extraction en temps réel de la **couleur d'accent dominante** de l'affiche sur les fiches médias et univers pour sublimer l'interface.
- **Watchlist Plex & Édition serveur** : consultation, ajout et retrait de votre **Watchlist Plex**, ainsi que **modification directe des titres, résumés et affiches/jaquettes** sur vos serveurs Plex et Jellyfin depuis Cineris.
- **Ajouts récents intelligents** : regroupement automatique des ajouts d'une saison complète en une seule carte saison affichant directement la **jaquette dédiée de la saison** (Plex et Jellyfin).
- **Pages médias & mangas enrichies** : carrousel **Tomes / Volumes**, liste verticale des chapitres avec jaquettes et suivi d'avancement, épinglage d'univers et de **jeux rétro** dans **Vos Univers Épinglés**, masquage d'éléments (*Continuer à regarder* ou chapitres).
- **Affichage instantané par cache & démarrage fluide** : mise en cache disque complète du catalogue (vidéos, mangas et **catalogue RomM**), rafraîchissement parallèle silencieux en arrière-plan et message de chargement dédié tant que les serveurs répondent.
- **Calendrier, Recherche globale & Découverte avancée** : calendrier des prochaines sorties, recherche multi-champs (`LibraryFilterEngine`), **6 modes de tri** (incl. *Durée croissante*), filtre rapide **`4K`**, bouton **« Surprends-moi »** (*Surprise Me* aléatoire filtré) et carrousels **« Similaires dans votre bibliothèque »** (`MediaRecommendationEngine`).

### 2. Lecteur Vidéo (Plex & Jellyfin)
- **Lecture directe & Transcodage HLS** : bascule rapide **`Auto ON / Auto OFF`** dans la barre de lecture, avec repli automatique en transcodage uniquement lorsqu'un codec n'est pas supporté en lecture directe, et sélection manuelle de la qualité (Originale, 1080p, 720p, 480p, 360p).
- **Enchaînement automatique multi-saisons sans coupure** : file complète sur toutes les saisons, basculement fluide en fin d'épisode, carte d'avertissement **« Épisode suivant »** avec décompte **60 fps** et option **`Épisode suivant auto`**.
- **Passage automatique & marqueurs visuels** : détection et saut manuel ou automatique de l'**Intro** et du **Générique de fin**, avec **4 couleurs distinctes sur la barre de lecture** (**Intro**, **Opening**, **Ending** et **Preview**) sur PC Desktop, Android Mobile et Android TV.
- **Audio, Sous-titres & Mémorisation par série** : boutons **Audio** et **Sous-titres** dédiés, **mémorisation automatique des pistes préférées par série**, **synchronisation en direct audio et sous-titres (±50 ms / ±250 ms)**, support **SRT / ASS / SSA / VTT** et **bitmap (PGS, VobSub/DVD)** sur Windows Desktop, personnalisation de la taille et du style.
- **Image, Contrôles & Ergonomie** :
  - **Réglages d'image vidéo en direct** (*luminosité, contraste, saturation*), mode **Cinémascope 21:9** (*Ultrawide*), **aperçu miniature 16:9**, heure de fin calculée en direct, tiroirs **Chapitres** et **Épisodes**, vitesse de lecture, **amplification dialogue audio** (`LoudnessEnhancer` / gain Desktop), **minuterie de veille**, **Stats for Nerds** et **capture d'écran PNG 1-clic** (`~/Pictures/Cineris/`) sur Windows Desktop.
  - Gestes tactiles (double-tap, balayage vertical **Luminosité** / **Volume**, **appui long `2.0x`**) et verrouillage d'écran sur Android Mobile ; fermeture directe avec la touche/geste **Retour**.
- **Mini-lecteur & PiP harmonisés** : mini-lecteur flottant interne déplaçable dans les **4 coins**, **PiP externe** Android/TV, fenêtre détachée **Toujours au premier plan** sur Windows Desktop, et ouverture coordonnée avec le lecteur de jeux & le lecteur mangas.

### 3. Lecteur Livres & Mangas (Kavita & Komga)
- **Sources multiples** : compatibilité complète **Kavita** et **Komga** (seuls ou fusionnés).
- **4 modes de lecture** : **Manga (D→G)**, **Classique (G→D)**, **Webtoon (défilement vertical)** et **Double Page** (avec réglage de décalage de couverture et sens de double page).
- **Confort visuel & Rythme de lecture** : ajustement d'image, zoom fluide (**double-clic** sur PC Desktop), luminosité douce, filtre nuit, 4 **filtres de rendu de page** (**Normal**, **Contraste élevé**, **Noir & Blanc**, **OLED Inversé**), 3 fonds (**Noir OLED**, **Gris sombre**, **Sépia**), option **pleine largeur** avec mini-lecteur vidéo et **suivi intelligent du rythme de lecture** estimant le temps restant du chapitre.
- **Navigation visuelle & Contrôles** : **Grille visuelle des pages** interactive (PC, Mobile & Android TV), bouton *Chapitre suivant*, préchargement des planches, navigation par touches **Volume** / clavier / télécommande, et marquage en lot (**Lu / Non lu**).

### 4. Livres audio (Audiobookshelf)
- **Bibliothèque dédiée** : parcours complet de vos livres audio et podcasts Audiobookshelf avec filtrage par bibliothèque, jaquettes, auteurs, narrateurs et progression.
- **Lecteur audio complet** : lecture continue sur **Windows Desktop**, **Android Mobile** et **Android TV** avec liste des chapitres, sauts rapides (-15s / +30s), réglage de vitesse, **minuterie de veille** (durée ou fin de chapitre), reprise exacte et synchronisation en temps réel avec le serveur.
- **Mini-lecteur persistant** : barre de contrôle discrète en bas d'écran pour continuer votre écoute tout en naviguant dans l'application, pilotable aussi via la télécommande virtuelle.

### 5. Jeux rétro & Lecteur interne unifié (RomM)
- **Bibliothèque RomM instantanée** : mise en cache disque complète du catalogue (consoles + ROMs + jeux épinglés) avec synchro parallèle en arrière-plan, pagination intégrale au-delà de 500 ROMs, masquage configurable des consoles vides, **vraies icônes vectorielles SVG** et **jaquettes respectant la forme originale des boîtiers** dans des cartes alignées à hauteur fixe.
- **Épinglage & Accueil personnalisable** : épinglez vos jeux favoris directement dans **Vos Univers Épinglés** sur l'accueil et activez/réordonnez la rangée **Jeux Rétro** depuis *Paramètres → Apparence*.
- **Fiche jeu complète** : fond fanart, développeur, éditeur, franchise, genres, modes, durée **HowLongToBeat**, empreintes **CRC32/MD5/SHA1**, liens sources (**IGDB, ScreenScraper, RetroAchievements, SteamGridDB, MobyGames**), bloc **Sauvegardes & États sur RomM** en priorité et galerie **Captures & Médias** avec **agrandissement plein écran (lightbox)**.
- **Lecteur interne unifié & Multitâche PiP (EmulatorJS)** :
  - Barre de contrôle supérieure unifiée (Pause, Redémarrer, Sauvegarder/Charger état, Envoyer sauvegarde vers RomM, Commandes/Manette, Cheats, Cache, Paramètres EmulatorJS), suppression des popups *"Leave site?"* à la fermeture et avance rapide **`x1` / `x2` / `x3` / `x5` / `x10`** réinitialisée proprement à chaque lancement.
  - **Regarder & Jouer en simultané** : le lecteur vidéo s'affiche en **PiP flottant** au-dessus du jeu plein écran, l'image du jeu se **décale automatiquement dans les marges noires** à l'opposé du PiP pour ne jamais être masquée, et le mini-lecteur jeu réduit peut être déplacé dans les **4 coins** avec évitement automatique du PiP vidéo.
  - Persistance WebView/Chromium sans écran blanc lors des réductions et reprises.

### 6. Profils serveur natifs & Sécurité
- **Importation obligatoire des profils serveur** : dès la première connexion à **Plex** ou **Jellyfin**, importation directe des profils serveur existants (sans profil local artificiel) et sélection si plusieurs profils sont présents.
- **Isolation complète par utilisateur** : historique, *Continuer à regarder*, statuts vus, avancement manga et jeux épinglés séparés par profil ; demande du mot de passe au premier basculement sur un profil **Jellyfin** protégé ; **création / liaison automatique d'un compte Kavita dédié** par profil.
- **Sécurité & Personnalisation** : écran *« Qui regarde ? »* au démarrage, protection par **code PIN à 4 chiffres** (tactile, clavier ou pavé numérique TV), option **« Mémoriser le code PIN »**, filtrage de bibliothèques et thème d'accent personnel par profil.

### 7. Découverte réseau local, Clonage, Cast & Télécommande TV / PC
- **Clonage au premier démarrage** : dès la page d'accueil de configuration (Mobile, Android TV et PC), affichage du **QR Code + code PIN à 6 chiffres** et **découverte automatique des appareils Cineris sur le réseau local** (UDP + scan réseau local) pour cloner la configuration en un clic sans saisir manuellement d'IP.
- **Associer un appareil** : section dédiée dans les paramètres pour envoyer ou récupérer une configuration entre PC, téléphone et TV sur le réseau local.
- **Lire sur ma TV (Cast LAN)** : détection automatique des Android TV disponibles sur le réseau local pour envoyer la lecture d'un film ou épisode à l'instant exact.
- **Télécommande virtuelle TV / PC** : pavé directionnel **D-Pad / OK / Retour / Accueil / Stats**, contrôle global du **volume (y compris HDMI-CEC)**, pilotage des vidéos et livres audio, changement de pistes & synchro A/V ±50 ms/±250 ms, barre de recherche clavier distante et indicateur de connexion en direct.

### 8. Synchronisation Google Drive & Mode Hors-Ligne
- **Synchronisation Google Drive (`drive.appdata`)** : sauvegarde privée et chiffrée par le compte Google des univers, règles de regroupement, configurations des 12 services et préférences d'interface, avec accès rapide depuis la barre supérieure.
- **Bibliothèque Hors-Ligne complète** : téléchargement local des films, épisodes (ou saisons entières) et chapitres manga (avec jaquettes) pour une lecture 100 % hors-ligne sur Windows Desktop, Android Mobile et Android TV.

### 9. Acquisition, Sous-titres Bazarr & Explorateur GraphQL
- **Recherche unifiée & Interactive Release Search** : recherche dans **Radarr** (films), **Sonarr** (séries), **Chaptarr** (livres), **Kapowarr** (comics) et **Suwayomi** (mangas), avec **sélection manuelle interactive des releases** (*qualité, taille, indexeur, seeders*), ajout/suppression et suivi en direct de la file de téléchargement.
- **Sous-titres Bazarr** : consultation des médias avec sous-titres manquants (*Recherchés*), recherche manuelle et téléchargement de sous-titres directement depuis la fiche film/épisode ou l'onglet dédié.
- **Explorateur GraphQL intégré** : console GraphQL personnalisable (Suwayomi ou endpoints personnalisés) avec enregistrement de requêtes favorites.

### 10. Personnalisation, Diagnostics, Windows Tray & Mises à jour intégrées
- **Paramètres épurés et complets** : interface unifiée sur PC Desktop, Android Mobile et Android TV incluant l'onglet dédié **`Lecteur de Jeux`** (volume par défaut, décalage intelligent dans les marges noires, pause à la réduction, synchro auto RomM, masquage des consoles vides, gestion des jeux épinglés), **`Lecteur Livres & Mangas`** et l'ordre des rangées incluant **Jeux Rétro**.
- **Statistiques & Diagnostics serveurs** : tableau de bord chiffré de votre bibliothèque (volumes, temps de visionnage, taux de complétion) et outil **Diagnostics** mesurant en direct l'état et la latence (ms) de vos 12 services.
- **Apparence & Windows Desktop** : thème d'accentuation ou **dynamique**, **Hero Spotlight**, densité/taille des jaquettes, raccourcis clavier/souris personnalisables et **réduction dans la barre d'état système Windows (System Tray)**.
- **Mises à jour intégrées** : sélecteur de canal **Stable** vs **Dev (Pré-versions)** dans *Paramètres → Système*, priorisation fiable de l'installeur Windows (`.exe > .msi > .zip`), signature APK verrouillée et export automatique dans `Téléchargements/Cineris/` pour des mises à jour Android / Android TV sans réinstallation.

---

## Architecture du projet

- **`:core`** — Modèles partagés, clients API (Plex, Jellyfin, Kavita, Komga, Audiobookshelf, RomM, Radarr, Sonarr, Bazarr, Chaptarr, Kapowarr, Suwayomi), découverte réseau local / appairage et moteur de synchronisation Google Drive.
- **`:desktop`** — Application Windows Desktop (Compose Multiplatform + FFmpeg/JavaCV + KCEF).
- **`:app`** — Application Android Mobile, Tablette et Android TV (Jetpack Compose + Media3/ExoPlayer + Room/DataStore).

---

## Confidentialité

Cineris accède uniquement à votre adresse e-mail Google (`userinfo.email`) et au dossier caché d'application Google Drive (`drive.appdata`) afin de synchroniser vos propres données entre vos appareils. Aucune donnée n'est partagée avec des tiers.

Consultez la politique complète ici : **[Politique de confidentialité (`PRIVACY.md`)](PRIVACY.md)**
