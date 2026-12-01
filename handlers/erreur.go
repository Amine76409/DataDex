package handlers

import (
	"bytes"
	"html/template"
	"net/http"
)

type pageErreur struct {
	Code    int
	Message string
}

func afficher(w http.ResponseWriter, code int, page string, donnees interface{}) {
	modele, err := template.ParseFiles("templates/header.html", "templates/footer.html", "templates/"+page)
	if err != nil {
		http.Error(w, "Erreur serveur : page introuvable", http.StatusInternalServerError)
		return
	}

	var tampon bytes.Buffer
	err = modele.ExecuteTemplate(&tampon, page, donnees)
	if err != nil {
		http.Error(w, "Erreur serveur : affichage impossible", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(code)
	tampon.WriteTo(w)
}

func Erreur(w http.ResponseWriter, code int, message string) {
	afficher(w, code, "erreur.html", pageErreur{Code: code, Message: message})
}
