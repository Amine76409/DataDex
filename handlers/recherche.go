package handlers

import (
	"net/http"
	"strings"

	"datadex/api"
	"datadex/models"
	"datadex/utils"
)

type pageRecherche struct {
	Recherche string
	Avions    []models.Avion
	Total     int
}

func Recherche(w http.ResponseWriter, r *http.Request) {
	mot := strings.TrimSpace(r.URL.Query().Get("q"))
	donnees := pageRecherche{Recherche: mot}

	if mot != "" {
		avions, err := api.ObtenirAvions()
		if err != nil {
			Erreur(w, http.StatusBadGateway, err.Error())
			return
		}
		donnees.Avions = utils.Rechercher(avions, mot)
		donnees.Total = len(donnees.Avions)
	}

	afficher(w, http.StatusOK, "recherche.html", donnees)
}
