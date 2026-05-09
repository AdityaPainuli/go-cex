package main

import "sync"

// Store is the in-memory data store for the entire exchange.
//
// All maps are protected by Mu. Acquire Mu.Lock() for writes and Mu.RLock()
// for reads. The handler / engine code is responsible for locking — the maps
// themselves are exposed directly so you can iterate and mutate them however
// you want while implementing the assignment.
//
// Field overview:
//   Users         user_id -> *User
//   UsersByEmail  email   -> *User                (lookup helper for login)
//   Sessions      token   -> user_id              (active auth tokens)
//   Balances      user_id -> asset -> *Balance    (per-user, per-asset)
//   Markets       symbol  -> *Market              (seeded at startup)
//   Orders        order_id -> *Order              (every order ever placed)
//   Trades        []*Trade                        (chronological, append-only)
//   Orderbooks    symbol  -> *Orderbook           (one book per market)
type Store struct {
	Mu sync.RWMutex

	Users        map[string]*User
	UsersByEmail map[string]*User
	Sessions     map[string]string
	Balances     map[string]map[string]*Balance
	Markets      map[string]*Market
	Orders       map[string]*Order
	Trades       []*Trade
	Orderbooks   map[string]*Orderbook
}

// NewStore creates a fresh in-memory store and seeds it with default markets.
func NewStore() *Store {
	s := &Store{
		Users:        make(map[string]*User),
		UsersByEmail: make(map[string]*User),
		Sessions:     make(map[string]string),
		Balances:     make(map[string]map[string]*Balance),
		Markets:      make(map[string]*Market),
		Orders:       make(map[string]*Order),
		Trades:       []*Trade{},
		Orderbooks:   make(map[string]*Orderbook),
	}
	s.seedMarkets()
	return s
}

// seedMarkets populates the store with a small set of default trading pairs
// so the API has something to return out of the box. Add or remove markets
// here as you like.
func (s *Store) seedMarkets() {
	defaults := []*Market{
		{Symbol: "BTC-USD", BaseAsset: "BTC", QuoteAsset: "USD", MinSize: 0.0001, TickSize: 0.01},
		{Symbol: "ETH-USD", BaseAsset: "ETH", QuoteAsset: "USD", MinSize: 0.001, TickSize: 0.01},
		{Symbol: "ETH-BTC", BaseAsset: "ETH", QuoteAsset: "BTC", MinSize: 0.001, TickSize: 0.000001},
	}
	for _, m := range defaults {
		s.Markets[m.Symbol] = m
		s.Orderbooks[m.Symbol] = NewOrderbook(m.Symbol)
	}
}
