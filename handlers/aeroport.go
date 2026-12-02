package handlers

import (
	"net/http"
	"strings"

	"datadex/api"
	"datadex/models"
)

type pageAeroport struct {
	Code string
	Type string
	Vols []models.Vol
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
		Erreur(w, http.StatusBadRequest, "Code d'aéroport invalide : il faut 4 caractères, par exemple LFML.")
		return
	}

	vols, err := api.ObtenirVolsAeroport(code, sens)
	if err != nil {
		Erreur(w, http.StatusBadGateway, err.Error())
		return
	}

	donnees.Vols = vols
	afficher(w, http.StatusOK, "aeroport.html", donnees)
}
