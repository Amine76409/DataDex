package main 

import (
	"fmt"
	"net/http"

	"datadex/handlers"
)

func main() {
	http.HandleFunc("/", handlers.Acceuil)
	http.HandleFunc("/vols", handlers.Vols)
	http.HandleFunc("/avion/", handlers.Details)
	http.HandleFunc("/carte", handlers.Carte)
	http.HandleFunc("/aeroport", handlers.Aeroport)
	http.HandleFunc("/recherche", handlers.Recherche)
	http.HandleFunc("/favoris", handlers.Favoris)
	http.HandleFunc("/favoris/ajouter", handlers.AjouterFavori)
	http.HandleFunc("/favoris/supprimer", handlers.SupprimerFavori)
	http.HandleFunc("/a-propos", handlers.Apropos)
	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

	fmt.Println("Serveur lancé sur http://localhost:8080")
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		fmt.Println("Erreur :", err)
	}
}
