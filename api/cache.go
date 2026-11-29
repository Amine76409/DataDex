package api

import (
	"sync"
	"time"

	"datadex/models"
)

const dureeCache = 60 * time.Second

var (
	avionsEnCache []models.Avion
	derniereMaj   time.Time
	verrouCache   sync.Mutex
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
