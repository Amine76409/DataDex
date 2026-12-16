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

func AjouterFavori(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		Erreur(w, http.StatusMethodNotAllowed, "Cette action doit passer par un formulaire.")
		return
	}

	icao24 := strings.ToLower(strings.TrimSpace(r.FormValue("icao24")))
	indicatif := strings.TrimSpace(r.FormValue("indicatif"))
	pays := strings.TrimSpace(r.FormValue("pays"))

	if !identifiantValide(icao24) || len(indicatif) > 20 || len(pays) > 60 {
		Erreur(w, http.StatusBadRequest, "Avion invalide, impossible de l'ajouter aux favoris.")
		return
	}

	favori := models.Avion{Icao24: icao24, Indicatif: indicatif, Pays: pays}
	err := utils.AjouterFavori(favori)
	if err != nil {
		Erreur(w, http.StatusInternalServerError, "Impossible d'enregistrer le favori.")
		return
	}

	http.Redirect(w, r, adresseRetour(r), http.StatusSeeOther)
}

func SupprimerFavori(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		Erreur(w, http.StatusMethodNotAllowed, "Cette action doit passer par un formulaire.")
		return
	}

	icao24 := strings.ToLower(strings.TrimSpace(r.FormValue("icao24")))
	if !identifiantValide(icao24) {
		Erreur(w, http.StatusBadRequest, "Avion invalide, impossible de le supprimer.")
		return
	}

	err := utils.SupprimerFavori(icao24)
	if err != nil {
		Erreur(w, http.StatusInternalServerError, "Impossible de modifier la liste des favoris.")
		return
	}

	http.Redirect(w, r, adresseRetour(r), http.StatusSeeOther)
}

func adresseRetour(r *http.Request) string {
	retour := r.FormValue("retour")
	if strings.HasPrefix(retour, "/avion/") && identifiantValide(strings.TrimPrefix(retour, "/avion/")) {
		return retour
	}
	return "/favoris"
}
