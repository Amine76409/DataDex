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

func SupprimerFavori(icao24 string) error {
	verrouFavoris.Lock()
	defer verrouFavoris.Unlock()

	favoris, err := lireFichier()
	if err != nil {
		return err
	}

	var restants []models.Avion
	for _, favori := range favoris {
		if favori.Icao24 != icao24 {
			restants = append(restants, favori)
		}
	}
	return ecrireFichier(restants)
}

func lireFichier() ([]models.Avion, error) {
	contenu, err := os.ReadFile(fichierFavoris)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(string(contenu)) == "" {
		return nil, nil
	}

	var favoris []models.Avion
	err = json.Unmarshal(contenu, &favoris)
	if err != nil {
		return nil, err
	}
	return favoris, nil
}

func ecrireFichier(favoris []models.Avion) error {
	if favoris == nil {
		favoris = []models.Avion{}
	}

	contenu, err := json.MarshalIndent(favoris, "", "  ")
	if err != nil {
		return err
	}

	err = os.MkdirAll("data", 0755)
	if err != nil {
		return err
	}
	return os.WriteFile(fichierFavoris, contenu, 0644)
}

func IdsFavoris() map[string]bool {
	ids := map[string]bool{}
	favoris, err := LireFavoris()
	if err != nil {
		return ids
	}
	for _, favori := range favoris {
		ids[favori.Icao24] = true
	}
	return ids
}

func TrouverFavori(icao24 string) (models.Avion, bool) {
	favoris, err := LireFavoris()
	if err != nil {
		return models.Avion{}, false
	}
	for _, favori := range favoris {
		if favori.Icao24 == icao24 {
			return favori, true
		}
	}
	return models.Avion{}, false
}
