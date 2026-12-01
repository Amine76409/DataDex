package handlers

import (
	"net/http"
	"strings"

	"datadex/api"
	"datadex/models"
)

type pageDetails struct {
	Avion      models.Avion
	Vols       []models.Vol
	ErreurVols string 
}

func identifiantValide(icao24 string) bool {
	if len(icao24) != 6 {
		return false
	}
	for _, lettre := range icao24 {
		chiffre := lettre >= '0' && lettre <= '9'
		hexa := lettre >= 'a' && lettre <= 'f'
		if !chiffre && !hexa {
			return false
		}
	}
	return true
}
