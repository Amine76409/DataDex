package utils

import (
	"strings"

	"datadex/models"
)

func Rechercher(avions []models.Avion, mot string) []models.Avion {
	mot = strings.ToLower(strings.TrimSpace(mot))

	var resultat []models.Avion
	for _, avion := range avions {
		indicatif := strings.ToLower(avion.Indicatif)
		pays := strings.ToLower(avion.Pays)
		if strings.Contains(indicatif, mot) || strings.Contains(pays, mot) || strings.Contains(avion.Icao24, mot) {
			resultat = append(resultat, avion)
		}
	}
	return resultat
}
