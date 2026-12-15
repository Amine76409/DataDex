package utils

import (
	"strconv"

	"datadex/models"
)

func LireLimite(texte string) int {
	nombre, err := strconv.Atoi(texte)
	if err != nil || (nombre != 10 && nombre != 20 && nombre != 30) {
		return 20
	}
	return nombre
}

func LirePage(texte string) int {
	nombre, err := strconv.Atoi(texte)
	if err != nil || nombre < 1 {
		return 1
	}
	return nombre
}

func Paginer(avions []models.Avion, page int, limite int) ([]models.Avion, int, int) {
	total := len(avions)

	totalPages := (total + limite - 1) / limite
	if totalPages == 0 {
		totalPages = 1
	}

	if page > totalPages {
		page = totalPages
	}

	debut := (page - 1) * limite
	fin := debut + limite
	if fin > total {
		fin = total
	}

	return avions[debut:fin], page, totalPages
}

func PaginerVols(vols []models.Vol, page int, limite int) ([]models.Vol, int, int) {
	total := len(vols)

	totalPages := (total + limite - 1) / limite
	if totalPages == 0 {
		totalPages = 1
	}

	if page > totalPages {
		page = totalPages
	}

	debut := (page - 1) * limite
	fin := debut + limite
	if fin > total {
		fin = total
	}

	return vols[debut:fin], page, totalPages
}
