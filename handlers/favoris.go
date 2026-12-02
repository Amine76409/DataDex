package handlers

import (
	"net/http"
	"strings"

	"datadex/models"
	"datadex/utils"
)

type pageFavoris struct {
	Favoris []models.Avion
}

func Favoris(w http.ResponseWriter, r *http.Request) {
	favoris, err := utils.LireFavoris()
	if err != nil {
		Erreur(w, http.StatusInternalServerError, "Impossible de lire la liste des favoris.")
		return
	}
	afficher(w, http.StatusOK, "favoris.html", pageFavoris{Favoris: favoris})
}

