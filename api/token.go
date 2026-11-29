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
