package handlers

import (
	"net/http"
	"strconv"

	"datadex/api"
	"datadex/models"
	"datadex/utils"
)

type pageVols struct {
	Avions         []models.Avion
	Total          int
	Page           int
	PagePrecedente int
	PageSuivante   int
	TotalPages     int
	Limit          int
	FiltrePays     string
	FiltreStatut   string
	FiltreAltMin   string
	ListePays      []string
}

func Vols(w http.ResponseWriter, r *http.Request) {
	avions, err := api.ObtenirAvions()
	if err != nil {
		Erreur(w, http.StatusBadGateway, err.Error())
		return
	}

	parametres := r.URL.Query()
	pays := parametres.Get("pays")
	statut := parametres.Get("statut")
	limite := utils.LireLimite(parametres.Get("limit"))
	page := utils.LirePage(parametres.Get("page"))

	if statut != "vol" && statut != "sol" {
		statut = ""
	}

	altMin := 0
	altMinTexte := ""
	nombre, err := strconv.Atoi(parametres.Get("altmin"))
	if err == nil && nombre > 0 {
		altMin = nombre
		altMinTexte = strconv.Itoa(nombre)
	}

	filtres := utils.Filtrer(avions, pays, statut, altMin)
	avionsDeLaPage, page, totalPages := utils.Paginer(filtres, page, limite)

	donnees := pageVols{
		Avions:         avionsDeLaPage,
		Total:          len(filtres),
		Page:           page,
		PagePrecedente: page - 1,
		PageSuivante:   page + 1,
		TotalPages:     totalPages,
		Limit:          limite,
		FiltrePays:     pays,
		FiltreStatut:   statut,
		FiltreAltMin:   altMinTexte,
		ListePays:      utils.ListerPays(avions),
	}
	afficher(w, http.StatusOK, "vols.html", donnees)
}
