package main

// Engine is the matching engine. Given an incoming order and the relevant
// orderbook + store, it walks the opposing side of the book and produces
// trades, updating order state and balances along the way.
//
// The matching logic itself is the heart of the assignment — implement it
// here. Keep the signature flexible: you may want to take the *Store too
// so you can update Balances and append Trades atomically.
type Engine struct{}

// NewEngine creates a new matching engine instance.
func NewEngine() *Engine {
	return &Engine{}
}

// Process matches `incoming` against `book` and returns any Trade(s) generated.
//
// Expected behavior:
//   - For SideBuy incoming, walk Asks from best (lowest) upward; match while
//     incoming.Price >= ask.Price (or always, for market orders) and
//     RemainingSize > 0.
//   - For SideSell incoming, walk Bids from best (highest) downward; match
//     while incoming.Price <= bid.Price (or always, for market orders) and
//     RemainingSize > 0.
//   - Each match: trade size = min(incoming.RemainingSize, resting.RemainingSize).
//   - Trade price = price of the *resting* order (the maker).
//   - Update FilledSize, RemainingSize, Status, UpdatedAt on both orders.
//   - When a resting order's RemainingSize hits 0, remove it from the book.
//   - Update balances on each fill:
//       buyer:  Available[base]  += size
//               Locked[quote]    -= size * price   (released from the lock)
//       seller: Available[quote] += size * price
//               Locked[base]     -= size           (released from the lock)
//     (For market buys you may not have pre-locked quote; design the lock
//     strategy however makes sense to you, just be consistent with PlaceOrder.)
//   - Append each Trade to store.Trades.
//   - After matching, if `incoming` is a limit order with RemainingSize > 0,
//     the *caller* (PlaceOrder handler) is responsible for adding it to the
//     book with book.Add(incoming). Engine.Process should not add it.
//   - For market orders that cannot be fully filled, leave Status as
//     PartiallyFilled or Filled; do not rest the remainder.
//
// Return the slice of Trades that were created during this call (may be empty).
func (e *Engine) Process(store *Store, incoming *Order, book *Orderbook) []*Trade {
	// TODO: implement matching logic
	return []*Trade{}
}
