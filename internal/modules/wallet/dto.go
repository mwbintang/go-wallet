package wallet

type WithdrawRequest struct {
	UserID string `json:"user_id"`
	Amount string `json:"amount"`
}

type WithdrawResponse struct {
	Message string `json:"message"`
	Balance string `json:"balance"`
}

type BalanceResponse struct {
	UserID  string `json:"user_id"`
	Balance string `json:"balance"`
}
