package paybeta

import (
	"net/http"
	"time"
)

const (
	// ProductionBaseURL is the live Paybeta API.
	ProductionBaseURL = "https://api.paybeta.ng"
	// SandboxBaseURL is the Paybeta test environment.
	SandboxBaseURL = "https://api.sandbox.paybeta.ng"
)

type clientConfig struct {
	httpClient *http.Client
	baseURL    string
	apiKey     string
}

func defaultClientConfig() *clientConfig {
	return &clientConfig{
		httpClient: &http.Client{Timeout: 60 * time.Second},
		baseURL:    ProductionBaseURL,
	}
}
