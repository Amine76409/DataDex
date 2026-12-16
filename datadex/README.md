# ✈ DataDex - Les vols en direct

DataDex est un site web qui montre en direct les avions qui volent dans le monde entier.
Il est fait en Go, avec seulement la bibliothèque standard, et utilise l'API **OpenSky Network**.

Projet réalisé par **Amine KOUAIDI** à Ynov Campus Aix.

---

## Sommaire

- [Fonctionnalités](#fonctionnalités)
- [Technologies](#technologies)
- [Installation](#installation)
- [Identifiants OpenSky](#identifiants-opensky-conseillé)
- [Les pages du site](#les-pages-du-site)
- [Les endpoints de l'API](#les-endpoints-de-lapi)
- [Structure du projet](#structure-du-projet)
- [Le cache](#le-cache)
- [Sources](#sources)

---

## Fonctionnalités

### Accueil
- Statistiques en direct : nombre d'avions suivis, en vol, au sol, nombre de pays et pays le plus présent
- Heure de la dernière mise à jour des données
- Design animé : avion qui traverse l'écran, radar qui tourne, éléments qui apparaissent un par un

### Liste des vols
- Liste de tous les avions en direct, avec l'altitude et la vitesse en km/h
- Filtres : pays, statut (en vol ou au sol), altitude minimum, altitude maximum et vitesse minimum
- Tri par altitude, vitesse ou indicatif
- Pagination avec 10, 20 ou 30 avions par page (les filtres et le tri sont gardés quand on change de page)
- Mention « Déjà en favori » sur les avions enregistrés

### Recherche
- Recherche d'un avion par indicatif, par pays ou par identifiant (icao24)
- Pagination des résultats

### Détails d'un avion
- Identifiant, pays, position, altitude, vitesse et statut
- Vols récents avec les heures de départ et d'arrivée
- Lien vers la page de l'aéroport en cliquant sur un code de départ ou d'arrivée
- Ajouter ou retirer l'avion des favoris sans quitter la page

### Aéroports
- Arrivées et départs d'un aéroport sur les 2 derniers jours, avec les heures
- Liste d'aéroports connus pour ne pas avoir à retenir les codes OACI (LFML, LFPG, LFMN…)
- Pagination des vols
- Message d'erreur sous le formulaire si le code est invalide

### Carte
- Carte satellite du monde avec tous les avions, de 6 couleurs différentes (les avions au sol sont en noir)
- Zones à choisir : Monde, France, Europe, Amériques, Afrique, Asie, Océanie
- Filtres par pays et par statut
- Zoom avec la molette ou les boutons, et déplacement en cliquant-glissant
- Rechargement automatique toutes les 60 secondes

### Favoris
- Ajouter et supprimer des avions favoris, enregistrés dans un fichier JSON
- Infos d'un favori toujours visibles, même quand l'avion n'est plus dans les données en direct

---

## Technologies

| Technologie | Utilisation |
|---|---|
| Go | Serveur web, appels à l'API, cache, favoris |
| HTML | Pages du site avec `html/template` |
| CSS | Design du site (thème sombre inspiré des aéroports et des radars) |
| JSON | Réponses de l'API et fichier des favoris |

Aucune bibliothèque externe n'est utilisée : seulement la bibliothèque standard de Go.

---

## Installation

Il faut avoir **Go 1.27.1** ou plus et une connexion Internet.

1. Télécharger le projet
2. Ouvrir un terminal dans le dossier `DataDex`
3. Lancer le serveur :

```
go run ./datadex
```

4. Ouvrir le site : http://localhost:8080

---

## Identifiants OpenSky (conseillé)

Le site marche sans compte, mais le nombre de requêtes par jour est plus petit.

Pour en avoir plus, il faut créer un compte sur OpenSky, puis créer un fichier `credentials.json` dans le dossier `DataDex` :

```json
{
  "client_id": "votre_id",
  "client_secret": "votre_secret"
}
```

⚠️ Ce fichier est secret : il est dans le `.gitignore` et ne doit jamais être mis sur GitHub.

---

## Les pages du site

| Route | Méthode | Description |
|---|---|---|
| `/` | GET | Accueil avec les statistiques en direct |
| `/vols` | GET | Liste des vols avec filtres, tri et pagination |
| `/avion/{icao24}` | GET | Détails d'un avion et ses vols récents |
| `/carte` | GET | Carte du monde avec les avions |
| `/aeroport` | GET | Arrivées et départs d'un aéroport |
| `/recherche` | GET | Résultats de la recherche |
| `/favoris` | GET | Liste des favoris |
| `/favoris/ajouter` | POST | Ajouter un favori |
| `/favoris/supprimer` | POST | Supprimer un favori |
| `/a-propos` | GET | À propos et FAQ |

### Paramètres utilisables dans l'adresse

| Page | Paramètres |
|---|---|
| `/vols` | `pays`, `statut` (`vol` ou `sol`), `altmin`, `altmax`, `vitmin`, `tri` (`altitude`, `vitesse` ou `indicatif`), `limit` (10, 20 ou 30), `page` |
| `/recherche` | `q`, `page` |
| `/aeroport` | `code` (code OACI, ex : `LFML`), `type` (`arrivee` ou `depart`), `page` |
| `/carte` | `zone`, `pays`, `statut` |

Exemple : `/vols?pays=France&statut=vol&tri=vitesse&limit=10`

---

## Les endpoints de l'API

Adresse de l'API : `https://opensky-network.org/api`

| Endpoint | Utilité |
|---|---|
| `/states/all` | Tous les avions en direct |
| `/flights/aircraft` | Les vols récents d'un avion |
| `/flights/arrival` | Les arrivées d'un aéroport |
| `/flights/departure` | Les départs d'un aéroport |

---

## Structure du projet

```
DataDex/
├── api/          appels à l'API, cache et token
├── data/         favoris enregistrés en JSON
├── datadex/      main.go, lance le serveur
├── handlers/     gère les pages du site
├── models/       structures (Avion, Vol)
├── static/css/   design du site
├── templates/    pages HTML
├── utils/        recherche, filtres, tri, pagination et favoris
└── go.mod
```

---

## Le cache

L'API OpenSky limite le nombre de requêtes. Pour ne pas l'appeler à chaque page, le site garde les données en mémoire :

| Données | Durée |
|---|---|
| Liste des avions | 60 secondes |
| Vols d'un avion ou d'un aéroport | 10 minutes |

Si l'API ne répond plus, le site affiche les dernières données gardées en mémoire.

---

## Sources

- Vols : [OpenSky Network](https://opensky-network.org)
- Images satellite : Esri, Maxar, Earthstar Geographics
- Polices : Rajdhani et Share Tech Mono (Google Fonts)
