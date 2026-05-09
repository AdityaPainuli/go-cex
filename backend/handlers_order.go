package main

import "net/http"

// PlaceOrderRequest is the JSON payload for POST /api/orders.
//
// For market orders, set Price to 0 (it will be ignored).
type PlaceOrderRequest struct {
	Symbol string  `json:"symbol"`
	Side   string  `json:"side"`
	Type   string  `json:"type"`
	Price  float64 `json:"price"`
	Size   float64 `json:"size"`
}

// PlaceOrderResponse is returned after the order is accepted (and any
// immediate matches have been recorded).
type PlaceOrderResponse struct {
	Order  *Order   `json:"order"`
	Trades []*Trade `json:"trades"`
}

// PlaceOrder submits a new order to the matching engine.
//
// Expected behavior:
//   - Decode PlaceOrderRequest.
//   - Validate:
//       * store.Markets[Symbol] exists,
//       * Side is "buy" or "sell",
//       * Type is "limit" or "market",
//       * Size > 0 and Size >= market.MinSize,
//       * for limit orders, Price > 0 and is a multiple of market.TickSize.
//     Reject 400 with a descriptive error message on failure.
//   - userID := userIDFromContext(r.Context())
//   - Compute the cost / quantity to lock and verify the user has enough
//     Available balance:
//       * Buy limit  : Available[QuoteAsset] >= Price * Size
//       * Sell limit : Available[BaseAsset]  >= Size
//       * Buy market : best-effort estimate, or skip the lock if you choose
//                      to settle balances per-fill instead.
//       * Sell market: Available[BaseAsset]  >= Size
//     Reject 400 if not enough balance.
//   - Move the funds from Available -> Locked.
//   - Build the Order: assign ID, CreatedAt/UpdatedAt = now, FilledSize=0,
//     RemainingSize=Size, Status=OrderStatusOpen.
//   - Insert into store.Orders.
//   - Pass to engine.Process(store, order, book) to match against the book.
//   - For limit orders with RemainingSize > 0 after matching, call
//     book.Add(order) so the remainder rests on the book.
//   - Respond 201 with PlaceOrderResponse{Order, Trades}.
func (h *Handler) PlaceOrder(w http.ResponseWriter, r *http.Request) {
	// TODO: implement
	writeError(w, http.StatusNotImplemented, "PlaceOrder: not implemented")
}

// CancelOrder cancels an open order owned by the authenticated user.
//
// Expected behavior:
//   - id := r.PathValue("id")
//   - Look up store.Orders[id]; 404 if not found.
//   - 403 if order.UserID != userIDFromContext(r.Context()).
//   - 400 if the order is already in a terminal state (Filled / Cancelled /
//     Rejected).
//   - Remove the order from its orderbook (store.Orderbooks[order.Symbol].Remove(id)).
//   - Set Status=OrderStatusCancelled, UpdatedAt=now.
//   - Release the still-locked balance back to Available:
//       * Buy  : Locked[QuoteAsset] -= remaining * price; Available += same.
//       * Sell : Locked[BaseAsset]  -= remaining;          Available += same.
//   - Respond 200 with the updated *Order.
func (h *Handler) CancelOrder(w http.ResponseWriter, r *http.Request) {
	// TODO: implement
	writeError(w, http.StatusNotImplemented, "CancelOrder: not implemented")
}

// ListOrders returns the authenticated user's orders.
//
// Expected behavior:
//   - Optional query params:
//       ?symbol=BTC-USD     filter by market
//       ?status=open        filter by status (open, partially_filled, filled,
//                                              cancelled, rejected)
//       ?limit=N            cap the result count (default 100, max 500)
//   - Iterate store.Orders, keep only those where Order.UserID == userID
//     and any provided filters match.
//   - Sort by CreatedAt descending.
//   - Truncate to limit.
//   - Respond 200 with []*Order. Always return [] (never null) when empty.
func (h *Handler) ListOrders(w http.ResponseWriter, r *http.Request) {
	// TODO: implement
	writeError(w, http.StatusNotImplemented, "ListOrders: not implemented")
}

// GetOrder returns one of the authenticated user's orders by ID.
//
// Expected behavior:
//   - id := r.PathValue("id")
//   - Look up store.Orders[id].
//   - 404 if not found OR if it doesn't belong to the caller (don't leak
//     existence of other users' orders).
//   - 200 with the *Order.
func (h *Handler) GetOrder(w http.ResponseWriter, r *http.Request) {
	// TODO: implement
	writeError(w, http.StatusNotImplemented, "GetOrder: not implemented")
}
