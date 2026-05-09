package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// ---------------------------------------------------------------------------
// Test harness
// ---------------------------------------------------------------------------

// newTestServer spins up a fresh httptest.Server backed by a fresh Store and
// Engine. Every test gets isolated state.
func newTestServer(t *testing.T) (*httptest.Server, *Store) {
	t.Helper()
	store := NewStore()
	engine := NewEngine()
	handler := NewHandler(store, engine)
	srv := httptest.NewServer(NewRouter(handler))
	t.Cleanup(srv.Close)
	return srv, store
}

// do issues an HTTP request with optional JSON body and bearer token.
// It returns the response and the raw body bytes (already drained / closed).
func do(t *testing.T, srv *httptest.Server, method, path, token string, body any) (*http.Response, []byte) {
	t.Helper()

	var rdr io.Reader
	if body != nil {
		buf, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("marshal body: %v", err)
		}
		rdr = bytes.NewReader(buf)
	}

	req, err := http.NewRequest(method, srv.URL+path, rdr)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	resp, err := srv.Client().Do(req)
	if err != nil {
		t.Fatalf("do request: %v", err)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read body: %v", err)
	}
	return resp, raw
}

// decode unmarshals raw JSON into dst, failing the test on error.
func decode(t *testing.T, raw []byte, dst any) {
	t.Helper()
	if err := json.Unmarshal(raw, dst); err != nil {
		t.Fatalf("decode: %v\nbody: %s", err, string(raw))
	}
}

// expectStatus fails the test with a useful message if the status doesn't match.
func expectStatus(t *testing.T, resp *http.Response, raw []byte, want int) {
	t.Helper()
	if resp.StatusCode != want {
		t.Fatalf("unexpected status: got %d, want %d\nbody: %s",
			resp.StatusCode, want, string(raw))
	}
}

// registerAndLogin creates a user and returns (userID, token). Use this in
// any test that needs an authenticated client. Skips the test if either
// /register or /login is not implemented yet, so trading-flow tests don't
// fail spuriously when auth isn't wired up.
func registerAndLogin(t *testing.T, srv *httptest.Server, email, password string) (string, string) {
	t.Helper()

	resp, raw := do(t, srv, "POST", "/api/auth/register", "",
		RegisterRequest{Email: email, Password: password})
	if resp.StatusCode == http.StatusNotImplemented {
		t.Skipf("Register not implemented yet: %s", string(raw))
	}
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("register failed: status=%d body=%s", resp.StatusCode, string(raw))
	}

	resp, raw = do(t, srv, "POST", "/api/auth/login", "",
		LoginRequest{Email: email, Password: password})
	if resp.StatusCode == http.StatusNotImplemented {
		t.Skipf("Login not implemented yet: %s", string(raw))
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("login failed: status=%d body=%s", resp.StatusCode, string(raw))
	}
	var login LoginResponse
	decode(t, raw, &login)
	if login.Token == "" {
		t.Fatalf("login returned empty token: %s", string(raw))
	}
	return login.UserID, login.Token
}

// fund deposits the given amount of an asset into the user's wallet.
// Skips the test if Deposit is not implemented.
func fund(t *testing.T, srv *httptest.Server, token, asset string, amount float64) {
	t.Helper()
	resp, raw := do(t, srv, "POST", "/api/wallet/deposit", token,
		DepositRequest{Asset: asset, Amount: amount})
	if resp.StatusCode == http.StatusNotImplemented {
		t.Skipf("Deposit not implemented yet: %s", string(raw))
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("deposit failed: status=%d body=%s", resp.StatusCode, string(raw))
	}
}

// uniqueEmail builds a unique email per test invocation so duplicate-email
// rejection in Register doesn't bleed across tests.
func uniqueEmail(prefix string) string {
	return fmt.Sprintf("%s+%d@example.com", prefix, randInt())
}

var randCounter int64

func randInt() int64 {
	randCounter++
	return randCounter
}

// ---------------------------------------------------------------------------
// Health / static
// ---------------------------------------------------------------------------

func TestHealthz(t *testing.T) {
	srv, _ := newTestServer(t)
	resp, raw := do(t, srv, "GET", "/healthz", "", nil)
	expectStatus(t, resp, raw, http.StatusOK)

	var got map[string]string
	decode(t, raw, &got)
	if got["status"] != "ok" {
		t.Fatalf("expected status=ok, got %v", got)
	}
}

func TestStaticIndex(t *testing.T) {
	srv, _ := newTestServer(t)
	resp, raw := do(t, srv, "GET", "/", "", nil)
	expectStatus(t, resp, raw, http.StatusOK)
	if !strings.Contains(strings.ToLower(string(raw)), "<html") {
		t.Fatalf("expected HTML at /, got: %s", string(raw))
	}
}

// ---------------------------------------------------------------------------
// Markets (public, seeded data)
// ---------------------------------------------------------------------------

func TestListMarkets(t *testing.T) {
	srv, _ := newTestServer(t)
	resp, raw := do(t, srv, "GET", "/api/markets", "", nil)
	expectStatus(t, resp, raw, http.StatusOK)

	var got []Market
	decode(t, raw, &got)
	if len(got) < 3 {
		t.Fatalf("expected at least 3 seeded markets, got %d: %s", len(got), string(raw))
	}
	// Look for BTC-USD specifically.
	found := false
	for _, m := range got {
		if m.Symbol == "BTC-USD" {
			found = true
			if m.BaseAsset != "BTC" || m.QuoteAsset != "USD" {
				t.Fatalf("BTC-USD has wrong assets: %+v", m)
			}
		}
	}
	if !found {
		t.Fatalf("BTC-USD not present in seeded markets: %s", string(raw))
	}
}

func TestGetMarket(t *testing.T) {
	srv, _ := newTestServer(t)
	resp, raw := do(t, srv, "GET", "/api/markets/BTC-USD", "", nil)
	expectStatus(t, resp, raw, http.StatusOK)

	var m Market
	decode(t, raw, &m)
	if m.Symbol != "BTC-USD" {
		t.Fatalf("expected BTC-USD, got %s", m.Symbol)
	}
}

func TestGetMarket_NotFound(t *testing.T) {
	srv, _ := newTestServer(t)
	resp, raw := do(t, srv, "GET", "/api/markets/FAKE-XYZ", "", nil)
	if resp.StatusCode == http.StatusNotImplemented {
		t.Skip("GetMarket not implemented")
	}
	expectStatus(t, resp, raw, http.StatusNotFound)
}

func TestGetTicker_EmptyMarket(t *testing.T) {
	srv, _ := newTestServer(t)
	resp, raw := do(t, srv, "GET", "/api/markets/BTC-USD/ticker", "", nil)
	expectStatus(t, resp, raw, http.StatusOK)

	var got Ticker
	decode(t, raw, &got)
	if got.Symbol != "BTC-USD" {
		t.Fatalf("ticker symbol mismatch: %+v", got)
	}
	if got.LastPrice != 0 || got.Volume24h != 0 {
		t.Fatalf("expected zero ticker on empty market, got %+v", got)
	}
}

// ---------------------------------------------------------------------------
// Orderbook (public)
// ---------------------------------------------------------------------------

func TestOrderbook_Empty(t *testing.T) {
	srv, _ := newTestServer(t)
	resp, raw := do(t, srv, "GET", "/api/orderbook/BTC-USD", "", nil)
	expectStatus(t, resp, raw, http.StatusOK)

	var got OrderbookSnapshot
	decode(t, raw, &got)
	if got.Symbol != "BTC-USD" {
		t.Fatalf("symbol mismatch: %+v", got)
	}
	if got.Bids == nil || got.Asks == nil {
		t.Fatalf("bids/asks must be non-nil empty arrays, got %+v", got)
	}
	if len(got.Bids) != 0 || len(got.Asks) != 0 {
		t.Fatalf("expected empty book, got %+v", got)
	}
}

func TestOrderbook_UnknownSymbol(t *testing.T) {
	srv, _ := newTestServer(t)
	resp, raw := do(t, srv, "GET", "/api/orderbook/FAKE-XYZ", "", nil)
	if resp.StatusCode == http.StatusNotImplemented {
		t.Skip("GetOrderbook not implemented")
	}
	expectStatus(t, resp, raw, http.StatusNotFound)
}

// ---------------------------------------------------------------------------
// Auth
// ---------------------------------------------------------------------------

func TestRegister_Success(t *testing.T) {
	srv, _ := newTestServer(t)
	email := uniqueEmail("reg")

	resp, raw := do(t, srv, "POST", "/api/auth/register", "",
		RegisterRequest{Email: email, Password: "supersecret"})
	expectStatus(t, resp, raw, http.StatusCreated)

	var got RegisterResponse
	decode(t, raw, &got)
	if got.UserID == "" {
		t.Fatalf("expected user_id in response, got: %s", string(raw))
	}
	if got.Email != email {
		t.Fatalf("expected email=%s, got %s", email, got.Email)
	}
}

func TestRegister_DuplicateEmail(t *testing.T) {
	srv, _ := newTestServer(t)
	email := uniqueEmail("dup")
	body := RegisterRequest{Email: email, Password: "supersecret"}

	resp, raw := do(t, srv, "POST", "/api/auth/register", "", body)
	if resp.StatusCode == http.StatusNotImplemented {
		t.Skip("Register not implemented")
	}
	expectStatus(t, resp, raw, http.StatusCreated)

	resp, raw = do(t, srv, "POST", "/api/auth/register", "", body)
	if resp.StatusCode != http.StatusConflict && resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 409 or 400 on duplicate email, got %d: %s",
			resp.StatusCode, string(raw))
	}
}

func TestLogin_Success(t *testing.T) {
	srv, _ := newTestServer(t)
	email := uniqueEmail("login")
	password := "supersecret"

	resp, raw := do(t, srv, "POST", "/api/auth/register", "",
		RegisterRequest{Email: email, Password: password})
	if resp.StatusCode == http.StatusNotImplemented {
		t.Skip("Register not implemented")
	}
	expectStatus(t, resp, raw, http.StatusCreated)

	resp, raw = do(t, srv, "POST", "/api/auth/login", "",
		LoginRequest{Email: email, Password: password})
	expectStatus(t, resp, raw, http.StatusOK)

	var got LoginResponse
	decode(t, raw, &got)
	if got.Token == "" || got.UserID == "" {
		t.Fatalf("expected token and user_id, got %+v", got)
	}
}

func TestLogin_WrongPassword(t *testing.T) {
	srv, _ := newTestServer(t)
	email := uniqueEmail("badpw")

	resp, _ := do(t, srv, "POST", "/api/auth/register", "",
		RegisterRequest{Email: email, Password: "supersecret"})
	if resp.StatusCode == http.StatusNotImplemented {
		t.Skip("Register not implemented")
	}

	resp, raw := do(t, srv, "POST", "/api/auth/login", "",
		LoginRequest{Email: email, Password: "WRONG"})
	if resp.StatusCode == http.StatusNotImplemented {
		t.Skip("Login not implemented")
	}
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401 on wrong password, got %d: %s",
			resp.StatusCode, string(raw))
	}
}

// ---------------------------------------------------------------------------
// Auth middleware behavior
// ---------------------------------------------------------------------------

func TestProfile_NoAuth(t *testing.T) {
	srv, _ := newTestServer(t)
	resp, raw := do(t, srv, "GET", "/api/user/me", "", nil)
	expectStatus(t, resp, raw, http.StatusUnauthorized)
}

func TestProfile_BadToken(t *testing.T) {
	srv, _ := newTestServer(t)
	resp, raw := do(t, srv, "GET", "/api/user/me", "not-a-real-token", nil)
	expectStatus(t, resp, raw, http.StatusUnauthorized)
}

func TestProfile_WithAuth(t *testing.T) {
	srv, _ := newTestServer(t)
	userID, token := registerAndLogin(t, srv, uniqueEmail("me"), "supersecret")

	resp, raw := do(t, srv, "GET", "/api/user/me", token, nil)
	expectStatus(t, resp, raw, http.StatusOK)

	var u User
	decode(t, raw, &u)
	if u.ID != userID {
		t.Fatalf("expected user.id=%s, got %s", userID, u.ID)
	}
	if u.Password != "" {
		t.Fatalf("password hash leaked in profile response: %s", string(raw))
	}
}

// ---------------------------------------------------------------------------
// Wallet
// ---------------------------------------------------------------------------

func TestDeposit(t *testing.T) {
	srv, _ := newTestServer(t)
	_, token := registerAndLogin(t, srv, uniqueEmail("dep"), "supersecret")

	resp, raw := do(t, srv, "POST", "/api/wallet/deposit", token,
		DepositRequest{Asset: "USD", Amount: 1000})
	expectStatus(t, resp, raw, http.StatusOK)

	var b Balance
	decode(t, raw, &b)
	if b.Asset != "USD" || b.Available != 1000 {
		t.Fatalf("expected USD/1000 available, got %+v", b)
	}
}

func TestGetBalances_Empty(t *testing.T) {
	srv, _ := newTestServer(t)
	_, token := registerAndLogin(t, srv, uniqueEmail("bal"), "supersecret")

	resp, raw := do(t, srv, "GET", "/api/user/balances", token, nil)
	expectStatus(t, resp, raw, http.StatusOK)

	var balances []Balance
	decode(t, raw, &balances)
	if balances == nil {
		t.Fatalf("balances should be [] not null: %s", string(raw))
	}
	if len(balances) != 0 {
		t.Fatalf("expected empty balances, got %+v", balances)
	}
}

func TestGetBalances_AfterDeposit(t *testing.T) {
	srv, _ := newTestServer(t)
	_, token := registerAndLogin(t, srv, uniqueEmail("bal2"), "supersecret")

	fund(t, srv, token, "USD", 1000)
	fund(t, srv, token, "BTC", 0.5)

	resp, raw := do(t, srv, "GET", "/api/user/balances", token, nil)
	expectStatus(t, resp, raw, http.StatusOK)

	var balances []Balance
	decode(t, raw, &balances)
	if len(balances) != 2 {
		t.Fatalf("expected 2 balances, got %d: %s", len(balances), string(raw))
	}
}

func TestWithdraw_Success(t *testing.T) {
	srv, _ := newTestServer(t)
	_, token := registerAndLogin(t, srv, uniqueEmail("with"), "supersecret")
	fund(t, srv, token, "USD", 1000)

	resp, raw := do(t, srv, "POST", "/api/wallet/withdraw", token,
		WithdrawRequest{Asset: "USD", Amount: 400})
	expectStatus(t, resp, raw, http.StatusOK)

	var b Balance
	decode(t, raw, &b)
	if b.Available != 600 {
		t.Fatalf("expected 600 available after withdrawing 400 from 1000, got %+v", b)
	}
}

func TestWithdraw_InsufficientBalance(t *testing.T) {
	srv, _ := newTestServer(t)
	_, token := registerAndLogin(t, srv, uniqueEmail("withfail"), "supersecret")
	fund(t, srv, token, "USD", 100)

	resp, raw := do(t, srv, "POST", "/api/wallet/withdraw", token,
		WithdrawRequest{Asset: "USD", Amount: 999})
	if resp.StatusCode == http.StatusNotImplemented {
		t.Skip("Withdraw not implemented")
	}
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400 on overdraft, got %d: %s", resp.StatusCode, string(raw))
	}
}

// ---------------------------------------------------------------------------
// Orders
// ---------------------------------------------------------------------------

func TestPlaceOrder_LimitBuy(t *testing.T) {
	srv, _ := newTestServer(t)
	_, token := registerAndLogin(t, srv, uniqueEmail("buy"), "supersecret")
	fund(t, srv, token, "USD", 100000)

	resp, raw := do(t, srv, "POST", "/api/orders", token, PlaceOrderRequest{
		Symbol: "BTC-USD",
		Side:   "buy",
		Type:   "limit",
		Price:  50000,
		Size:   0.1,
	})
	expectStatus(t, resp, raw, http.StatusCreated)

	var got PlaceOrderResponse
	decode(t, raw, &got)
	if got.Order == nil || got.Order.ID == "" {
		t.Fatalf("expected order in response, got %s", string(raw))
	}
	if got.Order.Status != OrderStatusOpen {
		t.Fatalf("expected status=open (no opposing liquidity), got %+v", got.Order)
	}
	if got.Order.RemainingSize != 0.1 {
		t.Fatalf("expected remaining_size=0.1, got %f", got.Order.RemainingSize)
	}
	if got.Trades == nil {
		t.Fatalf("trades should be [] not null: %s", string(raw))
	}
	if len(got.Trades) != 0 {
		t.Fatalf("expected no trades on first order, got %+v", got.Trades)
	}
}

func TestPlaceOrder_InsufficientBalance(t *testing.T) {
	srv, _ := newTestServer(t)
	_, token := registerAndLogin(t, srv, uniqueEmail("poor"), "supersecret")
	// Deposit only 100 USD; try to buy 1 BTC at 50000.
	fund(t, srv, token, "USD", 100)

	resp, raw := do(t, srv, "POST", "/api/orders", token, PlaceOrderRequest{
		Symbol: "BTC-USD",
		Side:   "buy",
		Type:   "limit",
		Price:  50000,
		Size:   1.0,
	})
	if resp.StatusCode == http.StatusNotImplemented {
		t.Skip("PlaceOrder not implemented")
	}
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400 for insufficient balance, got %d: %s",
			resp.StatusCode, string(raw))
	}
}

func TestPlaceOrder_InvalidMarket(t *testing.T) {
	srv, _ := newTestServer(t)
	_, token := registerAndLogin(t, srv, uniqueEmail("invmkt"), "supersecret")
	fund(t, srv, token, "USD", 100000)

	resp, raw := do(t, srv, "POST", "/api/orders", token, PlaceOrderRequest{
		Symbol: "FAKE-XYZ",
		Side:   "buy",
		Type:   "limit",
		Price:  100,
		Size:   1,
	})
	if resp.StatusCode == http.StatusNotImplemented {
		t.Skip("PlaceOrder not implemented")
	}
	if resp.StatusCode != http.StatusBadRequest && resp.StatusCode != http.StatusNotFound {
		t.Fatalf("expected 400 or 404 for unknown market, got %d: %s",
			resp.StatusCode, string(raw))
	}
}

func TestOrderbook_AfterRestingOrder(t *testing.T) {
	srv, _ := newTestServer(t)
	_, token := registerAndLogin(t, srv, uniqueEmail("rest"), "supersecret")
	fund(t, srv, token, "USD", 100000)

	resp, raw := do(t, srv, "POST", "/api/orders", token, PlaceOrderRequest{
		Symbol: "BTC-USD", Side: "buy", Type: "limit", Price: 50000, Size: 0.1,
	})
	if resp.StatusCode == http.StatusNotImplemented {
		t.Skip("PlaceOrder not implemented")
	}
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("place order failed: %d %s", resp.StatusCode, string(raw))
	}

	resp, raw = do(t, srv, "GET", "/api/orderbook/BTC-USD", "", nil)
	expectStatus(t, resp, raw, http.StatusOK)

	var ob OrderbookSnapshot
	decode(t, raw, &ob)
	if len(ob.Bids) != 1 {
		t.Fatalf("expected 1 bid level, got %d: %s", len(ob.Bids), string(raw))
	}
	if ob.Bids[0].Price != 50000 || ob.Bids[0].Size != 0.1 {
		t.Fatalf("bid level mismatch: %+v", ob.Bids[0])
	}
	if len(ob.Asks) != 0 {
		t.Fatalf("expected 0 asks, got %+v", ob.Asks)
	}
}

func TestMatching_FullFill(t *testing.T) {
	srv, _ := newTestServer(t)

	// Maker (sell-side) deposits BTC and rests an ask.
	_, makerTok := registerAndLogin(t, srv, uniqueEmail("maker"), "supersecret")
	fund(t, srv, makerTok, "BTC", 1.0)
	resp, raw := do(t, srv, "POST", "/api/orders", makerTok, PlaceOrderRequest{
		Symbol: "BTC-USD", Side: "sell", Type: "limit", Price: 50000, Size: 0.1,
	})
	if resp.StatusCode == http.StatusNotImplemented {
		t.Skip("PlaceOrder not implemented")
	}
	expectStatus(t, resp, raw, http.StatusCreated)

	// Taker (buy-side) deposits USD and crosses the spread.
	_, takerTok := registerAndLogin(t, srv, uniqueEmail("taker"), "supersecret")
	fund(t, srv, takerTok, "USD", 10000)
	resp, raw = do(t, srv, "POST", "/api/orders", takerTok, PlaceOrderRequest{
		Symbol: "BTC-USD", Side: "buy", Type: "limit", Price: 50000, Size: 0.1,
	})
	expectStatus(t, resp, raw, http.StatusCreated)

	var got PlaceOrderResponse
	decode(t, raw, &got)
	if got.Order.Status != OrderStatusFilled {
		t.Fatalf("expected taker status=filled, got %+v", got.Order)
	}
	if got.Order.RemainingSize != 0 {
		t.Fatalf("expected remaining_size=0, got %f", got.Order.RemainingSize)
	}
	if len(got.Trades) != 1 {
		t.Fatalf("expected 1 trade, got %d: %s", len(got.Trades), string(raw))
	}
	tr := got.Trades[0]
	if tr.Size != 0.1 || tr.Price != 50000 {
		t.Fatalf("trade size/price wrong: %+v", tr)
	}

	// Orderbook should now be empty.
	resp, raw = do(t, srv, "GET", "/api/orderbook/BTC-USD", "", nil)
	expectStatus(t, resp, raw, http.StatusOK)
	var ob OrderbookSnapshot
	decode(t, raw, &ob)
	if len(ob.Bids) != 0 || len(ob.Asks) != 0 {
		t.Fatalf("expected empty book after full fill, got %+v", ob)
	}
}

func TestMatching_BalancesUpdated(t *testing.T) {
	srv, _ := newTestServer(t)

	_, makerTok := registerAndLogin(t, srv, uniqueEmail("balm"), "supersecret")
	fund(t, srv, makerTok, "BTC", 1.0)
	resp, _ := do(t, srv, "POST", "/api/orders", makerTok, PlaceOrderRequest{
		Symbol: "BTC-USD", Side: "sell", Type: "limit", Price: 50000, Size: 0.1,
	})
	if resp.StatusCode == http.StatusNotImplemented {
		t.Skip("PlaceOrder not implemented")
	}

	_, takerTok := registerAndLogin(t, srv, uniqueEmail("balt"), "supersecret")
	fund(t, srv, takerTok, "USD", 10000)
	resp, _ = do(t, srv, "POST", "/api/orders", takerTok, PlaceOrderRequest{
		Symbol: "BTC-USD", Side: "buy", Type: "limit", Price: 50000, Size: 0.1,
	})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("taker order failed")
	}

	// Maker should have 0.9 BTC + 5000 USD (sold 0.1 @ 50000).
	resp, raw := do(t, srv, "GET", "/api/user/balances", makerTok, nil)
	expectStatus(t, resp, raw, http.StatusOK)
	var makerBal []Balance
	decode(t, raw, &makerBal)
	assertBalance(t, makerBal, "BTC", 0.9)
	assertBalance(t, makerBal, "USD", 5000)

	// Taker should have 0.1 BTC + 5000 USD (had 10000, spent 5000).
	resp, raw = do(t, srv, "GET", "/api/user/balances", takerTok, nil)
	expectStatus(t, resp, raw, http.StatusOK)
	var takerBal []Balance
	decode(t, raw, &takerBal)
	assertBalance(t, takerBal, "BTC", 0.1)
	assertBalance(t, takerBal, "USD", 5000)
}

func TestMatching_PartialFill(t *testing.T) {
	srv, _ := newTestServer(t)

	_, makerTok := registerAndLogin(t, srv, uniqueEmail("pfm"), "supersecret")
	fund(t, srv, makerTok, "BTC", 1.0)
	resp, _ := do(t, srv, "POST", "/api/orders", makerTok, PlaceOrderRequest{
		Symbol: "BTC-USD", Side: "sell", Type: "limit", Price: 50000, Size: 0.5,
	})
	if resp.StatusCode == http.StatusNotImplemented {
		t.Skip("PlaceOrder not implemented")
	}

	_, takerTok := registerAndLogin(t, srv, uniqueEmail("pft"), "supersecret")
	fund(t, srv, takerTok, "USD", 100000)
	resp, raw := do(t, srv, "POST", "/api/orders", takerTok, PlaceOrderRequest{
		Symbol: "BTC-USD", Side: "buy", Type: "limit", Price: 50000, Size: 0.2,
	})
	expectStatus(t, resp, raw, http.StatusCreated)

	var got PlaceOrderResponse
	decode(t, raw, &got)
	if got.Order.Status != OrderStatusFilled {
		t.Fatalf("expected taker fully filled, got %+v", got.Order)
	}

	// Maker order should be partially filled and remain on the book.
	resp, raw = do(t, srv, "GET", "/api/orderbook/BTC-USD", "", nil)
	expectStatus(t, resp, raw, http.StatusOK)
	var ob OrderbookSnapshot
	decode(t, raw, &ob)
	if len(ob.Asks) != 1 {
		t.Fatalf("expected 1 ask resting (partial), got %+v", ob)
	}
	if ob.Asks[0].Size != 0.3 {
		t.Fatalf("expected 0.3 BTC remaining at 50000, got %+v", ob.Asks[0])
	}
}

func TestCancelOrder(t *testing.T) {
	srv, _ := newTestServer(t)
	_, token := registerAndLogin(t, srv, uniqueEmail("cancel"), "supersecret")
	fund(t, srv, token, "USD", 100000)

	resp, raw := do(t, srv, "POST", "/api/orders", token, PlaceOrderRequest{
		Symbol: "BTC-USD", Side: "buy", Type: "limit", Price: 49000, Size: 0.1,
	})
	if resp.StatusCode == http.StatusNotImplemented {
		t.Skip("PlaceOrder not implemented")
	}
	expectStatus(t, resp, raw, http.StatusCreated)
	var placed PlaceOrderResponse
	decode(t, raw, &placed)

	resp, raw = do(t, srv, "DELETE", "/api/orders/"+placed.Order.ID, token, nil)
	expectStatus(t, resp, raw, http.StatusOK)

	var cancelled Order
	decode(t, raw, &cancelled)
	if cancelled.Status != OrderStatusCancelled {
		t.Fatalf("expected status=cancelled, got %+v", cancelled)
	}

	// Book should now be empty.
	resp, raw = do(t, srv, "GET", "/api/orderbook/BTC-USD", "", nil)
	expectStatus(t, resp, raw, http.StatusOK)
	var ob OrderbookSnapshot
	decode(t, raw, &ob)
	if len(ob.Bids) != 0 {
		t.Fatalf("expected empty book after cancel, got %+v", ob)
	}

	// Locked balance should be released.
	resp, raw = do(t, srv, "GET", "/api/user/balances", token, nil)
	expectStatus(t, resp, raw, http.StatusOK)
	var balances []Balance
	decode(t, raw, &balances)
	for _, b := range balances {
		if b.Asset == "USD" && b.Locked != 0 {
			t.Fatalf("expected USD locked=0 after cancel, got %+v", b)
		}
	}
}

func TestCancelOrder_NotOwner(t *testing.T) {
	srv, _ := newTestServer(t)
	_, alice := registerAndLogin(t, srv, uniqueEmail("alice"), "supersecret")
	fund(t, srv, alice, "USD", 100000)

	resp, raw := do(t, srv, "POST", "/api/orders", alice, PlaceOrderRequest{
		Symbol: "BTC-USD", Side: "buy", Type: "limit", Price: 49000, Size: 0.1,
	})
	if resp.StatusCode == http.StatusNotImplemented {
		t.Skip("PlaceOrder not implemented")
	}
	var placed PlaceOrderResponse
	decode(t, raw, &placed)

	_, bob := registerAndLogin(t, srv, uniqueEmail("bob"), "supersecret")
	resp, raw = do(t, srv, "DELETE", "/api/orders/"+placed.Order.ID, bob, nil)
	if resp.StatusCode == http.StatusNotImplemented {
		t.Skip("CancelOrder not implemented")
	}
	if resp.StatusCode != http.StatusForbidden && resp.StatusCode != http.StatusNotFound {
		t.Fatalf("expected 403 or 404 cancelling other user's order, got %d: %s",
			resp.StatusCode, string(raw))
	}
}

func TestListOrders(t *testing.T) {
	srv, _ := newTestServer(t)
	_, token := registerAndLogin(t, srv, uniqueEmail("listo"), "supersecret")
	fund(t, srv, token, "USD", 100000)

	for i := 0; i < 3; i++ {
		resp, _ := do(t, srv, "POST", "/api/orders", token, PlaceOrderRequest{
			Symbol: "BTC-USD", Side: "buy", Type: "limit",
			Price: 49000 - float64(i*10), Size: 0.01,
		})
		if resp.StatusCode == http.StatusNotImplemented {
			t.Skip("PlaceOrder not implemented")
		}
		if resp.StatusCode != http.StatusCreated {
			t.Fatalf("place order %d failed: %d", i, resp.StatusCode)
		}
	}

	resp, raw := do(t, srv, "GET", "/api/user/orders", token, nil)
	expectStatus(t, resp, raw, http.StatusOK)
	var orders []Order
	decode(t, raw, &orders)
	if len(orders) != 3 {
		t.Fatalf("expected 3 orders, got %d: %s", len(orders), string(raw))
	}
}

func TestGetOrder(t *testing.T) {
	srv, _ := newTestServer(t)
	_, token := registerAndLogin(t, srv, uniqueEmail("geto"), "supersecret")
	fund(t, srv, token, "USD", 100000)

	resp, raw := do(t, srv, "POST", "/api/orders", token, PlaceOrderRequest{
		Symbol: "BTC-USD", Side: "buy", Type: "limit", Price: 49000, Size: 0.05,
	})
	if resp.StatusCode == http.StatusNotImplemented {
		t.Skip("PlaceOrder not implemented")
	}
	expectStatus(t, resp, raw, http.StatusCreated)
	var placed PlaceOrderResponse
	decode(t, raw, &placed)

	resp, raw = do(t, srv, "GET", "/api/user/orders/"+placed.Order.ID, token, nil)
	expectStatus(t, resp, raw, http.StatusOK)
	var got Order
	decode(t, raw, &got)
	if got.ID != placed.Order.ID {
		t.Fatalf("ID mismatch: got %s, want %s", got.ID, placed.Order.ID)
	}
}

// ---------------------------------------------------------------------------
// Trades
// ---------------------------------------------------------------------------

func TestRecentTrades_Empty(t *testing.T) {
	srv, _ := newTestServer(t)
	resp, raw := do(t, srv, "GET", "/api/trades/BTC-USD", "", nil)
	expectStatus(t, resp, raw, http.StatusOK)

	var trades []Trade
	decode(t, raw, &trades)
	if trades == nil {
		t.Fatalf("expected [] not null: %s", string(raw))
	}
	if len(trades) != 0 {
		t.Fatalf("expected no trades on fresh server, got %+v", trades)
	}
}

func TestRecentTrades_AfterMatch(t *testing.T) {
	srv, _ := newTestServer(t)

	_, makerTok := registerAndLogin(t, srv, uniqueEmail("rtm"), "supersecret")
	fund(t, srv, makerTok, "BTC", 1.0)
	resp, _ := do(t, srv, "POST", "/api/orders", makerTok, PlaceOrderRequest{
		Symbol: "BTC-USD", Side: "sell", Type: "limit", Price: 50000, Size: 0.1,
	})
	if resp.StatusCode == http.StatusNotImplemented {
		t.Skip("PlaceOrder not implemented")
	}

	_, takerTok := registerAndLogin(t, srv, uniqueEmail("rtt"), "supersecret")
	fund(t, srv, takerTok, "USD", 10000)
	do(t, srv, "POST", "/api/orders", takerTok, PlaceOrderRequest{
		Symbol: "BTC-USD", Side: "buy", Type: "limit", Price: 50000, Size: 0.1,
	})

	resp, raw := do(t, srv, "GET", "/api/trades/BTC-USD", "", nil)
	expectStatus(t, resp, raw, http.StatusOK)
	var trades []Trade
	decode(t, raw, &trades)
	if len(trades) != 1 {
		t.Fatalf("expected 1 public trade, got %d: %s", len(trades), string(raw))
	}
	if trades[0].Size != 0.1 || trades[0].Price != 50000 {
		t.Fatalf("trade fields wrong: %+v", trades[0])
	}
}

func TestUserTradeHistory(t *testing.T) {
	srv, _ := newTestServer(t)

	_, makerTok := registerAndLogin(t, srv, uniqueEmail("uthm"), "supersecret")
	fund(t, srv, makerTok, "BTC", 1.0)
	resp, _ := do(t, srv, "POST", "/api/orders", makerTok, PlaceOrderRequest{
		Symbol: "BTC-USD", Side: "sell", Type: "limit", Price: 50000, Size: 0.1,
	})
	if resp.StatusCode == http.StatusNotImplemented {
		t.Skip("PlaceOrder not implemented")
	}

	_, takerTok := registerAndLogin(t, srv, uniqueEmail("utht"), "supersecret")
	fund(t, srv, takerTok, "USD", 10000)
	do(t, srv, "POST", "/api/orders", takerTok, PlaceOrderRequest{
		Symbol: "BTC-USD", Side: "buy", Type: "limit", Price: 50000, Size: 0.1,
	})

	// Each user should see exactly one trade.
	for _, tok := range []string{makerTok, takerTok} {
		resp, raw := do(t, srv, "GET", "/api/user/trades", tok, nil)
		if resp.StatusCode == http.StatusNotImplemented {
			t.Skip("GetUserTrades not implemented")
		}
		expectStatus(t, resp, raw, http.StatusOK)
		var trades []Trade
		decode(t, raw, &trades)
		if len(trades) != 1 {
			t.Fatalf("expected 1 trade for user, got %d: %s", len(trades), string(raw))
		}
	}
}

// ---------------------------------------------------------------------------
// Ticker after a trade
// ---------------------------------------------------------------------------

func TestTicker_AfterTrade(t *testing.T) {
	srv, _ := newTestServer(t)

	_, makerTok := registerAndLogin(t, srv, uniqueEmail("tickm"), "supersecret")
	fund(t, srv, makerTok, "BTC", 1.0)
	resp, _ := do(t, srv, "POST", "/api/orders", makerTok, PlaceOrderRequest{
		Symbol: "BTC-USD", Side: "sell", Type: "limit", Price: 50000, Size: 0.1,
	})
	if resp.StatusCode == http.StatusNotImplemented {
		t.Skip("PlaceOrder not implemented")
	}

	_, takerTok := registerAndLogin(t, srv, uniqueEmail("tickt"), "supersecret")
	fund(t, srv, takerTok, "USD", 10000)
	do(t, srv, "POST", "/api/orders", takerTok, PlaceOrderRequest{
		Symbol: "BTC-USD", Side: "buy", Type: "limit", Price: 50000, Size: 0.1,
	})

	resp, raw := do(t, srv, "GET", "/api/markets/BTC-USD/ticker", "", nil)
	expectStatus(t, resp, raw, http.StatusOK)
	var got Ticker
	decode(t, raw, &got)
	if got.LastPrice != 50000 {
		t.Fatalf("expected last_price=50000, got %+v", got)
	}
	if got.Volume24h != 0.1 {
		t.Fatalf("expected volume_24h=0.1, got %+v", got)
	}
}

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

func assertBalance(t *testing.T, balances []Balance, asset string, wantAvail float64) {
	t.Helper()
	for _, b := range balances {
		if b.Asset == asset {
			if b.Available != wantAvail {
				t.Fatalf("balance[%s].available = %f, want %f (full: %+v)",
					asset, b.Available, wantAvail, b)
			}
			return
		}
	}
	t.Fatalf("no balance for asset %s in %+v", asset, balances)
}
