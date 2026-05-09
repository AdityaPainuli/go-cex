package main

import "time"

// User represents a registered exchange user.
//
// Password is the *hashed* password. Never include it in API responses.
// CreatedAt is set when the user is first persisted.
type User struct {
	ID        string    `json:"id"`
	Email     string    `json:"email"`
	Password  string    `json:"-"`
	CreatedAt time.Time `json:"created_at"`
}

// Balance is a user's holdings of a single asset.
//
// Available is what the user can spend / withdraw / use to place new orders.
// Locked is the portion already committed to open orders. Total = Available + Locked.
type Balance struct {
	UserID    string  `json:"user_id"`
	Asset     string  `json:"asset"`
	Available float64 `json:"available"`
	Locked    float64 `json:"locked"`
}

// Market is a tradable pair, e.g. BTC-USD.
//
// MinSize is the smallest size an order can be (e.g. 0.0001 BTC).
// TickSize is the smallest price increment (e.g. 0.01 USD).
type Market struct {
	Symbol     string  `json:"symbol"`
	BaseAsset  string  `json:"base_asset"`
	QuoteAsset string  `json:"quote_asset"`
	MinSize    float64 `json:"min_size"`
	TickSize   float64 `json:"tick_size"`
}

// Side is the side of an order: buy or sell.
type Side string

const (
	SideBuy  Side = "buy"
	SideSell Side = "sell"
)

// OrderType is "limit" or "market".
//
// Limit orders rest on the book until matched or cancelled.
// Market orders are matched immediately against the best available prices.
type OrderType string

const (
	OrderTypeLimit  OrderType = "limit"
	OrderTypeMarket OrderType = "market"
)

// OrderStatus represents the lifecycle of an order.
type OrderStatus string

const (
	OrderStatusOpen            OrderStatus = "open"
	OrderStatusPartiallyFilled OrderStatus = "partially_filled"
	OrderStatusFilled          OrderStatus = "filled"
	OrderStatusCancelled       OrderStatus = "cancelled"
	OrderStatusRejected        OrderStatus = "rejected"
)

// Order is a buy or sell instruction submitted by a user.
//
// Price is 0 for market orders.
// FilledSize is the cumulative quantity already matched.
// RemainingSize is Size - FilledSize.
// Status transitions: open -> partially_filled -> filled, or open -> cancelled.
type Order struct {
	ID            string      `json:"id"`
	UserID        string      `json:"user_id"`
	Symbol        string      `json:"symbol"`
	Side          Side        `json:"side"`
	Type          OrderType   `json:"type"`
	Price         float64     `json:"price"`
	Size          float64     `json:"size"`
	FilledSize    float64     `json:"filled_size"`
	RemainingSize float64     `json:"remaining_size"`
	Status        OrderStatus `json:"status"`
	CreatedAt     time.Time   `json:"created_at"`
	UpdatedAt     time.Time   `json:"updated_at"`
}

// Trade is a single execution between two matching orders.
//
// TakerSide is the side of the order that initiated the match
// (the order that "took" liquidity from the resting book).
type Trade struct {
	ID          string    `json:"id"`
	Symbol      string    `json:"symbol"`
	Price       float64   `json:"price"`
	Size        float64   `json:"size"`
	BuyerID     string    `json:"buyer_id"`
	SellerID    string    `json:"seller_id"`
	BuyOrderID  string    `json:"buy_order_id"`
	SellOrderID string    `json:"sell_order_id"`
	TakerSide   Side      `json:"taker_side"`
	CreatedAt   time.Time `json:"created_at"`
}

// Ticker is the current market summary for a symbol.
//
// LastPrice is the price of the most recent trade.
// BidPrice / AskPrice are the best resting bid / ask on the book.
// Volume24h is the total base-asset quantity traded in the last 24 hours.
// PriceChange24h is (LastPrice - PriceFromYesterday).
type Ticker struct {
	Symbol         string  `json:"symbol"`
	LastPrice      float64 `json:"last_price"`
	BidPrice       float64 `json:"bid_price"`
	AskPrice       float64 `json:"ask_price"`
	Volume24h      float64 `json:"volume_24h"`
	PriceChange24h float64 `json:"price_change_24h"`
}

// OrderbookLevel is the aggregated size at a single price level.
type OrderbookLevel struct {
	Price float64 `json:"price"`
	Size  float64 `json:"size"`
}

// OrderbookSnapshot is the depth-aggregated view of an orderbook returned by the API.
//
// Bids are sorted descending by price (best bid first).
// Asks are sorted ascending by price (best ask first).
type OrderbookSnapshot struct {
	Symbol string           `json:"symbol"`
	Bids   []OrderbookLevel `json:"bids"`
	Asks   []OrderbookLevel `json:"asks"`
}
