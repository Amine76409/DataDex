package utils

import (
	"encoding/json"
	"os"
	"strings"
	"sync"

	"datadex/models"
)

const fichierFavoris = "data/favoris.json"

var verrouFavoris sync.Mutex

func LireFavoris() ([]models.Avion, error) {
	verrouFavoris.Lock()
	defer verrouFavoris.Unlock()

	return lireFichier()
}

func AjouterFavori(favori models.Avion) error {
	verrouFavoris.Lock()
	defer verrouFavoris.Unlock()

	favoris, err := lireFichier()
	if err != nil {
		return err
	}

	for _, existant := range favoris {
		if existant.Icao24 == favori.Icao24 {
			return nil
		}
	}

	favoris = append(favoris, favori)
	return ecrireFichier(favoris)
}