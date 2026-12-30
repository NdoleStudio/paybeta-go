# paybeta-go

[![CI](https://github.com/NdoleStudio/paybeta-go/actions/workflows/main.yml/badge.svg)](https://github.com/NdoleStudio/paybeta-go/actions/workflows/main.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/NdoleStudio/paybeta-go.svg)](https://pkg.go.dev/github.com/NdoleStudio/paybeta-go)
[![Code coverage](https://img.shields.io/codecov/c/github/NdoleStudio/paybeta-go/main)](https://app.codecov.io/gh/NdoleStudio/paybeta-go)
[![License](https://img.shields.io/github/license/NdoleStudio/paybeta-go)](LICENSE)

This package provides a Go API client for the [Paybeta API](https://docs.paybeta.ng/), with typed responses, context cancellation, configurable HTTP clients, and no external dependencies.

## Installation

`paybeta-go` requires **Go 1.26 or later**:

```shell
go get github.com/NdoleStudio/paybeta-go
```

## Implemented

- **Cable TV**
  - [`GET /v2/cable/providers`](https://docs.paybeta.ng/cable-tv-get-providers): List cable TV providers.
  - [`POST /v2/cable/bouquet`](https://docs.paybeta.ng/cable-tv-get-bouquet): List bouquets for a cable TV provider.
  - [`POST /v2/cable/validate`](https://docs.paybeta.ng/cable-tv-validate-account): Validate a cable TV account.
  - [`POST /v2/cable/purchase`](https://docs.paybeta.ng/cable-tv-payment): Pay for a cable TV subscription.
- **Wallet**
  - [`GET /v2/wallet/balance`](https://docs.paybeta.ng/wallet-balance): Retrieve the wallet balance.
- **Transactions**
  - [`POST /v2/transaction/query`](https://docs.paybeta.ng/transaction-query): Query a purchase by its original reference.

## Usage

### Initializing the client

Create a client with `New()` and reuse it across goroutines:

```go
package main

import (
	"net/http"
	"os"
	"time"

	"github.com/NdoleStudio/paybeta-go"
)

func main() {
	client := paybeta.New(
		paybeta.WithAPIKey(os.Getenv("PAYBETA_API_KEY")),
		paybeta.WithHTTPClient(&http.Client{Timeout: 60 * time.Second}),
	)
	_ = client
}
```

The client defaults to `https://api.paybeta.ng`. Use `WithBaseURL(paybeta.SandboxBaseURL)` for sandbox requests; the base URL must not include `/v2`. API keys are sent in the `P-API-KEY` header and should come from server-side configuration.

A supplied HTTP client is copied without changing the original. The SDK never automatically retries requests or follows redirects; custom transports must also avoid retrying purchases.

### Error handling

Every method returns `(typedResult, rawResponse, error)`. Non-2xx HTTP responses and envelopes with `status: "failed"` return `*paybeta.APIError`. Network, cancellation, and decoding errors retain their causes for `errors.Is` and `errors.As`. `Response.Body` contains the raw bytes; the underlying HTTP body has already been read and closed.

```go
result, response, err := client.Transactions.Query(ctx, reference)
if err != nil {
	var apiError *paybeta.APIError
	if errors.As(err, &apiError) {
		log.Printf("HTTP %d, code %q: %s",
			apiError.HTTPStatusCode, apiError.Code, apiError.Message)
	}
	if errors.Is(err, context.DeadlineExceeded) {
		log.Print("Request deadline exceeded")
	}
	if response != nil {
		log.Printf("Response status: %d", response.HTTPResponse.StatusCode)
	}
	return
}
log.Printf("Status: %s; code: %s", result.Status, result.Code)
```

This snippet assumes an initialized `client`, `ctx`, and purchase `reference`, and imports `context`, `errors`, and `log` alongside `paybeta`.

**A nil error does not mean a purchase completed.** Only `StatusSuccessful` confirms purchase success. Pending, unknown, and future statuses remain unchanged. A timeout or malformed response can leave a purchase unresolved: retain its original reference and reconcile before submitting another purchase.

Transaction-query codes are strings: `00` successful, `01` pending, `02` failed, and `99` not found or an invalid reference. Codes are preserved in `APIResponse.Code` and `APIError.Code`. Not found is not itself proof that a timed-out purchase can safely be repeated. Wait **at least two minutes** before querying a pending transaction; polling and scheduling belong to the caller.

## Testing

Tests use local HTTP servers and need no API key or funded wallet. Examples in `example_test.go` are compile-checked, not executed against Paybeta.

```shell
go test ./...
go vet ./...
go build ./...
```

CI checks formatting, module tidiness, vet, builds, race tests, and compatibility on Linux, Windows, and macOS.

## Releases

See the [v0.2.0 release notes](docs/releases/v0.2.0.md). After merging and passing CI on `main`, tag the reviewed commit with a stable module version and push the tag. The release workflow verifies the commit and versioned release notes, re-runs CI, and publishes the GitHub release. Versions `v2` and later require a Go module-path migration.

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

This independent SDK is not affiliated with or endorsed by Paybeta.
