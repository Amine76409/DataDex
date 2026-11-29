package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"datadex/models"
)

const urlOpenSky = "https://opensky-network.org/api/states/all?lamin=41&lomin=-5&lamax=51.5&lomax=10"

func RecupererAvions() ([]models.Avion, error) {
	requete, err := http.NewRequest("GET", urlOpenSky, nil)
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

	if reponse.StatusCode == 429 {
		return nil, fmt.Errorf("quota OpenSky dépassé")
	}
	if reponse.StatusCode != 200 {
		return nil, fmt.Errorf("erreur API, code %d", reponse.StatusCode)
	}

	var donnees models.ReponseOpenSky
	err = json.NewDecoder(reponse.Body).Decode(&donnees)
	if err != nil {
		return nil, fmt.Errorf("lecture du JSON impossible")
	}

	var avions []models.Avion
	for _, etat := range donnees.States {
		if len(etat) < 10 {
			continue
		}
		var avion models.Avion
		avion.Icao24 = texte(etat[0])
		avion.Indicatif = strings.TrimSpace(texte(etat[1]))
		avion.Pays = texte(etat[2])
		avion.Longitude = nombre(etat[5])
		avion.Latitude = nombre(etat[6])
		avion.Altitude = nombre(etat[7])
		avion.AuSol = booleen(etat[8])
		avion.Vitesse = nombre(etat[9])
		avions = append(avions, avion)
	}

	return avions, nil
}

func texte(valeur interface{}) string {
	t, ok := valeur.(string)
	if ok {
		return t
	}
	return ""
}

func nombre(valeur interface{}) float64 {
	n, ok := valeur.(float64)
	if ok {
		return n
	}
	return 0
}

func booleen(valeur interface{}) bool {
	b, ok := valeur.(bool)
	if ok {
		return b
	}
	return false
}
