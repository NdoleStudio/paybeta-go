package paybeta

import "encoding/json"

// WalletBalance contains wallet amounts in naira, preserved as exact JSON numbers.
type WalletBalance struct {
	AvailableBalance json.Number `json:"availableBalance"`
	LienAmount       json.Number `json:"lienAmount"`
}

type WalletBalanceResponse = APIResponse[WalletBalance]
