package handlers

import (
	"net/http"
	"strings"

	"datadex/api"
	"datadex/models"
	"datadex/utils"
)

type pageAeroport struct {
	Code           string
	Type           string
	Vols           []models.Vol
	Erreur         string
	Total          int
	Page           int
	PagePrecedente int
	PageSuivante   int
	TotalPages     int
}

func codeValide(code string) bool {
	if len(code) != 4 {
		return false
	}
	for _, lettre := range code {
		chiffre := lettre >= '0' && lettre <= '9'
		majuscule := lettre >= 'A' && lettre <= 'Z'
		if !chiffre && !majuscule {
			return false
		}
	}
	return true
}

func Aeroport(w http.ResponseWriter, r *http.Request) {
	code := strings.ToUpper(strings.TrimSpace(r.URL.Query().Get("code")))
	sens := r.URL.Query().Get("type")
	if sens != "depart" {
		sens = "arrivee"
	}

	donnees := pageAeroport{Code: code, Type: sens}

	if code == "" {
		afficher(w, http.StatusOK, "aeroport.html", donnees)
		return
	}

	if !codeValide(code) {
		donnees.Erreur = "Code d'aéroport invalide : il faut 4 caractères, par exemple LFML."
		afficher(w, http.StatusBadRequest, "aeroport.html", donnees)
		return
	}

	vols, err := api.ObtenirVolsAeroport(code, sens)
	if err != nil {
		Erreur(w, http.StatusBadGateway, err.Error())
		return
	}

	page := utils.LirePage(r.URL.Query().Get("page"))
	volsDeLaPage, page, totalPages := utils.PaginerVols(vols, page, 20)

	donnees.Vols = volsDeLaPage
	donnees.Total = len(vols)
	donnees.Page = page
	donnees.PagePrecedente = page - 1
	donnees.PageSuivante = page + 1
	donnees.TotalPages = totalPages
	afficher(w, http.StatusOK, "aeroport.html", donnees)
}
