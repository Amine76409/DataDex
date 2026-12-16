package handlers

import (
	"net/http"

	"datadex/api"
	"datadex/utils"
)

type pageAcceuil struct {
	Disponible bool
	Total      int
	EnVol      int
	AuSol      int
	NbPays     int
	PaysTop    string
	NbPaysTop  int
	MiseAJour  string
}

func Acceuil(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		Erreur(w, http.StatusNotFound, "Cette page n'existe pas.")
		return
	}

	var donnees pageAcceuil
	avions, err := api.ObtenirAvions()
	if err == nil {
		compteur := map[string]int{}
		for _, avion := range avions {
			if avion.AuSol {
				donnees.AuSol++
			} else {
				donnees.EnVol++
			}
			if avion.Pays != "" {
				compteur[avion.Pays]++
			}
		}

		for pays, nombre := range compteur {
			if nombre > donnees.NbPaysTop {
				donnees.PaysTop = pays
				donnees.NbPaysTop = nombre
			}
		}

		donnees.Disponible = true
		donnees.Total = len(avions)
		donnees.NbPays = len(utils.ListerPays(avions))
		donnees.MiseAJour = api.DerniereMiseAJour()
	}

	afficher(w, http.StatusOK, "acceuil.html", donnees)
}
