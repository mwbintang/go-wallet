package wallet

type WithdrawRequest struct {
	UserID string `json:"user_id"`
	Amount string `json:"amount"`
}

type WithdrawResponse struct {
	Message string `json:"message"`
	Balance string `json:"balance"`
}

type WithdrawAPIResponse struct {
	Status int              `json:"status"`
	Data   WithdrawResponse `json:"data"`
}

type BalanceResponse struct {
	UserID  string `json:"user_id"`
	Balance string `json:"balance"`
}

type BalanceAPIResponse struct {
	Status int             `json:"status"`
	Data   BalanceResponse `json:"data"`
}

type ErrorResponse struct {
	Status int    `json:"status"`
	Error  string `json:"error"`
}
