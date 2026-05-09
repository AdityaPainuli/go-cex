package main

import "net/http"

// DepositRequest is the JSON payload for POST /api/wallet/deposit.
type DepositRequest struct {
	Asset  string  `json:"asset"`
	Amount float64 `json:"amount"`
}

// WithdrawRequest is the JSON payload for POST /api/wallet/withdraw.
type WithdrawRequest struct {
	Asset  string  `json:"asset"`
	Amount float64 `json:"amount"`
}

// GetBalances returns every asset balance for the authenticated user.
//
// Expected behavior:
//   - userID := userIDFromContext(r.Context())
//   - Read store.Balances[userID] under a read lock.
//   - Collect into []*Balance and sort by Asset for stable output.
//   - Respond 200 with the slice. Return [] when the user has no balances.
func (h *Handler) GetBalances(w http.ResponseWriter, r *http.Request) {
	// TODO: implement
	writeError(w, http.StatusNotImplemented, "GetBalances: not implemented")
}

// Deposit credits the user's available balance for a given asset.
//
// This is a *simulated* deposit — there's no real on-chain integration. It
// exists so you can fund accounts in tests and during local development.
//
// Expected behavior:
//   - Decode DepositRequest.
//   - Validate Asset is non-empty and Amount > 0; reject 400 otherwise.
//   - Under a write lock:
//       * Ensure store.Balances[userID] exists (create the inner map if not).
//       * Ensure store.Balances[userID][Asset] exists (create with zero values).
//       * Increment Available by Amount.
//   - Respond 200 with the updated *Balance.
func (h *Handler) Deposit(w http.ResponseWriter, r *http.Request) {
	// TODO: implement
	writeError(w, http.StatusNotImplemented, "Deposit: not implemented")
}

// Withdraw debits the user's available balance for a given asset.
//
// Expected behavior:
//   - Decode WithdrawRequest.
//   - Validate Asset and Amount > 0.
//   - Look up store.Balances[userID][Asset]; reject 400 if missing or if
//     Available < Amount ("insufficient balance").
//   - Decrement Available by Amount.
//   - Respond 200 with the updated *Balance.
func (h *Handler) Withdraw(w http.ResponseWriter, r *http.Request) {
	// TODO: implement
	writeError(w, http.StatusNotImplemented, "Withdraw: not implemented")
}
