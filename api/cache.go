package api

import (
	"sync"
	"time"

	"datadex/models"
)

const dureeCache = 60 * time.Second
const dureeCacheVols = 10 * time.Minute

type volsEnCache struct {
	vols []models.Vol
	date time.Time
}

var (
	avionsEnCache []models.Avion
	derniereMaj   time.Time
	verrouCache   sync.Mutex

	cacheVols  = map[string]volsEnCache{}
	verrouVols sync.Mutex
)

func ObtenirAvions() ([]models.Avion, error) {
	verrouCache.Lock()
	defer verrouCache.Unlock()

	if !derniereMaj.IsZero() && time.Since(derniereMaj) < dureeCache {
		return avionsEnCache, nil
	}

	avions, err := RecupererAvions() 
	if err != nil {
		if !derniereMaj.IsZero() {
			return avionsEnCache, nil
		}
		return nil, err
	}

	avionsEnCache = avions
	derniereMaj = time.Now()
	return avions, nil
}

func lireCacheVols(cle string) ([]models.Vol, bool) {
	verrouVols.Lock()
	defer verrouVols.Unlock()

	entree, existe := cacheVols[cle]
	if existe && time.Since(entree.date) < dureeCacheVols {
		return entree.vols, true
	}
	return nil, false
}

func ecrireCacheVols(cle string, vols []models.Vol) {
	verrouVols.Lock()
	defer verrouVols.Unlock()

	cacheVols[cle] = volsEnCache{vols: vols, date: time.Now()}
}

func DerniereMiseAJour() string {
	verrouCache.Lock()
	defer verrouCache.Unlock()

	if derniereMaj.IsZero() {
		return "?"
	}
	return derniereMaj.Format("15:04:05")
}
