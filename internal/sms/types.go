package sms

// SMSResponse represents a generic SMS API response
type SMSResponse struct {
	Status  string      `json:"status"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

// BalanceInfo represents SMS provider balance information
type BalanceInfo struct {
	Balance  float64 `json:"balance"`
	Currency string  `json:"currency"`
	Units    string  `json:"units"`
}
