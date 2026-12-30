package paybeta

import (
	"net/http"
	"strings"
)

// Option configures a Client.
type Option interface {
	apply(*clientConfig)
}

type clientOptionFunc func(*clientConfig)

func (option clientOptionFunc) apply(config *clientConfig) {
	option(config)
}

// WithAPIKey sets the P-API-KEY header on requests, including wallet requests.
// An empty key omits the header.
func WithAPIKey(apiKey string) Option {
	return clientOptionFunc(func(config *clientConfig) {
		config.apiKey = apiKey
	})
}

// WithBaseURL overrides the API base URL, without /v2. Trailing slashes are removed.
// An empty URL leaves the default unchanged.
func WithBaseURL(baseURL string) Option {
	return clientOptionFunc(func(config *clientConfig) {
		if baseURL != "" {
			config.baseURL = strings.TrimRight(baseURL, "/")
		}
	})
}

// WithHTTPClient supplies a custom transport and timeout. Nil leaves the default
// unchanged. The client is copied, not modified; redirects are always disabled.
// Custom transports must not retry purchases automatically.
func WithHTTPClient(httpClient *http.Client) Option {
	return clientOptionFunc(func(config *clientConfig) {
		if httpClient != nil {
			config.httpClient = httpClient
		}
	})
}
