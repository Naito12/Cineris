# UniStream

**UniStream** est une application multimédia unifiée (**Windows Desktop**, **Android Mobile/Tablette** et **Android TV**) qui rassemble vos serveurs **Plex**, **Jellyfin**, **Kavita**, **Suwayomi**, **Radarr**, **Sonarr** et **OPDS** au sein d'une interface moderne personnalisable, avec synchronisation automatique via **Google Drive**.

> **Télécharger la dernière version (`v1.3.2`) :** [Accéder aux Releases GitHub](https://github.com/Naito12/UniStream/releases/latest)
>
> - **Windows (Installeur)** : [`UniStream-v1.3.2-Windows-Setup.exe`](https://github.com/Naito12/UniStream/releases/download/v1.3.2/UniStream-v1.3.2-Windows-Setup.exe)
> - **Windows (Portable)** : [`UniStream-v1.3.2-Windows-Portable.zip`](https://github.com/Naito12/UniStream/releases/download/v1.3.2/UniStream-v1.3.2-Windows-Portable.zip)
> - **Android Mobile, Tablette & Android TV** : [`UniStream-v1.3.2-Android.apk`](https://github.com/Naito12/UniStream/releases/download/v1.3.2/UniStream-v1.3.2-Android.apk)

---

## Versions & Plateformes (`v1.3.2`)

| Plateforme | Version | Technologie | Prérequis | Points forts |
| :--- | :---: | :--- | :--- | :--- |
| **Windows Desktop** | `1.3.2` | Kotlin • Compose Desktop (JVM 17) | Windows 10 / 11 (64 bits) | Lecteur vidéo FFmpeg/JavaCV (sous-titres texte + bitmap PGS/DVD, piste audio par défaut corrigée, bandeau aligné TV, mini-lecteur harmonisé), icône mise à jour en barre supérieure, lecteur manga, profils natifs Plex/Jellyfin/Kavita + PIN, mode hors-ligne complet, synchro Google Drive |
| **Android Mobile & Tablette** | `1.3.2` | Kotlin • Jetpack Compose Material 3 | Android 8.0+ (API 26+) | Mises à jour intégrées in-app (téléchargement + installateur système sans navigateur) & icône en barre supérieure, lecteur Media3/ExoPlayer (mini-lecteur harmonisé, Auto-Skip, aperçu 16:9), lecteur manga, profils + PIN, bibliothèque hors-ligne, OPDS, synchro Google Drive |
| **Android TV / Google TV** | `1.3.2` | Kotlin • Compose for TV | Android TV 8.0+ (API 26+) | Mises à jour intégrées in-app sans navigateur & icône à côté d'Actualiser, lecteur vidéo inspiré de Plex (boutons Audio & Sous-titres séparés, pilule `Auto ON/OFF`), pages mangas repensées avec jaquettes saisons/séries/mangas, carrousel **Tomes / Volumes**, cache instantané |

---

## Fonctionnalités principales

### Univers & Sagas unifiés
- Regroupement automatique par franchise/collection (et organisation manuelle personnalisée) réunissant sur une seule page toutes les séries (saisons & épisodes), films/OAV (**Plex** et/ou **Jellyfin**, utilisables seuls ou fusionnés simultanément) et mangas/chapitres (**Kavita**).
- Épinglage d'univers favoris, personnalisation des titres/résumés et masquage des éléments indésirables.

### Synchronisation Google Drive automatique
- Connexion en un clic au compte Google (assistant guidé au premier lancement).
- Synchronisation automatique et transparente des univers personnalisés et règles entre vos appareils **Windows** et **Android** via le dossier privé d'application Google Drive (`drive.appdata`).
- Accès rapide au compte Google (avatar, synchronisation manuelle, changement de compte) directement depuis la barre supérieure.

### Profils multi-utilisateurs natifs & Sécurité PIN
- Importation directe des profils natifs **Plex Home** et **Jellyfin** avec **création / liaison automatique d'un compte Kavita dédié** pour isoler la progression vidéo et manga de chaque membre.
- Écran de sélection *« Qui regarde ? »*, protection par **code PIN à 4 chiffres** (saisie tactile, clavier ou touches numériques de la télécommande TV), option **« Mémoriser le code PIN »** dans le menu Compte Google et thème d'accent personnel par profil.

### Mode Hors-Ligne complet (Windows, Android & Android TV)
- Téléchargement local des films, épisodes et chapitres manga (avec jaquettes en cache) et lecture 100 % hors-ligne depuis la **Bibliothèque hors-ligne** intégrée au menu Compte Google.

### Lecture Vidéo & Manga dédiée
- **Vidéo (Plex & Jellyfin)** : Direct Play et transcodage HLS avec **bascule Transcodage automatique**, **Auto-Skip Intro & Générique de fin** (avec marqueurs colorés sur la barre de lecture), **aperçu miniature 16:9** au survol/scrub (souris, tactile et télécommande TV), pistes audio/sous-titres, vitesse et format d'image.
- **Manga / Scans (Kavita & OPDS)** : 4 modes de lecture (**Manga D→G**, **Classique G→D**, **Webtoon**, **Double Page**), zoom, thèmes de fond (Noir OLED, Gris sombre, Sépia), préchargement des pages et synchronisation de lecture.

### Recherche & Acquisition intégrées
- Intégration de **Radarr** (films), **Sonarr** (séries) et **Suwayomi** (mangas) pour rechercher et gérer vos contenus sans quitter l'application.
- Support des catalogues **OPDS** (Komga, Calibre-Web, BD) sur Android.

### Interface « Cinema Glass » personnalisable
- Thèmes d'accentuation, Hero Spotlight, taille des jaquettes, réorganisation/masquage des rangées d'accueil et raccourcis clavier/souris sur Windows.

---

## Architecture du projet

- **`:core`** — Modèles partagés, clients API (Plex, Jellyfin, Kavita, Radarr, Sonarr, Suwayomi) et moteur de synchronisation Google Drive.
- **`:desktop`** — Application Windows Desktop (Compose Multiplatform + FFmpeg/JavaCV).
- **`:app`** — Application Android Mobile, Tablette et Android TV (Jetpack Compose + Media3/ExoPlayer + Room/DataStore).

---

## Confidentialité

UniStream accède uniquement à votre adresse e-mail Google (`userinfo.email`) et au dossier caché d'application Google Drive (`drive.appdata`) afin de synchroniser vos propres données entre vos appareils. Aucune donnée n'est partagée avec des tiers.

Consultez la politique complète ici : **[Politique de confidentialité (`PRIVACY.md`)](PRIVACY.md)**
