package main

import (
	"net/http"
)

// Handler bundles every HTTP handler with its dependencies.
//
// All exchange handlers are methods on *Handler so they share access to the
// in-memory Store and the matching Engine without needing globals.
type Handler struct {
	Store  *Store
	Engine *Engine
}

// NewHandler constructs a Handler bound to a store and engine.
func NewHandler(s *Store, e *Engine) *Handler {
	return &Handler{Store: s, Engine: e}
}

// NewRouter wires every route to its handler and returns a fully assembled
// http.Handler (including CORS). The same router is used by main() and by
// the end-to-end tests so they exercise identical behavior.
//
// Route map (also documented near each handler):
//
//   Public:
//     GET    /healthz                          health check
//     POST   /api/auth/register                Handler.Register
//     POST   /api/auth/login                   Handler.Login
//     GET    /api/markets                      Handler.ListMarkets
//     GET    /api/markets/{symbol}             Handler.GetMarket
//     GET    /api/markets/{symbol}/ticker      Handler.GetTicker
//     GET    /api/orderbook/{symbol}           Handler.GetOrderbook
//     GET    /api/trades/{symbol}              Handler.GetRecentTrades
//
//   Auth required (Authorization: Bearer <token>):
//     POST   /api/auth/logout                  Handler.Logout
//     GET    /api/user/me                      Handler.GetProfile
//     GET    /api/user/balances                Handler.GetBalances
//     GET    /api/user/orders                  Handler.ListOrders
//     GET    /api/user/orders/{id}             Handler.GetOrder
//     GET    /api/user/trades                  Handler.GetUserTrades
//     POST   /api/orders                       Handler.PlaceOrder
//     DELETE /api/orders/{id}                  Handler.CancelOrder
//     POST   /api/wallet/deposit               Handler.Deposit
//     POST   /api/wallet/withdraw              Handler.Withdraw
//
//   Static:
//     GET    /                                 ./static (single-page UI)
func NewRouter(h *Handler) http.Handler {
	mux := http.NewServeMux()

	// --- Health -------------------------------------------------------------
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})

	// --- Public auth --------------------------------------------------------
	mux.HandleFunc("POST /api/auth/register", h.Register)
	mux.HandleFunc("POST /api/auth/login", h.Login)

	// --- Public market data -------------------------------------------------
	mux.HandleFunc("GET /api/markets", h.ListMarkets)
	mux.HandleFunc("GET /api/markets/{symbol}", h.GetMarket)
	mux.HandleFunc("GET /api/markets/{symbol}/ticker", h.GetTicker)
	mux.HandleFunc("GET /api/orderbook/{symbol}", h.GetOrderbook)
	mux.HandleFunc("GET /api/trades/{symbol}", h.GetRecentTrades)

	// --- Auth-required: account -------------------------------------------
	mux.Handle("POST /api/auth/logout", authFunc(h.Store, h.Logout))
	mux.Handle("GET /api/user/me", authFunc(h.Store, h.GetProfile))
	mux.Handle("GET /api/user/balances", authFunc(h.Store, h.GetBalances))
	mux.Handle("GET /api/user/orders", authFunc(h.Store, h.ListOrders))
	mux.Handle("GET /api/user/orders/{id}", authFunc(h.Store, h.GetOrder))
	mux.Handle("GET /api/user/trades", authFunc(h.Store, h.GetUserTrades))

	// --- Auth-required: trading -------------------------------------------
	mux.Handle("POST /api/orders", authFunc(h.Store, h.PlaceOrder))
	mux.Handle("DELETE /api/orders/{id}", authFunc(h.Store, h.CancelOrder))

	// --- Auth-required: wallet --------------------------------------------
	mux.Handle("POST /api/wallet/deposit", authFunc(h.Store, h.Deposit))
	mux.Handle("POST /api/wallet/withdraw", authFunc(h.Store, h.Withdraw))

	// --- Static UI ---------------------------------------------------------
	// Serves files out of ./static. index.html is returned for "/".
	mux.Handle("GET /", http.FileServer(http.Dir("./static")))

	return CORS(mux)
}
