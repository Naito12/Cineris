<p align="center">
  <img src="cineris-banner.png" alt="Cineris" width="760"/>
</p>

# Cineris

**Cineris** *(anciennement UniStream)* est une application multimédia unifiée (**Windows Desktop**, **Android Mobile/Tablette** et **Android TV**) qui rassemble vos serveurs **Plex**, **Jellyfin**, **Kavita**, **Komga**, **Audiobookshelf**, **RomM**, **Suwayomi**, **Radarr**, **Sonarr**, **Bazarr**, **Chaptarr** et **Kapowarr** au sein d'une interface moderne personnalisable, avec synchronisation automatique via **Google Drive**.

> **Dernière version stable (`v1.4.1`) :** [Releases GitHub](https://github.com/Naito12/Cineris/releases/latest) • **Dernière pré-version (`v1.5.0-dev.5`) :** [Pré-release `v1.5.0-dev.5`](https://github.com/Naito12/Cineris/releases/tag/v1.5.0-dev.5)
>
> - **Windows (Installeur)** : [`Cineris-v1.5.0-dev.5-Windows-Setup.exe`](https://github.com/Naito12/Cineris/releases/download/v1.5.0-dev.5/Cineris-v1.5.0-dev.5-Windows-Setup.exe)
> - **Windows (Portable)** : [`Cineris-v1.5.0-dev.5-Windows-Portable.zip`](https://github.com/Naito12/Cineris/releases/download/v1.5.0-dev.5/Cineris-v1.5.0-dev.5-Windows-Portable.zip)
> - **Android Mobile, Tablette & Android TV** : [`Cineris-v1.5.0-dev.5-Android.apk`](https://github.com/Naito12/Cineris/releases/download/v1.5.0-dev.5/Cineris-v1.5.0-dev.5-Android.apk)

---

## Versions & Plateformes (`v1.5.0-dev.5`)

| Plateforme | Version | Technologie | Prérequis | Points forts |
| :--- | :---: | :--- | :--- | :--- |
| **Windows Desktop** | `1.5.0-dev.5` | Kotlin • Compose Desktop (JVM 17) | Windows 10 / 11 (64 bits) | Nouveautés **`v1.5.0-dev.5`** : intégration complète **RomM (Jeux rétro)** avec pagination complète (>500 ROMs), icônes vectorielles SVG des consoles, jaquettes au format original dans des cases de hauteur uniforme, fiches détaillées RomM + galerie **Captures & Médias** plein écran, sélecteur **Save / État** intégré et **lecteur de jeux Pro** (démarrage direct sans lobby, **avance rapide `x1`/`x2`/`x3`**, Pause, Save/Load State cloud RomM, mode immersif & chrono), support **Komga**, **Audiobookshelf**, **Bazarr**, **Chaptarr** & **Kapowarr**, **Livres & Mangas**, écran de chargement propre au démarrage |
| **Android Mobile & Tablette** | `1.5.0-dev.5` | Kotlin • Jetpack Compose Material 3 | Android 8.0+ (API 26+) | Nouveautés **`v1.5.0-dev.5`** : intégration complète **RomM (Jeux rétro)** avec pagination illimitée, support SVG Coil pour les icônes consoles, jaquettes au format original, fiches complètes RomM + lightbox plein écran, sélecteur **Save / État**, **lecteur de jeux Pro** avec **avance rapide `x1`/`x2`/`x3`** (barre + mode immersif) et sauvegardes cloud, **Komga**, **Audiobookshelf**, **Télécommande virtuelle TV / PC** & **Clavier distant**, **Livres & Mangas** |
| **Android TV / Google TV** | `1.5.0-dev.5` | Kotlin • Compose for TV | Android TV 8.0+ (API 26+) | Nouveautés **`v1.5.0-dev.5`** : **Jeux rétro (RomM)** avec icônes consoles SVG, jaquettes originales, fiches complètes + lightbox plein écran, sélecteur **Save / État** et lecteur interne avec **avance rapide `x1`/`x2`/`x3`**, **Komga**, **Audiobookshelf**, récepteur **Télécommande virtuelle & Clavier distant**, **Livres & Mangas**, synchro **±50 ms**, **Cinémascope 21:9** & **Diagnostics serveurs** |

---

## Services pris en charge

| Service | Rôle dans Cineris | Plateformes |
| :--- | :--- | :--- |
| **Plex** | Streaming vidéo (films, séries, animes), reprise de lecture, marqueurs Intro/Générique, aperçus BIF, profils **Plex Home** & PIN | Windows, Android Mobile, Android TV |
| **Jellyfin** | Streaming vidéo seul ou fusionné avec Plex, reprise de lecture, pistes audio/sous-titres, profils serveur multi-utilisateurs | Windows, Android Mobile, Android TV |
| **Kavita** | Bibliothèque **Livres & Mangas**, tomes/chapitres avec jaquettes, progression par utilisateur, compte dédié synchronisé par profil | Windows, Android Mobile, Android TV |
| **Komga** | Bibliothèque comics, BD et mangas avec suivi de lecture, séries et tomes | Windows, Android Mobile, Android TV |
| **Audiobookshelf** | Bibliothèque et lecteur interne de **Livres audio** avec chapitres, reprise et minuterie | Windows, Android Mobile, Android TV |
| **RomM** | Bibliothèque **Jeux rétro** complète (consoles SVG, fiches détaillées, saves/états cloud) et **lecteur de jeux interne Pro** (EmulatorJS, avance rapide `x1`/`x2`/`x3`) | Windows, Android Mobile, Android TV |
| **Suwayomi** | Recherche, ajout à la bibliothèque et téléchargement de chapitres mangas (API GraphQL) | Windows, Android Mobile, Android TV |
| **Radarr / Sonarr / Bazarr / Chaptarr / Kapowarr** | Recherche unifiée, gestion de la file de téléchargement et sous-titres (films, séries, livres, comics) | Windows, Android Mobile, Android TV |
| **Google Drive** | Sauvegarde et synchronisation automatique multi-appareils des serveurs, univers et préférences (`drive.appdata`) | Windows, Android Mobile, Android TV |

---

## Fonctionnalités & Options détaillées

### 1. Catalogue, Univers & Découverte
- **Univers & Sagas unifiés** : regroupement automatique par franchise/collection (et création/organisation manuelle) réunissant sur une même page films, séries, saisons, épisodes (**Plex** et/ou **Jellyfin**) et mangas (**Kavita**).
- **Ajouts récents intelligents** : regroupement automatique des ajouts d'une saison complète en une seule carte saison affichant directement la **jaquette dédiée de la saison** (Plex et Jellyfin).
- **Pages médias & mangas enrichies** : affichage complet des jaquettes des séries, saisons, mangas, **carrousel Tomes / Volumes** et liste verticale des chapitres avec jaquettes et suivi d'avancement.
- **Personnalisation éditoriale** : épinglage d'univers favoris, renommage/édition des titres et résumés, masquage d'éléments (*Continuer à regarder* ou chapitres).
- **Affichage instantané par cache** : mise en cache locale complète du catalogue et des pages médias avec rafraîchissement silencieux en arrière-plan (logo d'actualisation animé en barre supérieure).
- **Calendrier, Recherche globale & Découverte avancée (`v1.5.0-dev.1`)** : calendrier des prochaines sorties, moteur de recherche multi-champs (`LibraryFilterEngine`), **6 modes de tri** (incl. *Durée croissante*), filtres de statut et filtre rapide **`4K`**, bouton **« Surprends-moi »** (*Surprise Me* aléatoire filtré) et carrousels **« Similaires dans votre bibliothèque »** (`MediaRecommendationEngine`) sur les fiches Films, Séries et Mangas.
- **Statistiques & Activité (`v1.5.0-dev.1`)** : tableau de bord chiffré de votre catalogue (volume de films, séries, mangas, épisodes vus, temps de visionnage cumulé et taux de complétion) dans *Paramètres → Système*.

### 2. Lecteur Vidéo (Plex & Jellyfin)
- **Lecture directe & Transcodage HLS** : bascule rapide **`Auto ON / Auto OFF`** dans la barre de lecture, avec repli automatique en transcodage uniquement lorsqu'un codec n'est pas supporté en lecture directe, et sélection manuelle de la qualité (Originale, 1080p, 720p, 480p, 360p).
- **Enchaînement automatique multi-saisons sans coupure** :
  - Chargement automatique de la file complète sur toutes les saisons (même lors d'un lancement depuis l'accueil).
  - Basculement synchronisé sur la fin réelle de l'épisode (y compris vidage complet des tampons audio/vidéo sur PC Desktop).
  - Carte d'avertissement **« Épisode suivant »** avec barre de décompte fluide à **60 fps** (format compact sur Android TV) et option **`Épisode suivant auto`** accessible directement dans les paramètres du lecteur.
- **Passage automatique & marqueurs visuels** : détection et saut manuel ou automatique de l'**Intro** et du **Générique de fin**, avec **4 couleurs distinctes sur la barre de lecture** (**Intro** vert émeraude, **Opening** violet améthyste, **Ending** bleu cyan et **Preview** rose corail) sur PC Desktop, Android Mobile et Android TV.
- **Audio & Sous-titres complets** : boutons **Audio** et **Sous-titres** dédiés sur les 3 plateformes, choix de langue préférée par défaut, support des sous-titres texte (**SRT**, **ASS/SSA**, **VTT**) et **bitmap (PGS, VobSub/DVD)** sur Windows Desktop, personnalisation de la taille et du style des sous-titres.
- **Contrôles & Ergonomie** :
  - **Aperçu miniature 16:9** au survol/déplacement sur la timeline, durée écoulée/restante et **heure de fin calculée en direct** (y compris pendant une pause).
  - Tiroirs **Chapitres** et **Épisodes / File d'attente**, format d'image (Adapté, Zoom, Remplir), **vitesse de lecture**, **amplification dialogue audio** (`LoudnessEnhancer` 0 / +6 / +12 dB sur TV, `100%/150%/200%` sur Desktop), **minuterie de veille** (*15/30/45/60 min* + *Fin d'épisode*) et **Stats for Nerds** (*codecs, bitrate, FPS, direct/HLS, latence*) sur PC & Android TV, plus **capture d'écran PNG 1-clic** (`~/Pictures/Cineris/`) sur Windows Desktop.
  - Gestes tactiles (double-tap avant/arrière, balayage vertical gauche **Luminosité** / droite **Volume**, **appui long `2.0x`**) et verrouillage d'écran sur Android Mobile ; fermeture directe du lecteur plein écran avec la touche/geste **Retour** sur Android TV et Android Mobile.
- **Mini-lecteur & PiP harmonisés** : réduction en mini-lecteur flottant interne (avec flèche dédiée en haut à gauche sur les 3 plateformes), **PiP externe** Android/TV, fenêtre détachée **Toujours au premier plan** sur Windows Desktop.

### 3. Lecteur Livres & Mangas (Kavita & Komga)
- **4 modes de lecture** : **Manga (D→G)**, **Classique (G→D)**, **Webtoon (défilement vertical)** et **Double Page** (avec réglage de décalage de couverture et sens de double page).
- **Confort visuel & Filtres image (`v1.5.0-dev.1`)** : ajustement d'image, zoom fluide (**double-clic** sur PC Desktop), réglage de luminosité douce, filtre nuit, 4 **filtres de rendu de page** (**Normal**, **Contraste élevé**, **Noir & Blanc**, **OLED Inversé**), 3 thèmes de fond (**Noir OLED**, **Gris sombre**, **Sépia**) et option **pleine largeur** même lorsqu'un mini-lecteur vidéo est réduit.
- **Navigation visuelle & Contrôles** : **Grille visuelle des pages** interactive (PC, Android Mobile & Android TV D-pad), pilule discrète & bouton flottant *Chapitre suivant*, préchargement des pages suivantes, masquage automatique du HUD, navigation par touches **Volume** (Mobile), flèches/clavier (PC) ou télécommande (TV), et marquage rapide/en lot (**Lu / Non lu**).

### 4. Jeux rétro & Lecteur interne Pro (RomM)
- **Bibliothèque RomM complète** : pagination intégrale au-delà de 500 ROMs, filtrage automatique pour n'afficher que les consoles contenant des jeux, **vraies icônes vectorielles SVG des consoles** et **jaquettes respectant la forme originale des boîtiers** (GBA/GBC/NDS/PS1 carrés, N64/SNES horizontaux, GameCube/PS2/Switch verticaux) dans des cartes alignées à hauteur fixe.
- **Fiche jeu complète** : fond fanart, développeur, éditeur, franchise, collection, genres, thèmes, modes, joueurs, PEGI/ESRB, durée **HowLongToBeat**, empreintes **CRC32/MD5/SHA1**, liens sources (**IGDB, ScreenScraper, RetroAchievements, SteamGridDB, MobyGames**), galerie **Captures & Médias** avec **agrandissement plein écran (lightbox)** et sélecteur intégré **Save / État / Nouvelle partie**.
- **Lecteur interne Pro (EmulatorJS)** : démarrage direct sur l'émulateur sans passer par le lobby RomM, **avance rapide `x1` / `x2` / `x3`**, dock rapide (**Pause**, **Save/Load State cloud RomM**, **Son**, **Commandes/Manette**, **Redémarrer**), mode immersif plein écran, chronomètre de session et sauvegarde SRAM automatique à la fermeture.

### 5. Profils serveur natifs & Sécurité
- **Importation obligatoire des profils serveur** : dès la première connexion à **Plex** ou **Jellyfin**, importation directe des profils serveur existants (sans profil local artificiel) et sélection si plusieurs profils sont présents.
- **Isolation complète par utilisateur** : historique, *Continuer à regarder*, statuts vus et avancement manga séparés par profil ; demande du mot de passe au premier basculement sur un profil **Jellyfin** protégé ; **création / liaison automatique d'un compte Kavita dédié** par profil.
- **Sécurité & Personnalisation** : écran *« Qui regarde ? »* au démarrage, protection par **code PIN à 4 chiffres** (tactile, clavier ou pavé numérique TV), option **« Mémoriser le code PIN »**, filtrage de bibliothèques et thème d'accent personnel par profil.

### 6. Découverte réseau local, Clonage & Cast TV
- **Clonage au premier démarrage** : dès la page d'accueil de configuration (sur Mobile, Android TV et PC), affichage du **QR Code + code PIN à 6 chiffres** et **découverte automatique des appareils Cineris sur le réseau local** (UDP + scan réseau local) pour cloner la configuration en un clic sans saisir manuellement d'IP.
- **Associer un appareil** : section dédiée dans les paramètres pour envoyer ou récupérer une configuration entre PC, téléphone et TV sur le réseau local.
- **Lire sur ma TV (Cast LAN)** : détection automatique des Android TV disponibles sur le réseau local (remplaçant la saisie manuelle d'IP/PIN) pour envoyer la lecture d'un film ou épisode à l'instant exact.

### 7. Synchronisation Google Drive & Mode Hors-Ligne
- **Synchronisation Google Drive (`drive.appdata`)** : sauvegarde privée et chiffrée par le compte Google des univers, règles de regroupement, configurations de services et préférences d'interface, avec accès rapide depuis la barre supérieure.
- **Bibliothèque Hors-Ligne complète** : téléchargement local des films, épisodes (ou saisons entières) et chapitres manga (avec jaquettes) pour une lecture 100 % hors-ligne sur Windows Desktop, Android Mobile et Android TV.

### 8. Acquisition intégrée (Radarr, Sonarr, Bazarr, Chaptarr, Kapowarr & Suwayomi)
- Recherche unifiée, consultation des fiches détaillées, ajout/suppression de bibliothèque, déclenchement de recherche de téléchargements et suivi en direct de la file de téléchargement.

### 9. Personnalisation, Paramètres & Mises à jour intégrées
- **Paramètres épurés et sobres** : interface unifiée sur PC Desktop, Android Mobile et Android TV organisée en catégories claires (*Services*, *Interface & Lecture*, *Système*).
- **Apparence sur mesure** : choix du thème d'accentuation, activation/taille du **Hero Spotlight**, densité/taille des jaquettes, badges média et réorganisation/masquage des rangées d'accueil.
- **Raccourcis Windows Desktop** : personnalisation complète des raccourcis clavier et prise en charge des boutons souris et touches multimédia Windows.
- **Mises à jour intégrées (`v1.5.0-dev.1`)** : sélecteur de canal **Stable** vs **Dev (Pré-versions)** dans *Paramètres → Système*, comparaison SemVer exacte des tags `pre-release`, icône dédiée en barre supérieure (à côté du bouton d'actualisation), téléchargement direct et installation intégrée sur Android / Android TV sans passer par le navigateur.

---

## Architecture du projet

- **`:core`** — Modèles partagés, clients API (Plex, Jellyfin, Kavita, Komga, Audiobookshelf, RomM, Radarr, Sonarr, Bazarr, Chaptarr, Kapowarr, Suwayomi), découverte réseau local / appairage et moteur de synchronisation Google Drive.
- **`:desktop`** — Application Windows Desktop (Compose Multiplatform + FFmpeg/JavaCV).
- **`:app`** — Application Android Mobile, Tablette et Android TV (Jetpack Compose + Media3/ExoPlayer + Room/DataStore).

---

## Confidentialité

Cineris accède uniquement à votre adresse e-mail Google (`userinfo.email`) et au dossier caché d'application Google Drive (`drive.appdata`) afin de synchroniser vos propres données entre vos appareils. Aucune donnée n'est partagée avec des tiers.

Consultez la politique complète ici : **[Politique de confidentialité (`PRIVACY.md`)](PRIVACY.md)**
