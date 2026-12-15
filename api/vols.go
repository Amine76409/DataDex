package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"datadex/models"
)

const urlVolsOpenSky = "https://opensky-network.org/api/flights/"

func ObtenirVolsAvion(icao24 string) ([]models.Vol, error) {
	return recupererVols("aircraft", "icao24", icao24)
}

func ObtenirVolsAeroport(code string, sens string) ([]models.Vol, error) {
	chemin := "arrival"
	if sens == "depart" {
		chemin = "departure"
	}
	return recupererVols(chemin, "airport", code)
}

func recupererVols(chemin string, parametre string, valeur string) ([]models.Vol, error) {
	cle := chemin + "-" + valeur
	volsCache, trouve := lireCacheVols(cle)
	if trouve {
		return volsCache, nil
	}

	fin := time.Now().Unix()
	debut := fin - 2*24*60*60
	adresse := fmt.Sprintf("%s%s?%s=%s&begin=%d&end=%d", urlVolsOpenSky, chemin, parametre, valeur, debut, fin)

	requete, err := http.NewRequest("GET", adresse, nil)
	if err != nil {
		return nil, fmt.Errorf("requête impossible")
	}

	token := RecupererToken()
	if token != "" {
		requete.Header.Set("Authorization", "Bearer "+token)
	}

	client := http.Client{Timeout: 10 * time.Second}
	reponse, err := client.Do(requete)
	if err != nil {
		return nil, fmt.Errorf("API injoignable")
	}
	defer reponse.Body.Close()

	if reponse.StatusCode == 404 {
		return []models.Vol{}, nil
	}
	if reponse.StatusCode == 429 {
		return nil, fmt.Errorf("quota OpenSky dépassé")
	}
	if reponse.StatusCode != 200 {
		return nil, fmt.Errorf("erreur API, code %d", reponse.StatusCode)
	}

	var vols []models.Vol
	err = json.NewDecoder(reponse.Body).Decode(&vols)
	if err != nil {
		return nil, fmt.Errorf("lecture du JSON impossible")
	}

	for i := range vols {
		vols[i].Indicatif = strings.TrimSpace(vols[i].Indicatif)
	}

	ecrireCacheVols(cle, vols)
	return vols, nil
}
