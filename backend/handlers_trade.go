package main

import "net/http"

// GetRecentTrades returns the most recent trades for a market (public endpoint).
//
// Expected behavior:
//   - symbol := r.PathValue("symbol"); 404 if the market doesn't exist.
//   - Optional ?limit=N (default 50, max 500).
//   - Iterate store.Trades and keep those with matching Symbol.
//   - Sort by CreatedAt descending.
//   - Truncate to limit.
//   - Respond 200 with []*Trade. Return [] (never null) when empty.
func (h *Handler) GetRecentTrades(w http.ResponseWriter, r *http.Request) {
	// TODO: implement
	writeError(w, http.StatusNotImplemented, "GetRecentTrades: not implemented")
}

// GetUserTrades returns the authenticated user's trade history.
//
// Expected behavior:
//   - userID := userIDFromContext(r.Context())
//   - Optional filters:
//       ?symbol=BTC-USD
//       ?limit=N (default 100, max 500)
//   - Iterate store.Trades and keep those where BuyerID == userID OR
//     SellerID == userID, plus any active filters.
//   - Sort by CreatedAt descending.
//   - Truncate to limit.
//   - Respond 200 with []*Trade.
func (h *Handler) GetUserTrades(w http.ResponseWriter, r *http.Request) {
	// TODO: implement
	writeError(w, http.StatusNotImplemented, "GetUserTrades: not implemented")
}
