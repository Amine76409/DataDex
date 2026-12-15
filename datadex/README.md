# DataDex - Les vols en direct

DataDex est un site web qui montre les avions en vol dans le monde entier, en direct.
Le site est fait en Go et utilise l'API OpenSky Network.

Projet réalisé par Amine KOUAIDI à Ynov Campus Aix.

## Fonctionnalités

- Voir la liste des avions en direct, avec la vitesse en km/h
- Rechercher un avion par indicatif, par pays ou par identifiant (icao24), avec pagination
- Filtrer les avions par pays, statut et altitude
- Trier les avions par altitude, vitesse ou indicatif
- Choisir 10, 20 ou 30 avions par page
- Voir l'heure de la dernière mise à jour des données
- Voir les détails d'un avion et ses vols ainsi récents, avec les heures de départ et d'arrivée
- Voir les arrivées et les départs d'un aéroport, avec pagination et une liste d'aéroports connus
- Voir les avions sur une carte satellite du monde
- Ajouter et supprimer des favoris, et voir « Déjà en favori » sur les avions enregistrés
- Voir les infos d'un favori même quand l'avion n'est plus visible

## Technologies

- Go (bibliothèque standard uniquement)
- HTML
- CSS

## Installation

Il faut avoir Go 1.27.1 ou plus et une connexion Internet.

1. Télécharger le projet
2. Ouvrir un terminal dans le dossier `DataDex`
3. Lancer le serveur :

```
go run ./datadex
```

4. Ouvrir le site : http://localhost:8080

## Identifiants OpenSky (conseillé)

Le site marche sans compte, mais le nombre de requêtes par jour est plus petit.

Pour en avoir plus, il faut créer un compte sur OpenSky, puis créer un fichier `credentials.json` dans le dossier `DataDex` :

```json
{
  "client_id": "votre_id",
  "client_secret": "votre_secret"
}
```

Ce fichier est secret, il ne doit pas être mis sur GitHub.

## Les pages du site

| Route | Méthode | Description |
|---|---|---|
| `/` | GET | Page d'accueil |
| `/vols` | GET | Liste des vols avec filtres et pagination |
| `/avion/{icao24}` | GET | Détails d'un avion |
| `/carte` | GET | Carte du monde avec les avions |
| `/aeroport` | GET | Arrivées et départs d'un aéroport |
| `/recherche` | GET | Résultats de la recherche |
| `/favoris` | GET | Liste des favoris |
| `/favoris/ajouter` | POST | Ajouter un favori |
| `/favoris/supprimer` | POST | Supprimer un favori |
| `/a-propos` | GET | À propos et FAQ |

## Les endpoints de l'API

Adresse de l'API : `https://opensky-network.org/api`

| Endpoint | Utilité |
|---|---|
| `/states/all` | Tous les avions en direct |
| `/flights/aircraft` | Les vols récents d'un avion |
| `/flights/arrival` | Les arrivées d'un aéroport |
| `/flights/departure` | Les départs d'un aéroport |

## Structure du projet

```
DataDex/
├── api/          appels à l'API, cache et token
├── data/         favoris enregistrés en JSON
├── datadex/      main.go, lance le serveur
├── handlers/     gère les pages du site
├── models/       structures (Avion, Vol)
├── static/       fichier CSS
├── templates/    pages HTML
├── utils/        recherche, filtres, pagination et favoris
└── go.mod
```

## Le cache

L'API OpenSky limite le nombre de requêtes.
Le site garde donc la liste des avions en mémoire pendant 60 secondes, et les vols d'un avion ou d'un aéroport pendant 10 minutes, pour ne pas appeler l'API à chaque page.

## Sources

- Vols : [OpenSky Network](https://opensky-network.org)
- Images satellite : Esri, Maxar, Earthstar Geographics
