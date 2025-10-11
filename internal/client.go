package internal

import (
	"net/http"
	"time"
)

// Client -
type Client struct {
	cache      Cache
	httpClient http.Client
}

// NewClient -
func NewClient(timeout, cacheInterval time.Duration) Client {
	return Client{
		cache: NewCache(cacheInterval),
		httpClient: http.Client{
			Timeout: timeout,
		},
	}
}
