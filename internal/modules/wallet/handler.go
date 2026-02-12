package wallet

import (
	"encoding/json"
	helper "go-wallet/internal/helpers"
	"net/http"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) Withdraw(w http.ResponseWriter, r *http.Request) {

	var req WithdrawRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		helper.WriteJSON(w, http.StatusBadRequest, ErrorResponse{
			Status: http.StatusBadRequest,
			Error:  "Invalid request body",
		})

		return
	}

	userID, err := uuid.Parse(req.UserID)
	if err != nil {
		helper.WriteJSON(w, http.StatusBadRequest, ErrorResponse{
			Status: http.StatusBadRequest,
			Error:  "Invalid user id",
		})

		return
	}

	amount, err := decimal.NewFromString(req.Amount)
	if err != nil {
		helper.WriteJSON(w, http.StatusBadRequest, ErrorResponse{
			Status: http.StatusBadRequest,
			Error:  "Invalid amount",
		})

		return
	}

	newBalance, err := h.service.Withdraw(r.Context(), userID, amount)
	if err != nil {
		helper.WriteJSON(w, http.StatusBadRequest, ErrorResponse{
			Status: http.StatusBadRequest,
			Error:  err.Error(),
		})

		return
	}

	result := WithdrawResponse{
		Message: "Withdraw success",
		Balance: newBalance.String(),
	}

	resp := WithdrawAPIResponse{
		Status: http.StatusOK,
		Data:   result,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

func (h *Handler) GetBalance(w http.ResponseWriter, r *http.Request) {
	userIDStr := r.URL.Query().Get("user_id")

	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		helper.WriteJSON(w, http.StatusBadRequest, ErrorResponse{
			Status: http.StatusBadRequest,
			Error:  "Invalid user id",
		})

		return
	}

	balance, err := h.service.GetBalance(r.Context(), userID)
	if err != nil {
		helper.WriteJSON(w, http.StatusBadRequest, ErrorResponse{
			Status: http.StatusBadRequest,
			Error:  err.Error(),
		})

		return
	}

	result := BalanceResponse{
		UserID:  userID.String(),
		Balance: balance.String(),
	}

	resp := BalanceAPIResponse{
		Status: http.StatusOK,
		Data:   result,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}
