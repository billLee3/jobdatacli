package museapi

import (
	"net/http"
	"time"
)

type Client struct {
	//cache
	httpClient http.Client
	//datastore
}

// Constructor
func NewClient(timeout time.Duration) Client {
	return Client{
		httpClient: http.Client{
			Timeout: timeout,
		},
	}
}
