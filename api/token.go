package api

import (
	"encoding/json"
	"net/http"
	"net/url"
	"os"
	"sync"
	"time"
)

const urlToken = "https://auth.opensky-network.org/auth/realms/opensky-network/protocol/openid-connect/token"

type identifiants struct {
	ClientID     string `json:"client_id"`
	ClientSecret string `json:"client_secret"`
}

type reponseToken struct {
	AccessToken string `json:"access_token"`
	ExpiresIn   int    `json:"expires_in"`
}

var (
	tokenActuel     string
	tokenExpiration time.Time
	verrouToken     sync.Mutex
)

func RecupererToken() string {
	verrouToken.Lock()
	defer verrouToken.Unlock()

	if tokenActuel != "" && time.Now().Before(tokenExpiration) {
		return tokenActuel
	}

	contenu, err := os.ReadFile("credentials.json")
	if err != nil {
		return ""
	}

	var ids identifiants
	err = json.Unmarshal(contenu, &ids)
	if err != nil {
		return ""
	}

	formulaire := url.Values{}
	formulaire.Set("grant_type", "client_credentials")
	formulaire.Set("client_id", ids.ClientID)
	formulaire.Set("client_secret", ids.ClientSecret)

	reponse, err := http.PostForm(urlToken, formulaire)
	if err != nil {
		return ""
	}
	defer reponse.Body.Close()

	if reponse.StatusCode != 200 {
		return ""
	}

	var token reponseToken
	err = json.NewDecoder(reponse.Body).Decode(&token)
	if err != nil {
		return ""
	}

	tokenActuel = token.AccessToken
	tokenExpiration = time.Now().Add(time.Duration(token.ExpiresIn-60) * time.Second)
	return tokenActuel
}
