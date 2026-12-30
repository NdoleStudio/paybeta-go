package paybeta

import "encoding/json"

// Transaction is a transaction-query result. Monetary amounts retain their
// exact representation, and identifiers and dates remain unmodified strings.
type Transaction struct {
	PaymentStatus   string      `json:"paymentStatus"`
	Reference       string      `json:"reference"`
	Amount          json.Number `json:"amount"`
	AmountPaid      json.Number `json:"amountPaid"`
	Product         string      `json:"product"`
	CustomerID      string      `json:"customerId"`
	Token           *string     `json:"token"`
	Unit            *string     `json:"unit"`
	TransactionID   string      `json:"transactionId"`
	TransactionDate string      `json:"transactionDate"`
}

type TransactionQueryResponse = APIResponse[Transaction]
