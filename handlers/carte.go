package handlers

import (
	"fmt"
	"hash/fnv"
	"math"
	"net/http"

	"datadex/api"
	"datadex/utils"
)

const tailleMonde = 1024.0
const urlCarte = "https://server.arcgisonline.com/ArcGIS/rest/services/"

type zone struct {
	Code    string
	Nom     string
	X       float64
	Y       float64
	Largeur float64
	Hauteur float64
	Zoom    int
}

var zones = []zone{
	{"monde", "Monde", 0, 80, 1024, 660, 3},
	{"france", "France", 485, 340, 68, 44, 7},
	{"europe", "Europe", 401, 229, 279, 180, 5},
	{"amerique-nord", "Amérique du Nord", 85, 286, 305, 197, 5},
	{"amerique-sud", "Amérique du Sud", 163, 475, 357, 230, 4},
	{"afrique", "Afrique", 387, 398, 351, 226, 4},
	{"asie", "Asie", 640, 324, 336, 217, 4},
	{"oceanie", "Océanie", 782, 512, 242, 156, 5},
}

type tuile struct {
	Satellite string
	Noms      string
	X         float64
	Y         float64
}

type pointCarte struct {
	Icao24  string
	Nom     string
	X       float64
	Y       float64
	Cap     float64
	AuSol   bool
	Couleur int
}

const nombreCouleurs = 6

// couleurAvion donne une couleur "aléatoire" entre 0 et 5, calculée à partir
// de l'identifiant de l'avion : il garde donc la même couleur à chaque rechargement.
func couleurAvion(icao24 string) int {
	h := fnv.New32a()
	h.Write([]byte(icao24))
	return int(h.Sum32() % nombreCouleurs)
}

type pageCarte struct {
	Zones        []zone
	Zone         zone
	Tuiles       []tuile
	TailleTuile  float64
	Echelle      float64
	Points       []pointCarte
	Total        int
	EnVol        int
	AuSol        int
	MiseAJour    string
	ListePays    []string
	FiltrePays   string
	FiltreStatut string
}

func choisirZone(code string) zone {
	for _, z := range zones {
		if z.Code == code {
			return z
		}
	}
	return zones[0]
}

func convertir(longitude float64, latitude float64) (float64, float64) {
	angle := latitude * math.Pi / 180
	x := (longitude + 180) / 360 * tailleMonde
	y := (1 - math.Log(math.Tan(angle)+1/math.Cos(angle))/math.Pi) / 2 * tailleMonde
	return x, y
}

func creerTuiles(z zone, taille float64) []tuile {
	var tuiles []tuile
	for ligne := int(z.Y / taille); float64(ligne)*taille < z.Y+z.Hauteur; ligne++ {
		for colonne := int(z.X / taille); float64(colonne)*taille < z.X+z.Largeur; colonne++ {
			fin := fmt.Sprintf("/MapServer/tile/%d/%d/%d", z.Zoom, ligne, colonne)
			tuiles = append(tuiles, tuile{
				Satellite: urlCarte + "World_Imagery" + fin,
				Noms:      urlCarte + "Reference/World_Boundaries_and_Places" + fin,
				X:         float64(colonne) * taille,
				Y:         float64(ligne) * taille,
			})
		}
	}
	return tuiles
}

func Carte(w http.ResponseWriter, r *http.Request) {
	avions, err := api.ObtenirAvions()
	if err != nil {
		Erreur(w, http.StatusBadGateway, err.Error())
		return
	}

	z := choisirZone(r.URL.Query().Get("zone"))
	pays := r.URL.Query().Get("pays")
	statut := r.URL.Query().Get("statut")
	if statut != "vol" && statut != "sol" {
		statut = ""
	}
	listePays := utils.ListerPays(avions)
	avions = utils.Filtrer(avions, pays, statut, 0, 0, 0)
	taille := tailleMonde / math.Pow(2, float64(z.Zoom))

	var points []pointCarte
	enVol, auSol := 0, 0
	for _, avion := range avions {
		if avion.Latitude == 0 {
			continue
		}

		x, y := convertir(avion.Longitude, avion.Latitude)
		if x < z.X || x > z.X+z.Largeur || y < z.Y || y > z.Y+z.Hauteur {
			continue
		}

		nom := avion.Indicatif
		if nom == "" {
			nom = "Inconnu"
		}
		if avion.AuSol {
			auSol++
		} else {
			enVol++
		}
		points = append(points, pointCarte{
			Icao24:  avion.Icao24,
			Nom:     nom,
			X:       x,
			Y:       y,
			Cap:     avion.Cap,
			AuSol:   avion.AuSol,
			Couleur: couleurAvion(avion.Icao24),
		})
	}

	echelle := z.Largeur / 2200
	if z.Code == "monde" {
		echelle = z.Largeur / 3000
	}

	donnees := pageCarte{
		Zones:        zones,
		Zone:         z,
		Tuiles:       creerTuiles(z, taille),
		TailleTuile:  taille * 1.01,
		Echelle:      echelle,
		Points:       points,
		Total:        len(points),
		EnVol:        enVol,
		AuSol:        auSol,
		MiseAJour:    api.DerniereMiseAJour(),
		ListePays:    listePays,
		FiltrePays:   pays,
		FiltreStatut: statut,
	}

	w.Header().Set("Refresh", "60")
	afficher(w, http.StatusOK, "carte.html", donnees)
}
