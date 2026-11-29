package utils

import (
	"sort"

	"datadex/models"
)

func Filtrer(avions []models.Avion, pays string, statut string, altMin int) []models.Avion {
	var resultat []models.Avion
	for _, avion := range avions {
		if pays != "" && avion.Pays != pays {
			continue
		}
		if statut == "vol" && avion.AuSol {
			continue
		}
		if statut == "sol" && !avion.AuSol {
			continue
		}
		if altMin > 0 && avion.Altitude < float64(altMin) {
			continue
		}
		resultat = append(resultat, avion)
	}
	return resultat
}

func ListerPays(avions []models.Avion) []string {
	dejaVu := map[string]bool{}
	var liste []string
	for _, avion := range avions {
		if avion.Pays != "" && !dejaVu[avion.Pays] {
			dejaVu[avion.Pays] = true
			liste = append(liste, avion.Pays)
		}
	}
	sort.Strings(liste)
	return liste
}
