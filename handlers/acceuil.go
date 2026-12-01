package handlers

import "net/http"

func Acceuil(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		Erreur(w, http.StatusNotFound, "Cette page n'existe pas.")
		return
	}
	afficher(w, http.StatusOK, "acceuil.html", nil)
}
