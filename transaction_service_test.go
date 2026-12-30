package paybeta

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestTransactionQuery(t *testing.T) {
	t.Parallel()
	body := `{"status":"successful","code":"00","message":"Delivered","data":{"paymentStatus":"Delivered","reference":"00123","amount":"9007199254740993.01","amountPaid":96,"product":"DStv Sports","customerId":"0012345678","token":null,"unit":null,"transactionId":"0017154585319693132432","transactionDate":"2025-05-11T18:37:01.000000Z"}}`
	client := testClient(t, "POST", "/v2/transaction/query", `{"reference":"00123"}`, body)
	result, response, err := client.Transactions.Query(context.Background(), "00123")
	if err != nil {
		t.Fatal(err)
	}
	if result.Code != "00" || result.Status != StatusSuccessful || result.Message != "Delivered" {
		t.Fatalf("unexpected envelope: %+v", result)
	}
	data := result.Data
	if data.Reference != "00123" || data.Amount.String() != "9007199254740993.01" || data.AmountPaid.String() != "96" {
		t.Fatalf("lost reference or decimal precision: %+v", data)
	}
	if data.PaymentStatus != "Delivered" || data.Product != "DStv Sports" || data.CustomerID != "0012345678" ||
		data.TransactionID != "0017154585319693132432" || data.TransactionDate != "2025-05-11T18:37:01.000000Z" ||
		data.Token != nil || data.Unit != nil {
		t.Fatalf("unexpected transaction: %+v", data)
	}
	if response == nil || response.HTTPResponse.StatusCode != 200 || string(response.Body) != body {
		t.Fatalf("raw response not preserved: %+v", response)
	}
}

func TestTransactionQueryResults(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name, status, code string
		wantErr            bool
	}{
		{"pending", "pending", "01", false},
		{"failed", "failed", "02", true},
		{"not found", "failed", "99", true},
		{"future result", "processing", "03", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			body := `{"status":"` + tc.status + `","code":"` + tc.code + `","message":"Result","data":{"reference":"00123","token":"0","unit":"0"}}`
			client := testClient(t, "POST", "/v2/transaction/query", `{"reference":"00123"}`, body)
			result, response, err := client.Transactions.Query(context.Background(), "00123")
			if response == nil || string(response.Body) != body {
				t.Fatal("raw response lost")
			}
			if tc.wantErr {
				var apiError *APIError
				if !errors.As(err, &apiError) || apiError.Code != tc.code || apiError.Status != StatusFailed ||
					apiError.HTTPStatusCode != 200 || string(apiError.Data) != `{"reference":"00123","token":"0","unit":"0"}` || result != nil {
					t.Fatalf("result = %+v, error = %+v", result, err)
				}
				return
			}
			if err != nil || result.Code != tc.code || string(result.Status) != tc.status ||
				result.Data.Token == nil || *result.Data.Token != "0" || result.Data.Unit == nil || *result.Data.Unit != "0" {
				t.Fatalf("result = %+v, error = %v", result, err)
			}
		})
	}
}

func TestTransactionQueryErrors(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name string
		code int
		body string
	}{
		{"malformed", 200, `{"status":"successful","data":`},
		{"missing status", 200, `{"code":"00","data":{}}`},
		{"HTTP failure", 502, `{"status":"failed","code":"99","message":"Unavailable","data":null}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(tc.code)
				_, _ = io.WriteString(w, tc.body)
			}))
			defer server.Close()
			result, response, err := New(WithBaseURL(server.URL)).Transactions.Query(context.Background(), "00123")
			if err == nil || result != nil || response == nil || string(response.Body) != tc.body {
				t.Fatalf("result = %+v, response = %+v, err = %v", result, response, err)
			}
			if tc.code == 502 {
				var apiError *APIError
				if !errors.As(err, &apiError) || apiError.Code != "99" || apiError.HTTPStatusCode != 502 {
					t.Fatalf("query error details lost: %v", err)
				}
			}
		})
	}
	client := testClient(t, "POST", "/v2/transaction/query", `{"reference":"00123"}`, `{}`)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	result, response, err := client.Transactions.Query(ctx, "00123")
	if !errors.Is(err, context.Canceled) || result != nil || response != nil {
		t.Fatalf("result = %+v, response = %+v, err = %v", result, response, err)
	}
}
