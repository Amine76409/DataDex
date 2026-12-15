package models

import "time"

type Avion struct {
	Icao24    string  `json:"icao24"`
	Indicatif string  `json:"indicatif"`
	Pays      string  `json:"pays"`
	Longitude float64 `json:"longitude"`
	Latitude  float64 `json:"latitude"`
	Altitude  float64 `json:"altitude"`
	Vitesse   float64 `json:"vitesse"`
	Cap       float64 `json:"cap"`
	AuSol     bool    `json:"au_sol"`
}

type ReponseOpenSky struct {
	Time   int64           `json:"time"`
	States [][]interface{} `json:"states"`
}

type Vol struct {
	Icao24    string `json:"icao24"`
	Indicatif string `json:"callsign"`
	Depart    string `json:"estDepartureAirport"`
	Arrivee   string `json:"estArrivalAirport"`
	DebutVol  int64  `json:"firstSeen"`
	FinVol    int64  `json:"lastSeen"`
}

func (a Avion) VitesseKmh() float64 {
	return a.Vitesse * 3.6
}

func heure(secondes int64) string {
	if secondes == 0 {
		return "?"
	}
	return time.Unix(secondes, 0).Format("02/01 15:04")
}

func (v Vol) HeureDepart() string {
	return heure(v.DebutVol)
}

func (v Vol) HeureArrivee() string {
	return heure(v.FinVol)
}
