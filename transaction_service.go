package paybeta

import (
	"context"
	"net/http"
)

// TransactionService implements Paybeta transaction-status queries.
type TransactionService struct {
	client *Client
}

// Query retrieves a transaction using the reference submitted at purchase.
// Wait at least two minutes before querying a pending purchase. This method
// performs one request; it does not poll, retry, or submit another purchase.
// See https://docs.paybeta.ng/transaction-query.
func (service *TransactionService) Query(ctx context.Context, reference string) (*TransactionQueryResponse, *Response, error) {
	body := struct {
		Reference string `json:"reference"`
	}{Reference: reference}
	return execute[Transaction](ctx, service.client, http.MethodPost, "/v2/transaction/query", body)
}
