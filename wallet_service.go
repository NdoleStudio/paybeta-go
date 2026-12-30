package paybeta

import (
	"context"
	"net/http"
)

// WalletService implements the Paybeta wallet balance API.
type WalletService struct {
	client *Client
}

// Balance retrieves the available balance and lien amount.
// See https://docs.paybeta.ng/wallet-balance.
func (service *WalletService) Balance(ctx context.Context) (*WalletBalanceResponse, *Response, error) {
	return execute[WalletBalance](ctx, service.client, http.MethodGet, "/v2/wallet/balance", nil)
}
