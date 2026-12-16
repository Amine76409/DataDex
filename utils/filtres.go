package utils

import (
	"sort"
	"strconv"

	"datadex/models"
)

func Filtrer(avions []models.Avion, pays string, statut string, altMin int, altMax int, vitesseMin int) []models.Avion {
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
		if altMax > 0 && avion.Altitude > float64(altMax) {
			continue
		}
		if vitesseMin > 0 && avion.VitesseKmh() < float64(vitesseMin) {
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

func Trier(avions []models.Avion, tri string) {
	if tri == "altitude" {
		sort.Slice(avions, func(i, j int) bool {
			return avions[i].Altitude > avions[j].Altitude
		})
	}
	if tri == "vitesse" {
		sort.Slice(avions, func(i, j int) bool {
			return avions[i].Vitesse > avions[j].Vitesse
		})
	}
	if tri == "indicatif" {
		sort.Slice(avions, func(i, j int) bool {
			return avions[i].Indicatif < avions[j].Indicatif
		})
	}
}

func LireNombre(texte string) (int, string) {
	nombre, err := strconv.Atoi(texte)
	if err != nil || nombre <= 0 {
		return 0, ""
	}
	return nombre, strconv.Itoa(nombre)
}
