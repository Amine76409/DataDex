package handlers

import (
	"net/http"
	"strconv"

	"datadex/api"
	"datadex/models"
	"datadex/utils"
)

type pageVols struct {
	Avions         []models.Avion
	Total          int
	Page           int
	PagePrecedente int
	PageSuivante   int
	TotalPages     int
	Limit          int
	FiltrePays     string
	FiltreStatut   string
	FiltreAltMin   string
	ListePays      []string
}

