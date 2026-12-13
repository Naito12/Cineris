<p align="center">
  <img src="cineris-banner.png" alt="Cineris" width="760"/>
</p>

# Cineris

**Cineris** *(anciennement UniStream)* est une application multimédia unifiée (**Windows Desktop**, **Android Mobile/Tablette** et **Android TV**) qui rassemble vos serveurs **Plex**, **Jellyfin**, **Kavita**, **Suwayomi**, **Radarr** et **Sonarr** au sein d'une interface moderne personnalisable, avec synchronisation automatique via **Google Drive**.

> **Télécharger la dernière version (`v1.4.1`) :** [Accéder aux Releases GitHub](https://github.com/Naito12/Cineris/releases/latest)
>
> - **Windows (Installeur)** : [`Cineris-v1.4.1-Windows-Setup.exe`](https://github.com/Naito12/Cineris/releases/download/v1.4.1/Cineris-v1.4.1-Windows-Setup.exe)
> - **Windows (Portable)** : [`Cineris-v1.4.1-Windows-Portable.zip`](https://github.com/Naito12/Cineris/releases/download/v1.4.1/Cineris-v1.4.1-Windows-Portable.zip)
> - **Android Mobile, Tablette & Android TV** : [`Cineris-v1.4.1-Android.apk`](https://github.com/Naito12/Cineris/releases/download/v1.4.1/Cineris-v1.4.1-Android.apk)

---

## Versions & Plateformes (`v1.4.1`)

| Plateforme | Version | Technologie | Prérequis | Points forts |
| :--- | :---: | :--- | :--- | :--- |
| **Windows Desktop** | `1.4.1` | Kotlin • Compose Desktop (JVM 17) | Windows 10 / 11 (64 bits) | Identité **Cineris** avec icône multi-résolutions haute netteté (`16–256` px), barre de lecture avec couleurs distinctes (**Intro**, **Opening**, **Ending**, **Preview**), regroupement par saison dans *Ajouts récents* avec jaquette dédiée de chaque saison, découverte auto LAN (*Associer un appareil*, *Lire sur ma TV*, clonage QR/PIN au démarrage), lecteur FFmpeg/JavaCV (sous-titres texte + bitmap PGS/DVD, piste audio par défaut, fin d'épisode sans coupure), profils Plex/Jellyfin obligatoires + mot de passe au basculement |
| **Android Mobile & Tablette** | `1.4.1` | Kotlin • Jetpack Compose Material 3 | Android 8.0+ (API 26+) | Démarrage instantané avec splash **Cineris** et chargement du cache en arrière-plan, barre de lecture à 4 couleurs (**Intro**, **Opening**, **Ending**, **Preview**), vignette cinématographique, regroupement par saison dans *Ajouts récents* avec jaquette de saison, enchaînement multi-saisons automatique synchronisé sur la fin réelle + barre fluide 60 fps, fermeture par geste/bouton Retour, découverte LAN auto + QR/PIN, paramètres sobres, mises à jour in-app, lecteur manga, profils + PIN, mode hors-ligne |
| **Android TV / Google TV** | `1.4.1` | Kotlin • Compose for TV | Android TV 8.0+ (API 26+) | Démarrage instantané sans écran noir (splash **Cineris** + hydratation du cache en arrière-plan), bannière TV 16:9 cinématographique **Cineris**, barre de lecture à 4 couleurs (**Intro**, **Opening**, **Ending**, **Preview**), regroupement par saison dans *Ajouts récents* avec jaquette de saison, barre d'actions du lecteur alignée PC, fermeture directe par touche Retour, avertissement *Épisode suivant* compact + barre 60 fps, découverte LAN auto + cast instantané, mises à jour in-app, carrousel **Tomes / Volumes** |

---

## Services pris en charge

| Service | Rôle dans Cineris | Plateformes |
| :--- | :--- | :--- |
| **Plex** | Streaming vidéo (films, séries, animes), reprise de lecture, marqueurs Intro/Générique, aperçus BIF, profils **Plex Home** & PIN | Windows, Android Mobile, Android TV |
| **Jellyfin** | Streaming vidéo seul ou fusionné avec Plex, reprise de lecture, pistes audio/sous-titres, profils serveur multi-utilisateurs | Windows, Android Mobile, Android TV |
| **Kavita** | Bibliothèque mangas & scans, tomes/chapitres avec jaquettes, progression par utilisateur, compte dédié synchronisé par profil | Windows, Android Mobile, Android TV |
| **Suwayomi** | Recherche, ajout à la bibliothèque et téléchargement de chapitres mangas (API GraphQL) | Windows, Android Mobile, Android TV |
| **Radarr** | Recherche, suivi, ajout/suppression et file d'attente de téléchargement de films | Windows, Android Mobile, Android TV |
| **Sonarr** | Recherche, suivi de saisons/épisodes et gestion des téléchargements de séries | Windows, Android Mobile, Android TV |
| **Google Drive** | Sauvegarde et synchronisation automatique multi-appareils des serveurs, univers et préférences (`drive.appdata`) | Windows, Android Mobile, Android TV |

---

## Fonctionnalités & Options détaillées

### 1. Catalogue, Univers & Découverte
- **Univers & Sagas unifiés** : regroupement automatique par franchise/collection (et création/organisation manuelle) réunissant sur une même page films, séries, saisons, épisodes (**Plex** et/ou **Jellyfin**) et mangas (**Kavita**).
- **Ajouts récents intelligents** : regroupement automatique des ajouts d'une saison complète en une seule carte saison affichant directement la **jaquette dédiée de la saison** (Plex et Jellyfin).
- **Pages médias & mangas enrichies** : affichage complet des jaquettes des séries, saisons, mangas, **carrousel Tomes / Volumes** et liste verticale des chapitres avec jaquettes et suivi d'avancement.
- **Personnalisation éditoriale** : épinglage d'univers favoris, renommage/édition des titres et résumés, masquage d'éléments (*Continuer à regarder* ou chapitres).
- **Affichage instantané par cache** : mise en cache locale complète du catalogue et des pages médias avec rafraîchissement silencieux en arrière-plan (logo d'actualisation animé en barre supérieure).
- **Calendrier & Recherche globale** : calendrier des prochaines sorties et recherche unifiée à travers vos bibliothèques locales et vos sources d'acquisition (**Radarr**, **Sonarr**, **Suwayomi**).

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
  - Tiroirs **Chapitres** et **Épisodes / File d'attente**, format d'image (Adapté, Zoom, Remplir), vitesse de lecture et minuterie de veille sur Android TV.
  - Gestes tactiles (double-tap avant/arrière, balayage vertical) et verrouillage d'écran sur Android Mobile ; fermeture directe du lecteur plein écran avec la touche/geste **Retour** sur Android TV et Android Mobile.
- **Mini-lecteur & PiP harmonisés** : réduction en mini-lecteur flottant interne (avec flèche dédiée en haut à gauche sur les 3 plateformes), **PiP externe** Android/TV, fenêtre détachée **Toujours au premier plan** sur Windows Desktop.

### 3. Lecteur Manga & Scans (Kavita)
- **4 modes de lecture** : **Manga (D→G)**, **Classique (G→D)**, **Webtoon (défilement vertical)** et **Double Page** (avec réglage de décalage de couverture et sens de double page).
- **Confort visuel** : ajustement d'image, zoom fluide, réglage de luminosité douce, filtre nuit, 3 thèmes de fond (**Noir OLED**, **Gris sombre**, **Sépia**) et option **pleine largeur** même lorsqu'un mini-lecteur vidéo est réduit.
- **Contrôles & Gestion** : préchargement des pages suivantes, masquage automatique du HUD après quelques secondes, navigation par touches **Volume** (Mobile), flèches/clavier (PC) ou télécommande (TV), et marquage rapide/en lot (**Lu / Non lu**) des chapitres.

### 4. Profils serveur natifs & Sécurité
- **Importation obligatoire des profils serveur** : dès la première connexion à **Plex** ou **Jellyfin**, importation directe des profils serveur existants (sans profil local artificiel) et sélection si plusieurs profils sont présents.
- **Isolation complète par utilisateur** : historique, *Continuer à regarder*, statuts vus et avancement manga séparés par profil ; demande du mot de passe au premier basculement sur un profil **Jellyfin** protégé ; **création / liaison automatique d'un compte Kavita dédié** par profil.
- **Sécurité & Personnalisation** : écran *« Qui regarde ? »* au démarrage, protection par **code PIN à 4 chiffres** (tactile, clavier ou pavé numérique TV), option **« Mémoriser le code PIN »**, filtrage de bibliothèques et thème d'accent personnel par profil.

### 5. Découverte réseau local, Clonage & Cast TV
- **Clonage au premier démarrage** : dès la page d'accueil de configuration (sur Mobile, Android TV et PC), affichage du **QR Code + code PIN à 6 chiffres** et **découverte automatique des appareils Cineris sur le réseau local** (UDP + scan réseau local) pour cloner la configuration en un clic sans saisir manuellement d'IP.
- **Associer un appareil** : section dédiée dans les paramètres pour envoyer ou récupérer une configuration entre PC, téléphone et TV sur le réseau local.
- **Lire sur ma TV (Cast LAN)** : détection automatique des Android TV disponibles sur le réseau local (remplaçant la saisie manuelle d'IP/PIN) pour envoyer la lecture d'un film ou épisode à l'instant exact.

### 6. Synchronisation Google Drive & Mode Hors-Ligne
- **Synchronisation Google Drive (`drive.appdata`)** : sauvegarde privée et chiffrée par le compte Google des univers, règles de regroupement, configurations de services et préférences d'interface, avec accès rapide depuis la barre supérieure.
- **Bibliothèque Hors-Ligne complète** : téléchargement local des films, épisodes (ou saisons entières) et chapitres manga (avec jaquettes) pour une lecture 100 % hors-ligne sur Windows Desktop, Android Mobile et Android TV.

### 7. Acquisition intégrée (Radarr, Sonarr & Suwayomi)
- Recherche unifiée, consultation des fiches détaillées, ajout/suppression de bibliothèque, déclenchement de recherche de téléchargements et suivi en direct de la file de téléchargement.

### 8. Personnalisation, Paramètres & Mises à jour intégrées
- **Paramètres épurés et sobres** : interface unifiée sur PC Desktop, Android Mobile et Android TV organisée en catégories claires (*Services*, *Interface & Lecture*, *Système*).
- **Apparence sur mesure** : choix du thème d'accentuation, activation/taille du **Hero Spotlight**, densité/taille des jaquettes, badges média et réorganisation/masquage des rangées d'accueil.
- **Raccourcis Windows Desktop** : personnalisation complète des raccourcis clavier et prise en charge des boutons souris et touches multimédia Windows.
- **Mises à jour intégrées** : détection automatique des nouvelles versions GitHub avec icône dédiée en barre supérieure (à côté du bouton d'actualisation), téléchargement direct et installation intégrée sur Android / Android TV sans passer par le navigateur.

---

## Architecture du projet

- **`:core`** — Modèles partagés, clients API (Plex, Jellyfin, Kavita, Radarr, Sonarr, Suwayomi), découverte réseau local / appairage et moteur de synchronisation Google Drive.
- **`:desktop`** — Application Windows Desktop (Compose Multiplatform + FFmpeg/JavaCV).
- **`:app`** — Application Android Mobile, Tablette et Android TV (Jetpack Compose + Media3/ExoPlayer + Room/DataStore).

---

## Confidentialité

Cineris accède uniquement à votre adresse e-mail Google (`userinfo.email`) et au dossier caché d'application Google Drive (`drive.appdata`) afin de synchroniser vos propres données entre vos appareils. Aucune donnée n'est partagée avec des tiers.

Consultez la politique complète ici : **[Politique de confidentialité (`PRIVACY.md`)](PRIVACY.md)**
