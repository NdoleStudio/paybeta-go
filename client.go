package paybeta

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

// Client is a Paybeta API client. Create one with New and reuse it across goroutines.
// Do not modify its service fields while requests are in flight.
type Client struct {
	httpClient *http.Client
	baseURL    string
	apiKey     string

	Cable        *CableService
	Wallet       *WalletService
	Transactions *TransactionService
}

// New constructs a client using production by default. Use WithBaseURL(SandboxBaseURL)
// for sandbox requests. The client never automatically retries requests or follows redirects.
func New(options ...Option) *Client {
	config := defaultClientConfig()
	for _, option := range options {
		if option != nil {
			option.apply(config)
		}
	}
	httpClient := *config.httpClient
	httpClient.CheckRedirect = func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}
	client := &Client{httpClient: &httpClient, baseURL: config.baseURL, apiKey: config.apiKey}
	client.Cable = &CableService{client: client}
	client.Wallet = &WalletService{client: client}
	client.Transactions = &TransactionService{client: client}
	return client
}

func (client *Client) newRequest(ctx context.Context, method, path string, body any) (*http.Request, error) {
	var reader io.Reader
	if body != nil {
		payload, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("paybeta: encode request: %w", err)
		}
		reader = bytes.NewReader(payload)
	}
	request, err := http.NewRequestWithContext(ctx, method, client.baseURL+path, reader)
	if err != nil {
		return nil, fmt.Errorf("paybeta: create request: %w", err)
	}
	request.Header.Set("Accept", "application/json")
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("User-Agent", "paybeta-go")
	if client.apiKey != "" {
		request.Header.Set("P-API-KEY", client.apiKey)
	}
	return request, nil
}

func (client *Client) do(request *http.Request) (*Response, error) {
	httpResponse, err := client.httpClient.Do(request)
	if err != nil {
		return nil, fmt.Errorf("paybeta: send request: %w", err)
	}
	defer func() { _ = httpResponse.Body.Close() }()

	response := &Response{HTTPResponse: httpResponse}
	response.Body, err = io.ReadAll(httpResponse.Body)
	if err != nil {
		return response, fmt.Errorf("paybeta: read response: %w", err)
	}
	return response, response.apiError()
}

func execute[T any](ctx context.Context, client *Client, method, path string, body any) (*APIResponse[T], *Response, error) {
	request, err := client.newRequest(ctx, method, path, body)
	if err != nil {
		return nil, nil, err
	}
	response, err := client.do(request)
	if err != nil {
		return nil, response, err
	}
	result := new(APIResponse[T])
	if err := json.Unmarshal(response.Body, result); err != nil {
		return nil, response, fmt.Errorf("paybeta: decode response: %w", err)
	}
	if result.Status == "" {
		return nil, response, fmt.Errorf("paybeta: response is missing status")
	}
	return result, response, nil
}
