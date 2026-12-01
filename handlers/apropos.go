package handlers

import "net/http"

func Apropos(w http.ResponseWriter, r *http.Request) {
	afficher(w, http.StatusOK, "apropos.html", nil)
}
