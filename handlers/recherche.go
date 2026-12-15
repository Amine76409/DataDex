package handlers

import (
	"net/http"
	"strings"

	"datadex/api"
	"datadex/models"
	"datadex/utils"
)

type pageRecherche struct {
	Recherche      string
	Avions         []models.Avion
	Total          int
	Page           int
	PagePrecedente int
	PageSuivante   int
	TotalPages     int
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
		resultats := utils.Rechercher(avions, mot)
		page := utils.LirePage(r.URL.Query().Get("page"))
		avionsDeLaPage, page, totalPages := utils.Paginer(resultats, page, 20)

		donnees.Avions = avionsDeLaPage
		donnees.Total = len(resultats)
		donnees.Page = page
		donnees.PagePrecedente = page - 1
		donnees.PageSuivante = page + 1
		donnees.TotalPages = totalPages
	}

	afficher(w, http.StatusOK, "recherche.html", donnees)
}
