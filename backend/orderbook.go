package main

// Orderbook is an in-memory price-time priority orderbook for one market.
//
// Implementation choice (sorted slice, linked list of price levels, red-black
// tree, etc.) is up to you. The simplest correct version uses two sorted
// slices and is fine for the assignment.
//
// Invariants the rest of the system relies on:
//   - Bids are kept sorted descending by Price (best bid at index 0).
//   - Asks are kept sorted ascending by Price (best ask at index 0).
//   - Within a price level, orders are FIFO by CreatedAt (time priority).
//   - Only orders with Status == OrderStatusOpen or
//     Status == OrderStatusPartiallyFilled live in the book.
type Orderbook struct {
	Symbol string
	Bids   []*Order
	Asks   []*Order
}

// NewOrderbook creates an empty orderbook for the given market symbol.
func NewOrderbook(symbol string) *Orderbook {
	return &Orderbook{
		Symbol: symbol,
		Bids:   []*Order{},
		Asks:   []*Order{},
	}
}

// Add inserts a resting order into the book at the correct price level
// while preserving time priority within that level.
//
// Expected behavior:
//   - If order.Side == SideBuy, insert into Bids (sorted desc by price).
//   - If order.Side == SideSell, insert into Asks (sorted asc by price).
//   - Among orders at the same price, the new order goes after existing ones
//     (FIFO time priority).
//   - Caller is responsible for not adding fully-filled or cancelled orders.
func (ob *Orderbook) Add(order *Order) {
	// TODO: implement
}

// Remove deletes the order with the given ID from whichever side holds it.
// Returns true if the order was found and removed.
//
// Expected behavior:
//   - Search both Bids and Asks for an order with matching ID.
//   - Remove it while keeping the slice sorted.
//   - If not present, return false (do not panic).
func (ob *Orderbook) Remove(orderID string) bool {
	// TODO: implement
	return false
}

// BestBid returns the highest-priced bid currently resting on the book,
// or nil if there are no bids.
func (ob *Orderbook) BestBid() *Order {
	// TODO: implement
	return nil
}

// BestAsk returns the lowest-priced ask currently resting on the book,
// or nil if there are no asks.
func (ob *Orderbook) BestAsk() *Order {
	// TODO: implement
	return nil
}

// Snapshot returns an aggregated view of the book up to `depth` price levels
// per side. Pass depth == 0 to return the full book.
//
// Expected behavior:
//   - Aggregate RemainingSize across all orders at the same price into one
//     OrderbookLevel per price.
//   - Bids in the snapshot are sorted descending by Price.
//   - Asks in the snapshot are sorted ascending by Price.
//   - If depth > 0, truncate each side to at most `depth` levels.
//   - Always return non-nil (possibly empty) Bids and Asks slices so JSON
//     serialization produces [] rather than null.
func (ob *Orderbook) Snapshot(depth int) OrderbookSnapshot {
	// TODO: implement
	return OrderbookSnapshot{
		Symbol: ob.Symbol,
		Bids:   []OrderbookLevel{},
		Asks:   []OrderbookLevel{},
	}
}
