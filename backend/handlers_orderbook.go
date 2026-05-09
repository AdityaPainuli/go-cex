package main

import "net/http"

// GetOrderbook returns a depth snapshot of an orderbook.
//
// Expected behavior:
//   - symbol := r.PathValue("symbol"); 404 if the book doesn't exist.
//   - Optional ?depth=N query param: default 50, max 500. Treat invalid /
//     non-numeric values as the default.
//   - Take a read lock on the store, call book.Snapshot(depth).
//   - Respond 200 with the OrderbookSnapshot. Bids must be sorted desc by
//     price, Asks asc by price (Snapshot itself enforces this).
func (h *Handler) GetOrderbook(w http.ResponseWriter, r *http.Request) {
	// TODO: implement
	writeError(w, http.StatusNotImplemented, "GetOrderbook: not implemented")
}
