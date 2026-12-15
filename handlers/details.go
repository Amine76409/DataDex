package handlers

import (
	"net/http"
	"strings"

	"datadex/api"
	"datadex/models"
	"datadex/utils"
)

type pageDetails struct {
	Avion      models.Avion
	Vols       []models.Vol
	ErreurVols string
	EstFavori  bool
	NonVisible bool
}

func identifiantValide(icao24 string) bool {
	if len(icao24) != 6 {
		return false
	}
	for _, lettre := range icao24 {
		chiffre := lettre >= '0' && lettre <= '9'
		hexa := lettre >= 'a' && lettre <= 'f'
		if !chiffre && !hexa {
			return false
		}
	}
	return true
}

func Details(w http.ResponseWriter, r *http.Request) {
	icao24 := strings.ToLower(strings.TrimPrefix(r.URL.Path, "/avion/"))
	if !identifiantValide(icao24) {
		Erreur(w, http.StatusNotFound, "Identifiant d'avion invalide.")
		return
	}

	avions, err := api.ObtenirAvions()
	if err != nil {
		Erreur(w, http.StatusBadGateway, err.Error())
		return
	}

	var donnees pageDetails
	trouve := false
	for _, avion := range avions {
		if avion.Icao24 == icao24 {
			donnees.Avion = avion
			trouve = true
			break
		}
	}
	if !trouve {
		favori, estFavori := utils.TrouverFavori(icao24)
		if !estFavori {
			Erreur(w, http.StatusNotFound, "Cet avion n'est plus visible. Il a peut-être atterri.")
			return
		}
		donnees.Avion = favori
		donnees.NonVisible = true
	}

	donnees.EstFavori = utils.IdsFavoris()[icao24]

	vols, err := api.ObtenirVolsAvion(icao24)
	if err != nil {
		donnees.ErreurVols = err.Error()
	} else {
		donnees.Vols = vols
	}

	afficher(w, http.StatusOK, "detail.html", donnees)
}
