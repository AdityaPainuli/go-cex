package main

import "net/http"

// ListMarkets returns every configured market.
//
// Expected behavior:
//   - Read store.Markets under a read lock.
//   - Collect values into a []*Market.
//   - Sort by Symbol for stable ordering.
//   - Respond 200 with the slice.
func (h *Handler) ListMarkets(w http.ResponseWriter, r *http.Request) {
	// TODO: implement
	writeError(w, http.StatusNotImplemented, "ListMarkets: not implemented")
}

// GetMarket returns one market by symbol.
//
// Expected behavior:
//   - symbol := r.PathValue("symbol")
//   - Look up store.Markets[symbol] under a read lock.
//   - 404 if not found.
//   - 200 with the *Market otherwise.
func (h *Handler) GetMarket(w http.ResponseWriter, r *http.Request) {
	// TODO: implement
	writeError(w, http.StatusNotImplemented, "GetMarket: not implemented")
}

// GetTicker returns the current ticker for a market.
//
// Expected behavior:
//   - symbol := r.PathValue("symbol"); 404 if the market doesn't exist.
//   - LastPrice = price of the most recent trade for this symbol (0 if none).
//   - BidPrice  = book.BestBid().Price (0 if empty).
//   - AskPrice  = book.BestAsk().Price (0 if empty).
//   - Volume24h = sum of trade.Size for trades in the last 24h on this symbol.
//   - PriceChange24h = LastPrice - (price of newest trade older than 24h ago),
//                      or 0 if no such trade exists.
//   - Respond 200 with a Ticker.
func (h *Handler) GetTicker(w http.ResponseWriter, r *http.Request) {
	// TODO: implement
	writeError(w, http.StatusNotImplemented, "GetTicker: not implemented")
}
