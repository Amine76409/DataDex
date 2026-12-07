package handlers

import (
	"net/http"

	"datadex/api"
)

const (
	latMin = 41.0
	latMax = 51.5
	lonMin = -5.0
	lonMax = 10.0
)

type pointCarte struct {
	Icao24 string
	Nom    string
	X      float64
	Y      float64
}

type pageCarte struct {
	Points []pointCarte
	Total  int
}

func Carte(w http.ResponseWriter, r *http.Request) {
	avions, err := api.ObtenirAvions()
	if err != nil {
		Erreur(w, http.StatusBadGateway, err.Error())
		return
	}

	var points []pointCarte
	for _, avion := range avions {
		if avion.AuSol || avion.Latitude == 0 {
			continue
		}

		nom := avion.Indicatif
		if nom == "" {
			nom = "Inconnu"
		}

		x := (avion.Longitude - lonMin) / (lonMax - lonMin) * 100
		y := (latMax - avion.Latitude) / (latMax - latMin) * 100
		points = append(points, pointCarte{Icao24: avion.Icao24, Nom: nom, X: x, Y: y})
	}

	w.Header().Set("Refresh", "60")
	afficher(w, http.StatusOK, "carte.html", pageCarte{Points: points, Total: len(points)})
}
