package paybeta

import (
	"context"
	"net/http"
)

// CableService implements the Paybeta cable TV API.
type CableService struct {
	client *Client
}

// Providers lists cable TV providers.
// See https://docs.paybeta.ng/cable-tv-get-providers.
func (service *CableService) Providers(ctx context.Context) (*CableProvidersResponse, *Response, error) {
	return execute[[]CableProvider](ctx, service.client, http.MethodGet, "/v2/cable/providers", nil)
}

// Bouquets lists packages for a provider slug.
// See https://docs.paybeta.ng/cable-tv-get-bouquet.
func (service *CableService) Bouquets(ctx context.Context, provider string) (*CableBouquetsResponse, *Response, error) {
	body := struct {
		Service string `json:"service"`
	}{Service: provider}
	return execute[CableBouquets](ctx, service.client, http.MethodPost, "/v2/cable/bouquet", body)
}

// Validate looks up the subscriber associated with a smartcard.
// See https://docs.paybeta.ng/cable-tv-validate-account.
func (service *CableService) Validate(ctx context.Context, request CableValidateRequest) (*CableValidateResponse, *Response, error) {
	return execute[CableAccount](ctx, service.client, http.MethodPost, "/v2/cable/validate", request)
}

// Purchase pays for a subscription once, without automatic retries.
// Pending and unknown responses are returned without an error, but are not
// completed payments. A transport error may also leave a payment unresolved.
// See https://docs.paybeta.ng/cable-tv-payment.
func (service *CableService) Purchase(ctx context.Context, request CablePurchaseRequest) (*CablePurchaseResponse, *Response, error) {
	return execute[CableTransaction](ctx, service.client, http.MethodPost, "/v2/cable/purchase", request)
}
