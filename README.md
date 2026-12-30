# paybeta-go

[![CI](https://github.com/NdoleStudio/paybeta-go/actions/workflows/main.yml/badge.svg)](https://github.com/NdoleStudio/paybeta-go/actions/workflows/main.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/NdoleStudio/paybeta-go.svg)](https://pkg.go.dev/github.com/NdoleStudio/paybeta-go)
[![Code coverage](https://img.shields.io/codecov/c/github/NdoleStudio/paybeta-go/main)](https://app.codecov.io/gh/NdoleStudio/paybeta-go)
[![License](https://img.shields.io/github/license/NdoleStudio/paybeta-go)](LICENSE)

This package provides a Go API client for the [Paybeta API](https://docs.paybeta.ng/).

It implements cable TV subscriptions, transaction queries, and wallet balance, with typed responses, context cancellation, configurable HTTP clients, and no external dependencies.

## Installation

`paybeta-go` is compatible with modern Go releases in module mode (**Go 1.26 or later**). With Go installed:

```shell
go get github.com/NdoleStudio/paybeta-go
```

Alternatively, import the package in your application:

```go
import "github.com/NdoleStudio/paybeta-go"
```

## Implemented

- **Cable TV**
  - `GET /v2/cable/providers`: List cable TV providers.
  - `POST /v2/cable/bouquet`: List bouquets for a cable TV provider.
  - `POST /v2/cable/validate`: Validate a cable TV account.
  - `POST /v2/cable/purchase`: Pay for a cable TV subscription.
- **Wallet**
  - `GET /v2/wallet/balance`: Retrieve the wallet balance.
- **Transactions**
  - `POST /v2/transaction/query`: Query a purchase by its original reference.

The remaining Paybeta API methods will be implemented in future releases. Request fields and examples are based on the [official Postman collection](https://docs.paybeta.ng/postman.json) and endpoint documentation.

## Usage

### Initializing the Client

An instance of the client can be created using `New()`.

```go
package main

import (
	"context"
	"log"
	"os"
	"time"

	"github.com/NdoleStudio/paybeta-go"
)

func main() {
	client := paybeta.New(
		paybeta.WithAPIKey(os.Getenv("PAYBETA_API_KEY")),
		paybeta.WithBaseURL(paybeta.SandboxBaseURL),
	)
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	balance, _, err := client.Wallet.Balance(ctx)
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("Available: %s NGN; lien: %s NGN",
		balance.Data.AvailableBalance.String(),
		balance.Data.LienAmount.String(),
	)
}
```

### Configuration

`New()` defaults to `https://api.paybeta.ng` and a 60-second HTTP timeout. Reuse a client across goroutines; configure it before use and do not replace its service fields during requests.

```go
client := paybeta.New(
	paybeta.WithAPIKey(os.Getenv("PAYBETA_API_KEY")),
	paybeta.WithBaseURL(paybeta.SandboxBaseURL), // Omit for production.
	paybeta.WithHTTPClient(&http.Client{Timeout: 90 * time.Second}),
)
```

This configuration snippet additionally imports `net/http`, `os`, and `time`.

The base URL must not include `/v2`; trailing slashes are removed. A supplied HTTP client is copied without changing the original, and its transport and timeout are retained. The SDK disables redirects even for custom clients and never automatically retries requests. Any custom transport must also avoid retrying purchases.

API keys are sent in the `P-API-KEY` header and should come from server-side configuration. The wallet endpoint is documented as not requiring authentication: `paybeta.New().Wallet.Balance(ctx)` omits the header, while a configured key is sent to every endpoint.

## Cable TV

The snippets below assume an initialized `client` and a `context.Context` named `ctx`.

### `GET /v2/cable/providers`: List cable TV providers

```go
providers, _, err := client.Cable.Providers(ctx)
if err != nil {
	log.Fatal(err)
}
for _, provider := range providers.Data {
	log.Printf("%s: service=%s available=%t", provider.Name, provider.Slug, provider.Status)
}
```

Use the returned provider slug, such as `dstv`, `gotv`, or `startimes`, as the `Service` value.

[API documentation](https://docs.paybeta.ng/cable-tv-get-providers)

### `POST /v2/cable/bouquet`: List bouquets

```go
bouquets, _, err := client.Cable.Bouquets(ctx, "gotv")
if err != nil {
	log.Fatal(err)
}
for _, bouquet := range bouquets.Data.Packages {
	log.Printf("%s: %s (%s NGN)", bouquet.Code, bouquet.Description, bouquet.Price)
}
```

Fetch current bouquet codes and prices instead of hard-coding historical values.

[API documentation](https://docs.paybeta.ng/cable-tv-get-bouquet)

### `POST /v2/cable/validate`: Validate a cable TV account

```go
account, _, err := client.Cable.Validate(ctx, paybeta.CableValidateRequest{
	Service:         "gotv",
	SmartCardNumber: "1212121212", // Sandbox success scenario.
})
if err != nil {
	log.Fatal(err)
}
log.Println(account.Data.CustomerName, account.Data.SmartCardNumber)
```

Smartcard numbers and transaction IDs remain strings, preserving leading zeros and large identifiers.

[API documentation](https://docs.paybeta.ng/cable-tv-validate-account)

### `POST /v2/cable/purchase`: Pay for a cable TV subscription

```go
payment, _, err := client.Cable.Purchase(ctx, paybeta.CablePurchaseRequest{
	Service:         "gotv",
	SmartCardNumber: "1212121212",
	Amount:          1900, // Whole naira, not kobo; use the current bouquet price.
	PackageCode:     "GOHAN",
	CustomerName:    "JOHN DOE", // Use the name from account validation.
	Reference:       "your-unique-order-reference",
})
if err != nil {
	log.Print(err)
	// Reconcile this reference before submitting another purchase.
	return
}
switch payment.Status {
case paybeta.StatusSuccessful:
	log.Printf("Paid: %s", payment.Data.TransactionID)
case paybeta.StatusPending, paybeta.StatusUnknown:
	log.Print("Payment unresolved; query this reference after at least two minutes.")
default:
	log.Printf("Unrecognized status %q; reconcile before retrying.", payment.Status)
}
```

The package and price above are illustrative, not a current price quote. Purchase requests use an `int64` amount because Paybeta documents an integer amount in naira. Bouquet prices are strings; response amounts use `json.Number` to retain exact decimal values. Use `.String()` for display or parse with your preferred decimal library for arithmetic.

**A nil error does not mean a payment has completed.** Only `StatusSuccessful` confirms success. Pending, unknown, and any future status values are returned unchanged, without an error. A timeout, empty 504, malformed response, or network error can also leave a purchase unresolved. Do not blindly retry it: retain the original reference and reconcile through a transaction query, Paybeta's [webhook](https://docs.paybeta.ng/webhook-reference), or console.

`CableTransaction` retains the provider's transaction date as a string because the API does not specify a timezone. Optional token fields are nullable pointers.

[API documentation](https://docs.paybeta.ng/cable-tv-payment)

## Wallet balance

### `GET /v2/wallet/balance`: Retrieve the wallet balance

```go
balance, _, err := client.Wallet.Balance(ctx)
if err != nil {
	log.Fatal(err)
}
log.Printf("Available: %s NGN", balance.Data.AvailableBalance.String())
log.Printf("Lien: %s NGN", balance.Data.LienAmount.String())
```

[API documentation](https://docs.paybeta.ng/wallet-balance)

## Transaction queries

### `POST /v2/transaction/query`: Query a purchase

Wait **at least two minutes** before querying a pending purchase. The client
issues one request without polling, sleeping, or retrying.

```go
transaction, _, err := client.Transactions.Query(ctx, "your-unique-order-reference")
if err != nil {
	var apiError *paybeta.APIError
	if errors.As(err, &apiError) {
		log.Printf("Query returned code %q: %s", apiError.Code, apiError.Message)
	}
	// A transport error is not proof the purchase failed.
	return
}
switch transaction.Code {
case "00":
	log.Printf("Successful: %s", transaction.Data.TransactionID)
case "01":
	log.Print("Still pending; query again later.")
default:
	log.Printf("Unresolved code %q; reconcile before another purchase.", transaction.Code)
}
```

This snippet additionally imports `errors`.

Paybeta documents these string codes: `00` successful, `01` pending, `02`
failed, and `99` not found or an invalid reference. Unknown codes and statuses
are preserved unchanged. Not found is not itself proof that a timed-out purchase
can safely be repeated.

As with other endpoints, `status: "failed"` and non-2xx HTTP responses return
`*APIError`, with the query code in `APIError.Code`, transaction details in
`APIError.Data`, and the raw body in `Response.Body`. A failed transaction
therefore remains inspectable on the error path. Decimal amounts use
`json.Number`; references and transaction IDs remain strings.

[API documentation](https://docs.paybeta.ng/transaction-query)

## Error handling

All API calls return an `error` as the last return object. Successful calls return a `nil` error. For purchases, also check the returned status: `pending` and `unknown` are not completed payments.

Every method returns `(typedResult, rawResponse, error)`. A typed result contains the API's `Status`, optional `Code`, `Message`, and `Data`.

- Non-2xx HTTP responses and envelopes with `status: "failed"` return `*paybeta.APIError`.
- Network, timeout, cancellation, and JSON decoding errors are wrapped with `%w`, preserving `errors.Is` and `errors.As`.
- The raw response is available after receiving HTTP headers, including most error paths. Before a response is received it is nil.
- `response.Body` contains the raw bytes. `response.HTTPResponse.Body` is already read and closed.

```go
_, response, err := client.Wallet.Balance(ctx)
if err != nil {
	var apiError *paybeta.APIError
	if errors.As(err, &apiError) {
		log.Printf("HTTP %d: %s (%s)",
			apiError.HTTPStatusCode, apiError.Message, apiError.Status)
		// apiError.Data contains provider-specific validation details as json.RawMessage.
	}
	if errors.Is(err, context.DeadlineExceeded) {
		log.Print("Request deadline exceeded")
	}
	if response != nil {
		log.Printf("Response status: %d", response.HTTPResponse.StatusCode)
	}
}
```

This error-handling snippet additionally imports `errors`.

## Testing and development

You can run the unit tests for this client from the root directory using the commands below. Tests use local `httptest` servers: they need no API key, network access, or funded wallet and never make real payments. The examples in `example_test.go` are compile-checked, not executed against Paybeta.

```shell
go test ./...
go vet ./...
go build ./...
```

On a platform with Go race-detector support and a C compiler:

```shell
go test -race -count=1 -coverprofile=coverage.out ./...
```

CI checks formatting, module tidiness, vet, build, and race tests on Linux, plus compatibility tests on the minimum Go version, Windows, and macOS. Dependabot proposes Go-module and GitHub Actions updates monthly. Coverage is available as a CI artifact and published to Codecov using GitHub OIDC on trusted runs.

For manual sandbox testing, Paybeta documents `1212121212` for success and `201000000000` for a pending purchase. See the [complete sandbox scenarios](https://docs.paybeta.ng/cable-tv-subscription-payment-api-dstv-gotv-startimes) for unknown responses and timeouts. Automated tests model those results locally.

### Releases

Release notes list the Paybeta API endpoints and SDK changes implemented in each version. See the [v0.2.0 release notes](docs/releases/v0.2.0.md).

After merging and passing CI on `main`, add `docs/releases/<version>.md`, tag the reviewed commit with a stable module version such as `v0.1.0`, and push the tag. The release workflow re-runs CI, verifies that the commit belongs to `main`, and creates a GitHub release using that version's release notes. Consumers install library releases directly with `go get`; no compiled binaries or publishing credentials are needed. Versions `v2` and later require a Go module-path migration first.

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

This independent SDK is not affiliated with or endorsed by Paybeta.
