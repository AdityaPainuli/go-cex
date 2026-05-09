package main

// Edge-case tests. e2e_test.go covers the happy paths; this file exhaustively
// probes validation, authorization, orderbook invariants, matching rules and
// filter behavior described in the handler/engine comments.
//
// Every test uses the same skip-if-501 pattern as the base suite, so as you
// implement each handler, the relevant tests light up. A test that depends
// on multiple handlers (e.g. a matching test depends on Register, Login,
// Deposit and PlaceOrder) skips at the first 501 it sees.

import (
	"net/http"
	"testing"
)

// ---------------------------------------------------------------------------
// 1. Register validation
// ---------------------------------------------------------------------------

func TestRegister_EmptyEmail(t *testing.T) {
	srv, _ := newTestServer(t)
	resp, raw := do(t, srv, "POST", "/api/auth/register", "",
		RegisterRequest{Email: "", Password: "supersecret"})
	if resp.StatusCode == http.StatusNotImplemented {
		t.Skip("Register not implemented")
	}
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400 for empty email, got %d: %s", resp.StatusCode, string(raw))
	}
}

func TestRegister_MalformedEmail(t *testing.T) {
	srv, _ := newTestServer(t)
	resp, raw := do(t, srv, "POST", "/api/auth/register", "",
		RegisterRequest{Email: "not-an-email", Password: "supersecret"})
	if resp.StatusCode == http.StatusNotImplemented {
		t.Skip("Register not implemented")
	}
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400 for malformed email, got %d: %s", resp.StatusCode, string(raw))
	}
}

func TestRegister_ShortPassword(t *testing.T) {
	srv, _ := newTestServer(t)
	resp, raw := do(t, srv, "POST", "/api/auth/register", "",
		RegisterRequest{Email: uniqueEmail("short"), Password: "abc"})
	if resp.StatusCode == http.StatusNotImplemented {
		t.Skip("Register not implemented")
	}
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400 for short password, got %d: %s", resp.StatusCode, string(raw))
	}
}

func TestRegister_MissingPassword(t *testing.T) {
	srv, _ := newTestServer(t)
	resp, raw := do(t, srv, "POST", "/api/auth/register", "",
		RegisterRequest{Email: uniqueEmail("nopw"), Password: ""})
	if resp.StatusCode == http.StatusNotImplemented {
		t.Skip("Register not implemented")
	}
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400 for missing password, got %d: %s", resp.StatusCode, string(raw))
	}
}

// ---------------------------------------------------------------------------
// 2. Login validation
// ---------------------------------------------------------------------------

func TestLogin_NonexistentUser(t *testing.T) {
	srv, _ := newTestServer(t)
	resp, raw := do(t, srv, "POST", "/api/auth/login", "",
		LoginRequest{Email: "noone@example.com", Password: "supersecret"})
	if resp.StatusCode == http.StatusNotImplemented {
		t.Skip("Login not implemented")
	}
	// Either 401 (don't reveal which user exists) or 404. Both are reasonable;
	// the spec says "reject 401 if mismatch", so we prefer 401.
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401 for unknown user, got %d: %s", resp.StatusCode, string(raw))
	}
}

func TestLogin_EmptyFields(t *testing.T) {
	srv, _ := newTestServer(t)
	resp, raw := do(t, srv, "POST", "/api/auth/login", "",
		LoginRequest{Email: "", Password: ""})
	if resp.StatusCode == http.StatusNotImplemented {
		t.Skip("Login not implemented")
	}
	if resp.StatusCode < 400 || resp.StatusCode >= 500 {
		t.Fatalf("expected 4xx for empty login, got %d: %s", resp.StatusCode, string(raw))
	}
}

// ---------------------------------------------------------------------------
// 3. Logout
// ---------------------------------------------------------------------------

func TestLogout_NoAuth(t *testing.T) {
	srv, _ := newTestServer(t)
	resp, raw := do(t, srv, "POST", "/api/auth/logout", "", nil)
	expectStatus(t, resp, raw, http.StatusUnauthorized)
}

func TestLogout_Success(t *testing.T) {
	srv, _ := newTestServer(t)
	_, token := registerAndLogin(t, srv, uniqueEmail("logout"), "supersecret")

	resp, raw := do(t, srv, "POST", "/api/auth/logout", token, nil)
	if resp.StatusCode == http.StatusNotImplemented {
		t.Skip("Logout not implemented")
	}
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("expected 204, got %d: %s", resp.StatusCode, string(raw))
	}
}

func TestLogout_InvalidatesToken(t *testing.T) {
	srv, _ := newTestServer(t)
	_, token := registerAndLogin(t, srv, uniqueEmail("logout-inv"), "supersecret")

	// Token is valid before logout.
	resp, raw := do(t, srv, "GET", "/api/user/me", token, nil)
	if resp.StatusCode == http.StatusNotImplemented {
		t.Skip("GetProfile not implemented")
	}
	expectStatus(t, resp, raw, http.StatusOK)

	// Logout.
	resp, raw = do(t, srv, "POST", "/api/auth/logout", token, nil)
	if resp.StatusCode == http.StatusNotImplemented {
		t.Skip("Logout not implemented")
	}
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("logout returned %d: %s", resp.StatusCode, string(raw))
	}

	// Same token should now be rejected.
	resp, raw = do(t, srv, "GET", "/api/user/me", token, nil)
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401 after logout, got %d: %s", resp.StatusCode, string(raw))
	}
}

// ---------------------------------------------------------------------------
// 4. 401 coverage on every protected route
// ---------------------------------------------------------------------------

// All routes that require auth. Each is hit once with no token and once with
// a clearly bogus token; both must return 401. This relies only on the Auth
// middleware, which is wired up out of the box.
func TestProtectedRoutes_NoAuth(t *testing.T) {
	srv, _ := newTestServer(t)

	cases := []struct {
		method, path string
	}{
		{"POST", "/api/auth/logout"},
		{"GET", "/api/user/me"},
		{"GET", "/api/user/balances"},
		{"GET", "/api/user/orders"},
		{"GET", "/api/user/orders/abc"},
		{"GET", "/api/user/trades"},
		{"POST", "/api/orders"},
		{"DELETE", "/api/orders/abc"},
		{"POST", "/api/wallet/deposit"},
		{"POST", "/api/wallet/withdraw"},
	}

	for _, c := range cases {
		t.Run(c.method+" "+c.path, func(t *testing.T) {
			resp, raw := do(t, srv, c.method, c.path, "", nil)
			if resp.StatusCode != http.StatusUnauthorized {
				t.Fatalf("expected 401 with no token, got %d: %s",
					resp.StatusCode, string(raw))
			}

			resp, raw = do(t, srv, c.method, c.path, "totally-not-a-real-token", nil)
			if resp.StatusCode != http.StatusUnauthorized {
				t.Fatalf("expected 401 with bad token, got %d: %s",
					resp.StatusCode, string(raw))
			}
		})
	}
}

// ---------------------------------------------------------------------------
// 5. Wallet validation
// ---------------------------------------------------------------------------

func TestDeposit_ZeroAmount(t *testing.T) {
	srv, _ := newTestServer(t)
	_, token := registerAndLogin(t, srv, uniqueEmail("dep0"), "supersecret")

	resp, raw := do(t, srv, "POST", "/api/wallet/deposit", token,
		DepositRequest{Asset: "USD", Amount: 0})
	if resp.StatusCode == http.StatusNotImplemented {
		t.Skip("Deposit not implemented")
	}
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400 for zero deposit, got %d: %s", resp.StatusCode, string(raw))
	}
}

func TestDeposit_NegativeAmount(t *testing.T) {
	srv, _ := newTestServer(t)
	_, token := registerAndLogin(t, srv, uniqueEmail("depn"), "supersecret")

	resp, raw := do(t, srv, "POST", "/api/wallet/deposit", token,
		DepositRequest{Asset: "USD", Amount: -100})
	if resp.StatusCode == http.StatusNotImplemented {
		t.Skip("Deposit not implemented")
	}
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400 for negative deposit, got %d: %s", resp.StatusCode, string(raw))
	}
}

func TestDeposit_EmptyAsset(t *testing.T) {
	srv, _ := newTestServer(t)
	_, token := registerAndLogin(t, srv, uniqueEmail("depe"), "supersecret")

	resp, raw := do(t, srv, "POST", "/api/wallet/deposit", token,
		DepositRequest{Asset: "", Amount: 100})
	if resp.StatusCode == http.StatusNotImplemented {
		t.Skip("Deposit not implemented")
	}
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400 for empty asset, got %d: %s", resp.StatusCode, string(raw))
	}
}

func TestWithdraw_ZeroAmount(t *testing.T) {
	srv, _ := newTestServer(t)
	_, token := registerAndLogin(t, srv, uniqueEmail("with0"), "supersecret")
	fund(t, srv, token, "USD", 1000)

	resp, raw := do(t, srv, "POST", "/api/wallet/withdraw", token,
		WithdrawRequest{Asset: "USD", Amount: 0})
	if resp.StatusCode == http.StatusNotImplemented {
		t.Skip("Withdraw not implemented")
	}
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400 for zero withdraw, got %d: %s", resp.StatusCode, string(raw))
	}
}

func TestWithdraw_NegativeAmount(t *testing.T) {
	srv, _ := newTestServer(t)
	_, token := registerAndLogin(t, srv, uniqueEmail("withn"), "supersecret")
	fund(t, srv, token, "USD", 1000)

	resp, raw := do(t, srv, "POST", "/api/wallet/withdraw", token,
		WithdrawRequest{Asset: "USD", Amount: -100})
	if resp.StatusCode == http.StatusNotImplemented {
		t.Skip("Withdraw not implemented")
	}
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400 for negative withdraw, got %d: %s", resp.StatusCode, string(raw))
	}
}

func TestWithdraw_NoBalanceEntry(t *testing.T) {
	srv, _ := newTestServer(t)
	_, token := registerAndLogin(t, srv, uniqueEmail("withne"), "supersecret")

	// No deposit at all — the user has no balance row for USD.
	resp, raw := do(t, srv, "POST", "/api/wallet/withdraw", token,
		WithdrawRequest{Asset: "USD", Amount: 1})
	if resp.StatusCode == http.StatusNotImplemented {
		t.Skip("Withdraw not implemented")
	}
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400 when no balance exists, got %d: %s",
			resp.StatusCode, string(raw))
	}
}

// Withdraw must not allow draining locked funds: place an order to lock some
// USD, then verify a withdraw request for the locked portion is rejected.
func TestWithdraw_CannotWithdrawLocked(t *testing.T) {
	srv, _ := newTestServer(t)
	_, token := registerAndLogin(t, srv, uniqueEmail("withlk"), "supersecret")
	fund(t, srv, token, "USD", 10000)

	// Lock 5000 USD by placing a 0.1 BTC bid at 50000.
	resp, raw := do(t, srv, "POST", "/api/orders", token, PlaceOrderRequest{
		Symbol: "BTC-USD", Side: "buy", Type: "limit", Price: 50000, Size: 0.1,
	})
	if resp.StatusCode == http.StatusNotImplemented {
		t.Skip("PlaceOrder not implemented")
	}
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("place order failed: %d %s", resp.StatusCode, string(raw))
	}

	// Available USD is now 5000. Trying to withdraw 6000 must fail.
	resp, raw = do(t, srv, "POST", "/api/wallet/withdraw", token,
		WithdrawRequest{Asset: "USD", Amount: 6000})
	if resp.StatusCode == http.StatusNotImplemented {
		t.Skip("Withdraw not implemented")
	}
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400 (locked funds protected), got %d: %s",
			resp.StatusCode, string(raw))
	}
}

// ---------------------------------------------------------------------------
// 6. Order validation
// ---------------------------------------------------------------------------

func TestPlaceOrder_ZeroSize(t *testing.T) {
	srv, _ := newTestServer(t)
	_, token := registerAndLogin(t, srv, uniqueEmail("oz"), "supersecret")
	fund(t, srv, token, "USD", 100000)

	resp, raw := do(t, srv, "POST", "/api/orders", token, PlaceOrderRequest{
		Symbol: "BTC-USD", Side: "buy", Type: "limit", Price: 50000, Size: 0,
	})
	if resp.StatusCode == http.StatusNotImplemented {
		t.Skip("PlaceOrder not implemented")
	}
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400 for zero size, got %d: %s", resp.StatusCode, string(raw))
	}
}

func TestPlaceOrder_NegativeSize(t *testing.T) {
	srv, _ := newTestServer(t)
	_, token := registerAndLogin(t, srv, uniqueEmail("on"), "supersecret")
	fund(t, srv, token, "USD", 100000)

	resp, raw := do(t, srv, "POST", "/api/orders", token, PlaceOrderRequest{
		Symbol: "BTC-USD", Side: "buy", Type: "limit", Price: 50000, Size: -1,
	})
	if resp.StatusCode == http.StatusNotImplemented {
		t.Skip("PlaceOrder not implemented")
	}
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400 for negative size, got %d: %s", resp.StatusCode, string(raw))
	}
}

func TestPlaceOrder_BelowMinSize(t *testing.T) {
	srv, _ := newTestServer(t)
	_, token := registerAndLogin(t, srv, uniqueEmail("min"), "supersecret")
	fund(t, srv, token, "USD", 100000)

	// BTC-USD MinSize is 0.0001; submit half that.
	resp, raw := do(t, srv, "POST", "/api/orders", token, PlaceOrderRequest{
		Symbol: "BTC-USD", Side: "buy", Type: "limit", Price: 50000, Size: 0.00005,
	})
	if resp.StatusCode == http.StatusNotImplemented {
		t.Skip("PlaceOrder not implemented")
	}
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400 for size below min, got %d: %s", resp.StatusCode, string(raw))
	}
}

func TestPlaceOrder_LimitZeroPrice(t *testing.T) {
	srv, _ := newTestServer(t)
	_, token := registerAndLogin(t, srv, uniqueEmail("p0"), "supersecret")
	fund(t, srv, token, "USD", 100000)

	resp, raw := do(t, srv, "POST", "/api/orders", token, PlaceOrderRequest{
		Symbol: "BTC-USD", Side: "buy", Type: "limit", Price: 0, Size: 0.1,
	})
	if resp.StatusCode == http.StatusNotImplemented {
		t.Skip("PlaceOrder not implemented")
	}
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400 for limit with zero price, got %d: %s",
			resp.StatusCode, string(raw))
	}
}

func TestPlaceOrder_NegativePrice(t *testing.T) {
	srv, _ := newTestServer(t)
	_, token := registerAndLogin(t, srv, uniqueEmail("pn"), "supersecret")
	fund(t, srv, token, "USD", 100000)

	resp, raw := do(t, srv, "POST", "/api/orders", token, PlaceOrderRequest{
		Symbol: "BTC-USD", Side: "buy", Type: "limit", Price: -100, Size: 0.1,
	})
	if resp.StatusCode == http.StatusNotImplemented {
		t.Skip("PlaceOrder not implemented")
	}
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400 for negative price, got %d: %s", resp.StatusCode, string(raw))
	}
}

func TestPlaceOrder_InvalidSide(t *testing.T) {
	srv, _ := newTestServer(t)
	_, token := registerAndLogin(t, srv, uniqueEmail("side"), "supersecret")
	fund(t, srv, token, "USD", 100000)

	resp, raw := do(t, srv, "POST", "/api/orders", token, PlaceOrderRequest{
		Symbol: "BTC-USD", Side: "sideways", Type: "limit", Price: 50000, Size: 0.1,
	})
	if resp.StatusCode == http.StatusNotImplemented {
		t.Skip("PlaceOrder not implemented")
	}
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400 for invalid side, got %d: %s", resp.StatusCode, string(raw))
	}
}

func TestPlaceOrder_InvalidType(t *testing.T) {
	srv, _ := newTestServer(t)
	_, token := registerAndLogin(t, srv, uniqueEmail("type"), "supersecret")
	fund(t, srv, token, "USD", 100000)

	resp, raw := do(t, srv, "POST", "/api/orders", token, PlaceOrderRequest{
		Symbol: "BTC-USD", Side: "buy", Type: "stop-loss", Price: 50000, Size: 0.1,
	})
	if resp.StatusCode == http.StatusNotImplemented {
		t.Skip("PlaceOrder not implemented")
	}
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400 for invalid type, got %d: %s", resp.StatusCode, string(raw))
	}
}

// ---------------------------------------------------------------------------
// 7. Place order locks funds correctly
// ---------------------------------------------------------------------------

// A buy limit must move price*size from Available[quote] to Locked[quote].
func TestPlaceOrder_LocksQuoteOnLimitBuy(t *testing.T) {
	srv, _ := newTestServer(t)
	_, token := registerAndLogin(t, srv, uniqueEmail("lockq"), "supersecret")
	fund(t, srv, token, "USD", 10000)

	resp, raw := do(t, srv, "POST", "/api/orders", token, PlaceOrderRequest{
		Symbol: "BTC-USD", Side: "buy", Type: "limit", Price: 50000, Size: 0.1,
	})
	if resp.StatusCode == http.StatusNotImplemented {
		t.Skip("PlaceOrder not implemented")
	}
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("place order failed: %d %s", resp.StatusCode, string(raw))
	}

	resp, raw = do(t, srv, "GET", "/api/user/balances", token, nil)
	expectStatus(t, resp, raw, http.StatusOK)
	var balances []Balance
	decode(t, raw, &balances)

	for _, b := range balances {
		if b.Asset == "USD" {
			if b.Available != 5000 || b.Locked != 5000 {
				t.Fatalf("expected USD avail=5000 locked=5000, got %+v", b)
			}
			return
		}
	}
	t.Fatalf("no USD balance found: %+v", balances)
}

// A sell limit must move size from Available[base] to Locked[base].
func TestPlaceOrder_LocksBaseOnLimitSell(t *testing.T) {
	srv, _ := newTestServer(t)
	_, token := registerAndLogin(t, srv, uniqueEmail("lockb"), "supersecret")
	fund(t, srv, token, "BTC", 1.0)

	resp, raw := do(t, srv, "POST", "/api/orders", token, PlaceOrderRequest{
		Symbol: "BTC-USD", Side: "sell", Type: "limit", Price: 50000, Size: 0.3,
	})
	if resp.StatusCode == http.StatusNotImplemented {
		t.Skip("PlaceOrder not implemented")
	}
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("place order failed: %d %s", resp.StatusCode, string(raw))
	}

	resp, raw = do(t, srv, "GET", "/api/user/balances", token, nil)
	expectStatus(t, resp, raw, http.StatusOK)
	var balances []Balance
	decode(t, raw, &balances)

	for _, b := range balances {
		if b.Asset == "BTC" {
			if b.Available != 0.7 || b.Locked != 0.3 {
				t.Fatalf("expected BTC avail=0.7 locked=0.3, got %+v", b)
			}
			return
		}
	}
	t.Fatalf("no BTC balance found: %+v", balances)
}

// ---------------------------------------------------------------------------
// 8. Cancel order edges
// ---------------------------------------------------------------------------

func TestCancelOrder_NotFound(t *testing.T) {
	srv, _ := newTestServer(t)
	_, token := registerAndLogin(t, srv, uniqueEmail("cnf"), "supersecret")

	resp, raw := do(t, srv, "DELETE", "/api/orders/does-not-exist", token, nil)
	if resp.StatusCode == http.StatusNotImplemented {
		t.Skip("CancelOrder not implemented")
	}
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("expected 404 for unknown order, got %d: %s",
			resp.StatusCode, string(raw))
	}
}

func TestCancelOrder_AlreadyFilled(t *testing.T) {
	srv, _ := newTestServer(t)

	_, makerTok := registerAndLogin(t, srv, uniqueEmail("cafm"), "supersecret")
	fund(t, srv, makerTok, "BTC", 1.0)
	resp, raw := do(t, srv, "POST", "/api/orders", makerTok, PlaceOrderRequest{
		Symbol: "BTC-USD", Side: "sell", Type: "limit", Price: 50000, Size: 0.1,
	})
	if resp.StatusCode == http.StatusNotImplemented {
		t.Skip("PlaceOrder not implemented")
	}
	var maker PlaceOrderResponse
	decode(t, raw, &maker)

	// Fill it via a taker.
	_, takerTok := registerAndLogin(t, srv, uniqueEmail("caft"), "supersecret")
	fund(t, srv, takerTok, "USD", 10000)
	do(t, srv, "POST", "/api/orders", takerTok, PlaceOrderRequest{
		Symbol: "BTC-USD", Side: "buy", Type: "limit", Price: 50000, Size: 0.1,
	})

	// Now try to cancel the (filled) maker order.
	resp, raw = do(t, srv, "DELETE", "/api/orders/"+maker.Order.ID, makerTok, nil)
	if resp.StatusCode == http.StatusNotImplemented {
		t.Skip("CancelOrder not implemented")
	}
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400 for cancelling filled order, got %d: %s",
			resp.StatusCode, string(raw))
	}
}

func TestCancelOrder_AlreadyCancelled(t *testing.T) {
	srv, _ := newTestServer(t)
	_, token := registerAndLogin(t, srv, uniqueEmail("cac"), "supersecret")
	fund(t, srv, token, "USD", 10000)

	resp, raw := do(t, srv, "POST", "/api/orders", token, PlaceOrderRequest{
		Symbol: "BTC-USD", Side: "buy", Type: "limit", Price: 49000, Size: 0.1,
	})
	if resp.StatusCode == http.StatusNotImplemented {
		t.Skip("PlaceOrder not implemented")
	}
	var placed PlaceOrderResponse
	decode(t, raw, &placed)

	// First cancel — succeeds.
	resp, raw = do(t, srv, "DELETE", "/api/orders/"+placed.Order.ID, token, nil)
	if resp.StatusCode == http.StatusNotImplemented {
		t.Skip("CancelOrder not implemented")
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("first cancel failed: %d %s", resp.StatusCode, string(raw))
	}

	// Second cancel — must fail with 400.
	resp, raw = do(t, srv, "DELETE", "/api/orders/"+placed.Order.ID, token, nil)
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400 on double-cancel, got %d: %s",
			resp.StatusCode, string(raw))
	}
}

// Cancelling a partially-filled order must release ONLY the remaining locked
// portion and leave the already-filled portion as an executed trade.
func TestCancelOrder_PartiallyFilledRemainder(t *testing.T) {
	srv, _ := newTestServer(t)

	_, makerTok := registerAndLogin(t, srv, uniqueEmail("cprm"), "supersecret")
	fund(t, srv, makerTok, "BTC", 1.0)
	resp, raw := do(t, srv, "POST", "/api/orders", makerTok, PlaceOrderRequest{
		Symbol: "BTC-USD", Side: "sell", Type: "limit", Price: 50000, Size: 0.5,
	})
	if resp.StatusCode == http.StatusNotImplemented {
		t.Skip("PlaceOrder not implemented")
	}
	var maker PlaceOrderResponse
	decode(t, raw, &maker)

	// Taker eats 0.2 of it, leaving 0.3 resting.
	_, takerTok := registerAndLogin(t, srv, uniqueEmail("cprt"), "supersecret")
	fund(t, srv, takerTok, "USD", 100000)
	resp, raw = do(t, srv, "POST", "/api/orders", takerTok, PlaceOrderRequest{
		Symbol: "BTC-USD", Side: "buy", Type: "limit", Price: 50000, Size: 0.2,
	})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("taker failed: %d %s", resp.StatusCode, string(raw))
	}

	// Cancel maker's remainder.
	resp, raw = do(t, srv, "DELETE", "/api/orders/"+maker.Order.ID, makerTok, nil)
	if resp.StatusCode == http.StatusNotImplemented {
		t.Skip("CancelOrder not implemented")
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("cancel failed: %d %s", resp.StatusCode, string(raw))
	}
	var cancelled Order
	decode(t, raw, &cancelled)
	if cancelled.Status != OrderStatusCancelled {
		t.Fatalf("expected status=cancelled, got %+v", cancelled)
	}
	if cancelled.FilledSize != 0.2 {
		t.Fatalf("expected filled_size=0.2 preserved on cancel, got %f", cancelled.FilledSize)
	}

	// Maker BTC: started 1.0; sold 0.2 (gone); 0.3 was locked then released; 0.5 remains untouched.
	// So Available should be 0.8, Locked 0.0.
	resp, raw = do(t, srv, "GET", "/api/user/balances", makerTok, nil)
	expectStatus(t, resp, raw, http.StatusOK)
	var balances []Balance
	decode(t, raw, &balances)
	for _, b := range balances {
		if b.Asset == "BTC" {
			if b.Available != 0.8 || b.Locked != 0 {
				t.Fatalf("expected BTC avail=0.8 locked=0 after partial+cancel, got %+v", b)
			}
		}
	}
}

// ---------------------------------------------------------------------------
// 9. Get / list order edges
// ---------------------------------------------------------------------------

func TestGetOrder_NotFound(t *testing.T) {
	srv, _ := newTestServer(t)
	_, token := registerAndLogin(t, srv, uniqueEmail("gnf"), "supersecret")

	resp, raw := do(t, srv, "GET", "/api/user/orders/nonexistent", token, nil)
	if resp.StatusCode == http.StatusNotImplemented {
		t.Skip("GetOrder not implemented")
	}
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("expected 404, got %d: %s", resp.StatusCode, string(raw))
	}
}

// Querying another user's order ID must return 404 (don't leak existence).
func TestGetOrder_OtherUser(t *testing.T) {
	srv, _ := newTestServer(t)

	_, alice := registerAndLogin(t, srv, uniqueEmail("gou-a"), "supersecret")
	fund(t, srv, alice, "USD", 100000)
	resp, raw := do(t, srv, "POST", "/api/orders", alice, PlaceOrderRequest{
		Symbol: "BTC-USD", Side: "buy", Type: "limit", Price: 49000, Size: 0.1,
	})
	if resp.StatusCode == http.StatusNotImplemented {
		t.Skip("PlaceOrder not implemented")
	}
	var placed PlaceOrderResponse
	decode(t, raw, &placed)

	_, bob := registerAndLogin(t, srv, uniqueEmail("gou-b"), "supersecret")
	resp, raw = do(t, srv, "GET", "/api/user/orders/"+placed.Order.ID, bob, nil)
	if resp.StatusCode == http.StatusNotImplemented {
		t.Skip("GetOrder not implemented")
	}
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("expected 404 (not 200/403) when querying someone else's order, got %d: %s",
			resp.StatusCode, string(raw))
	}
}

func TestListOrders_Empty(t *testing.T) {
	srv, _ := newTestServer(t)
	_, token := registerAndLogin(t, srv, uniqueEmail("loe"), "supersecret")

	resp, raw := do(t, srv, "GET", "/api/user/orders", token, nil)
	if resp.StatusCode == http.StatusNotImplemented {
		t.Skip("ListOrders not implemented")
	}
	expectStatus(t, resp, raw, http.StatusOK)

	var orders []Order
	decode(t, raw, &orders)
	if orders == nil {
		t.Fatalf("expected [] not null: %s", string(raw))
	}
	if len(orders) != 0 {
		t.Fatalf("expected empty, got %+v", orders)
	}
}

// Place orders across two markets, then ?symbol=BTC-USD must return only BTC-USD.
func TestListOrders_FilterBySymbol(t *testing.T) {
	srv, _ := newTestServer(t)
	_, token := registerAndLogin(t, srv, uniqueEmail("lofs"), "supersecret")
	fund(t, srv, token, "USD", 100000)

	resp, raw := do(t, srv, "POST", "/api/orders", token, PlaceOrderRequest{
		Symbol: "BTC-USD", Side: "buy", Type: "limit", Price: 49000, Size: 0.05,
	})
	if resp.StatusCode == http.StatusNotImplemented {
		t.Skip("PlaceOrder not implemented")
	}
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("BTC-USD order failed: %d %s", resp.StatusCode, string(raw))
	}
	resp, raw = do(t, srv, "POST", "/api/orders", token, PlaceOrderRequest{
		Symbol: "ETH-USD", Side: "buy", Type: "limit", Price: 3000, Size: 0.1,
	})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("ETH-USD order failed: %d %s", resp.StatusCode, string(raw))
	}

	resp, raw = do(t, srv, "GET", "/api/user/orders?symbol=BTC-USD", token, nil)
	if resp.StatusCode == http.StatusNotImplemented {
		t.Skip("ListOrders not implemented")
	}
	expectStatus(t, resp, raw, http.StatusOK)
	var orders []Order
	decode(t, raw, &orders)
	if len(orders) != 1 || orders[0].Symbol != "BTC-USD" {
		t.Fatalf("expected exactly 1 BTC-USD order, got %+v", orders)
	}
}

// ?status=cancelled must return only cancelled orders.
func TestListOrders_FilterByStatus(t *testing.T) {
	srv, _ := newTestServer(t)
	_, token := registerAndLogin(t, srv, uniqueEmail("lofst"), "supersecret")
	fund(t, srv, token, "USD", 100000)

	// Place two orders.
	resp, raw := do(t, srv, "POST", "/api/orders", token, PlaceOrderRequest{
		Symbol: "BTC-USD", Side: "buy", Type: "limit", Price: 49000, Size: 0.05,
	})
	if resp.StatusCode == http.StatusNotImplemented {
		t.Skip("PlaceOrder not implemented")
	}
	var first PlaceOrderResponse
	decode(t, raw, &first)

	resp, _ = do(t, srv, "POST", "/api/orders", token, PlaceOrderRequest{
		Symbol: "BTC-USD", Side: "buy", Type: "limit", Price: 48000, Size: 0.05,
	})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("second place failed: %d", resp.StatusCode)
	}

	// Cancel the first.
	resp, raw = do(t, srv, "DELETE", "/api/orders/"+first.Order.ID, token, nil)
	if resp.StatusCode == http.StatusNotImplemented {
		t.Skip("CancelOrder not implemented")
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("cancel failed: %d", resp.StatusCode)
	}

	// ?status=cancelled returns 1.
	resp, raw = do(t, srv, "GET", "/api/user/orders?status=cancelled", token, nil)
	if resp.StatusCode == http.StatusNotImplemented {
		t.Skip("ListOrders not implemented")
	}
	expectStatus(t, resp, raw, http.StatusOK)
	var cancelled []Order
	decode(t, raw, &cancelled)
	if len(cancelled) != 1 || cancelled[0].Status != OrderStatusCancelled {
		t.Fatalf("expected 1 cancelled order, got %+v", cancelled)
	}

	// ?status=open returns the other 1.
	resp, raw = do(t, srv, "GET", "/api/user/orders?status=open", token, nil)
	expectStatus(t, resp, raw, http.StatusOK)
	var open []Order
	decode(t, raw, &open)
	if len(open) != 1 || open[0].Status != OrderStatusOpen {
		t.Fatalf("expected 1 open order, got %+v", open)
	}
}

// Most recent order must come first.
func TestListOrders_SortDescByCreatedAt(t *testing.T) {
	srv, _ := newTestServer(t)
	_, token := registerAndLogin(t, srv, uniqueEmail("loso"), "supersecret")
	fund(t, srv, token, "USD", 100000)

	var ids []string
	for i := 0; i < 3; i++ {
		resp, raw := do(t, srv, "POST", "/api/orders", token, PlaceOrderRequest{
			Symbol: "BTC-USD", Side: "buy", Type: "limit",
			Price: 49000 - float64(i*10), Size: 0.01,
		})
		if resp.StatusCode == http.StatusNotImplemented {
			t.Skip("PlaceOrder not implemented")
		}
		if resp.StatusCode != http.StatusCreated {
			t.Fatalf("place %d failed: %d", i, resp.StatusCode)
		}
		var p PlaceOrderResponse
		decode(t, raw, &p)
		ids = append(ids, p.Order.ID)
	}

	resp, raw := do(t, srv, "GET", "/api/user/orders", token, nil)
	if resp.StatusCode == http.StatusNotImplemented {
		t.Skip("ListOrders not implemented")
	}
	expectStatus(t, resp, raw, http.StatusOK)
	var orders []Order
	decode(t, raw, &orders)
	if len(orders) != 3 {
		t.Fatalf("expected 3 orders, got %d", len(orders))
	}
	// Newest first ⇒ ids reversed.
	if orders[0].ID != ids[2] || orders[2].ID != ids[0] {
		t.Fatalf("orders not sorted newest-first: got order %s, %s, %s; expected %s, %s, %s",
			orders[0].ID, orders[1].ID, orders[2].ID,
			ids[2], ids[1], ids[0])
	}
}

// ---------------------------------------------------------------------------
// 10. Orderbook invariants
// ---------------------------------------------------------------------------

// Two bids at the same price must aggregate into ONE level whose Size = sum.
func TestOrderbook_SamePriceAggregation(t *testing.T) {
	srv, _ := newTestServer(t)
	_, alice := registerAndLogin(t, srv, uniqueEmail("agg-a"), "supersecret")
	fund(t, srv, alice, "USD", 100000)
	_, bob := registerAndLogin(t, srv, uniqueEmail("agg-b"), "supersecret")
	fund(t, srv, bob, "USD", 100000)

	resp, _ := do(t, srv, "POST", "/api/orders", alice, PlaceOrderRequest{
		Symbol: "BTC-USD", Side: "buy", Type: "limit", Price: 49000, Size: 0.1,
	})
	if resp.StatusCode == http.StatusNotImplemented {
		t.Skip("PlaceOrder not implemented")
	}
	do(t, srv, "POST", "/api/orders", bob, PlaceOrderRequest{
		Symbol: "BTC-USD", Side: "buy", Type: "limit", Price: 49000, Size: 0.2,
	})

	resp, raw := do(t, srv, "GET", "/api/orderbook/BTC-USD", "", nil)
	if resp.StatusCode == http.StatusNotImplemented {
		t.Skip("GetOrderbook not implemented")
	}
	expectStatus(t, resp, raw, http.StatusOK)
	var ob OrderbookSnapshot
	decode(t, raw, &ob)
	if len(ob.Bids) != 1 {
		t.Fatalf("expected 1 aggregated bid level, got %d: %+v", len(ob.Bids), ob.Bids)
	}
	if ob.Bids[0].Price != 49000 || ob.Bids[0].Size != 0.3 {
		t.Fatalf("expected price=49000 size=0.3 (aggregated), got %+v", ob.Bids[0])
	}
}

// Bids must come back sorted desc, asks asc.
func TestOrderbook_MultipleLevelsSorted(t *testing.T) {
	srv, _ := newTestServer(t)
	_, buyer := registerAndLogin(t, srv, uniqueEmail("mls-b"), "supersecret")
	fund(t, srv, buyer, "USD", 1000000)
	_, seller := registerAndLogin(t, srv, uniqueEmail("mls-s"), "supersecret")
	fund(t, srv, seller, "BTC", 10)

	bidPrices := []float64{48000, 49000, 49500} // posted in order
	askPrices := []float64{51000, 50500, 50100}

	for _, p := range bidPrices {
		resp, _ := do(t, srv, "POST", "/api/orders", buyer, PlaceOrderRequest{
			Symbol: "BTC-USD", Side: "buy", Type: "limit", Price: p, Size: 0.01,
		})
		if resp.StatusCode == http.StatusNotImplemented {
			t.Skip("PlaceOrder not implemented")
		}
		if resp.StatusCode != http.StatusCreated {
			t.Fatalf("post bid %.0f failed: %d", p, resp.StatusCode)
		}
	}
	for _, p := range askPrices {
		resp, _ := do(t, srv, "POST", "/api/orders", seller, PlaceOrderRequest{
			Symbol: "BTC-USD", Side: "sell", Type: "limit", Price: p, Size: 0.01,
		})
		if resp.StatusCode != http.StatusCreated {
			t.Fatalf("post ask %.0f failed: %d", p, resp.StatusCode)
		}
	}

	resp, raw := do(t, srv, "GET", "/api/orderbook/BTC-USD", "", nil)
	if resp.StatusCode == http.StatusNotImplemented {
		t.Skip("GetOrderbook not implemented")
	}
	expectStatus(t, resp, raw, http.StatusOK)
	var ob OrderbookSnapshot
	decode(t, raw, &ob)

	if len(ob.Bids) != 3 {
		t.Fatalf("expected 3 bid levels, got %d", len(ob.Bids))
	}
	for i := 1; i < len(ob.Bids); i++ {
		if ob.Bids[i].Price >= ob.Bids[i-1].Price {
			t.Fatalf("bids not sorted desc: %+v", ob.Bids)
		}
	}
	if len(ob.Asks) != 3 {
		t.Fatalf("expected 3 ask levels, got %d", len(ob.Asks))
	}
	for i := 1; i < len(ob.Asks); i++ {
		if ob.Asks[i].Price <= ob.Asks[i-1].Price {
			t.Fatalf("asks not sorted asc: %+v", ob.Asks)
		}
	}
}

// ?depth=N truncates each side to at most N levels.
func TestOrderbook_DepthTruncation(t *testing.T) {
	srv, _ := newTestServer(t)
	_, buyer := registerAndLogin(t, srv, uniqueEmail("dt"), "supersecret")
	fund(t, srv, buyer, "USD", 1000000)

	for i := 0; i < 5; i++ {
		resp, _ := do(t, srv, "POST", "/api/orders", buyer, PlaceOrderRequest{
			Symbol: "BTC-USD", Side: "buy", Type: "limit",
			Price: 49000 - float64(i*100), Size: 0.01,
		})
		if resp.StatusCode == http.StatusNotImplemented {
			t.Skip("PlaceOrder not implemented")
		}
	}

	resp, raw := do(t, srv, "GET", "/api/orderbook/BTC-USD?depth=2", "", nil)
	if resp.StatusCode == http.StatusNotImplemented {
		t.Skip("GetOrderbook not implemented")
	}
	expectStatus(t, resp, raw, http.StatusOK)
	var ob OrderbookSnapshot
	decode(t, raw, &ob)
	if len(ob.Bids) != 2 {
		t.Fatalf("expected 2 bid levels with depth=2, got %d: %+v", len(ob.Bids), ob.Bids)
	}
	// Top-of-book should be the highest of the 5 prices we posted.
	if ob.Bids[0].Price != 49000 {
		t.Fatalf("expected top bid price 49000, got %+v", ob.Bids[0])
	}
}

// ---------------------------------------------------------------------------
// 11. Matching engine invariants
// ---------------------------------------------------------------------------

// Trade should execute at the *resting* (maker) price even if the taker was
// willing to pay more.
func TestMatching_MakerPriceWins(t *testing.T) {
	srv, _ := newTestServer(t)

	_, makerTok := registerAndLogin(t, srv, uniqueEmail("mpw-m"), "supersecret")
	fund(t, srv, makerTok, "BTC", 1.0)
	resp, _ := do(t, srv, "POST", "/api/orders", makerTok, PlaceOrderRequest{
		Symbol: "BTC-USD", Side: "sell", Type: "limit", Price: 50000, Size: 0.1,
	})
	if resp.StatusCode == http.StatusNotImplemented {
		t.Skip("PlaceOrder not implemented")
	}

	_, takerTok := registerAndLogin(t, srv, uniqueEmail("mpw-t"), "supersecret")
	fund(t, srv, takerTok, "USD", 100000)
	// Aggressive buy at 51000 — willing to pay more than the resting ask.
	resp, raw := do(t, srv, "POST", "/api/orders", takerTok, PlaceOrderRequest{
		Symbol: "BTC-USD", Side: "buy", Type: "limit", Price: 51000, Size: 0.1,
	})
	expectStatus(t, resp, raw, http.StatusCreated)
	var got PlaceOrderResponse
	decode(t, raw, &got)

	if len(got.Trades) != 1 {
		t.Fatalf("expected 1 trade, got %d", len(got.Trades))
	}
	if got.Trades[0].Price != 50000 {
		t.Fatalf("trade should execute at maker price 50000, got %f",
			got.Trades[0].Price)
	}
}

// One taker eating across three resting price levels.
func TestMatching_WalkMultipleLevels(t *testing.T) {
	srv, _ := newTestServer(t)

	_, makerTok := registerAndLogin(t, srv, uniqueEmail("wml-m"), "supersecret")
	fund(t, srv, makerTok, "BTC", 1.0)
	for _, price := range []float64{50000, 50100, 50200} {
		resp, _ := do(t, srv, "POST", "/api/orders", makerTok, PlaceOrderRequest{
			Symbol: "BTC-USD", Side: "sell", Type: "limit", Price: price, Size: 0.05,
		})
		if resp.StatusCode == http.StatusNotImplemented {
			t.Skip("PlaceOrder not implemented")
		}
	}

	_, takerTok := registerAndLogin(t, srv, uniqueEmail("wml-t"), "supersecret")
	fund(t, srv, takerTok, "USD", 100000)
	resp, raw := do(t, srv, "POST", "/api/orders", takerTok, PlaceOrderRequest{
		Symbol: "BTC-USD", Side: "buy", Type: "limit", Price: 50300, Size: 0.15,
	})
	expectStatus(t, resp, raw, http.StatusCreated)

	var got PlaceOrderResponse
	decode(t, raw, &got)
	if len(got.Trades) != 3 {
		t.Fatalf("expected 3 trades walking the book, got %d: %+v",
			len(got.Trades), got.Trades)
	}
	// Trades should be in the order the levels were consumed: 50000, 50100, 50200.
	for i, expectedPrice := range []float64{50000, 50100, 50200} {
		if got.Trades[i].Price != expectedPrice {
			t.Fatalf("trade %d: expected price %.0f, got %f",
				i, expectedPrice, got.Trades[i].Price)
		}
		if got.Trades[i].Size != 0.05 {
			t.Fatalf("trade %d: expected size 0.05, got %f", i, got.Trades[i].Size)
		}
	}
	if got.Order.Status != OrderStatusFilled {
		t.Fatalf("expected taker filled, got %+v", got.Order)
	}

	// Book should now be empty on both sides.
	resp, raw = do(t, srv, "GET", "/api/orderbook/BTC-USD", "", nil)
	expectStatus(t, resp, raw, http.StatusOK)
	var ob OrderbookSnapshot
	decode(t, raw, &ob)
	if len(ob.Bids) != 0 || len(ob.Asks) != 0 {
		t.Fatalf("expected empty book after walk, got %+v", ob)
	}
}

// At equal price, the older order must fill first.
func TestMatching_TimePriorityFIFO(t *testing.T) {
	srv, _ := newTestServer(t)

	_, makerATok := registerAndLogin(t, srv, uniqueEmail("fifo-a"), "supersecret")
	fund(t, srv, makerATok, "BTC", 1.0)
	_, makerBTok := registerAndLogin(t, srv, uniqueEmail("fifo-b"), "supersecret")
	fund(t, srv, makerBTok, "BTC", 1.0)

	// A is placed FIRST.
	resp, raw := do(t, srv, "POST", "/api/orders", makerATok, PlaceOrderRequest{
		Symbol: "BTC-USD", Side: "sell", Type: "limit", Price: 50000, Size: 0.1,
	})
	if resp.StatusCode == http.StatusNotImplemented {
		t.Skip("PlaceOrder not implemented")
	}
	var orderA PlaceOrderResponse
	decode(t, raw, &orderA)

	// B is placed SECOND at the same price.
	resp, raw = do(t, srv, "POST", "/api/orders", makerBTok, PlaceOrderRequest{
		Symbol: "BTC-USD", Side: "sell", Type: "limit", Price: 50000, Size: 0.1,
	})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("maker B place failed: %d", resp.StatusCode)
	}

	// Taker eats exactly one order's worth — must hit A, not B.
	_, takerTok := registerAndLogin(t, srv, uniqueEmail("fifo-t"), "supersecret")
	fund(t, srv, takerTok, "USD", 100000)
	resp, raw = do(t, srv, "POST", "/api/orders", takerTok, PlaceOrderRequest{
		Symbol: "BTC-USD", Side: "buy", Type: "limit", Price: 50000, Size: 0.1,
	})
	expectStatus(t, resp, raw, http.StatusCreated)
	var taker PlaceOrderResponse
	decode(t, raw, &taker)

	if len(taker.Trades) != 1 {
		t.Fatalf("expected 1 trade, got %d", len(taker.Trades))
	}
	if taker.Trades[0].SellOrderID != orderA.Order.ID {
		t.Fatalf("expected maker A's order to fill first (FIFO), got sell_order_id=%s, want %s",
			taker.Trades[0].SellOrderID, orderA.Order.ID)
	}
}

// After a full fill the maker's locked balance should drop to 0; the
// counterparty's locked balance should also be 0 (everything settled).
func TestMatching_LockedReleasedOnFullFill(t *testing.T) {
	srv, _ := newTestServer(t)

	_, makerTok := registerAndLogin(t, srv, uniqueEmail("lrof-m"), "supersecret")
	fund(t, srv, makerTok, "BTC", 1.0)
	resp, _ := do(t, srv, "POST", "/api/orders", makerTok, PlaceOrderRequest{
		Symbol: "BTC-USD", Side: "sell", Type: "limit", Price: 50000, Size: 0.1,
	})
	if resp.StatusCode == http.StatusNotImplemented {
		t.Skip("PlaceOrder not implemented")
	}

	_, takerTok := registerAndLogin(t, srv, uniqueEmail("lrof-t"), "supersecret")
	fund(t, srv, takerTok, "USD", 10000)
	resp, _ = do(t, srv, "POST", "/api/orders", takerTok, PlaceOrderRequest{
		Symbol: "BTC-USD", Side: "buy", Type: "limit", Price: 50000, Size: 0.1,
	})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("taker failed: %d", resp.StatusCode)
	}

	resp, raw := do(t, srv, "GET", "/api/user/balances", makerTok, nil)
	expectStatus(t, resp, raw, http.StatusOK)
	var bals []Balance
	decode(t, raw, &bals)
	for _, b := range bals {
		if b.Locked != 0 {
			t.Fatalf("expected all maker locked=0 after fill, got %+v", b)
		}
	}
}

// Market buy: no resting bid, just wants liquidity at any price.
func TestMatching_MarketBuy(t *testing.T) {
	srv, _ := newTestServer(t)

	_, makerTok := registerAndLogin(t, srv, uniqueEmail("mb-m"), "supersecret")
	fund(t, srv, makerTok, "BTC", 1.0)
	resp, _ := do(t, srv, "POST", "/api/orders", makerTok, PlaceOrderRequest{
		Symbol: "BTC-USD", Side: "sell", Type: "limit", Price: 50000, Size: 0.1,
	})
	if resp.StatusCode == http.StatusNotImplemented {
		t.Skip("PlaceOrder not implemented")
	}

	_, takerTok := registerAndLogin(t, srv, uniqueEmail("mb-t"), "supersecret")
	fund(t, srv, takerTok, "USD", 100000)
	resp, raw := do(t, srv, "POST", "/api/orders", takerTok, PlaceOrderRequest{
		Symbol: "BTC-USD", Side: "buy", Type: "market", Price: 0, Size: 0.1,
	})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("market buy failed: %d %s", resp.StatusCode, string(raw))
	}
	var got PlaceOrderResponse
	decode(t, raw, &got)
	if got.Order.Status != OrderStatusFilled {
		t.Fatalf("expected market buy filled, got %+v", got.Order)
	}
	if len(got.Trades) != 1 || got.Trades[0].Price != 50000 {
		t.Fatalf("expected 1 trade @ 50000, got %+v", got.Trades)
	}
}

// Market sell: opposite direction.
func TestMatching_MarketSell(t *testing.T) {
	srv, _ := newTestServer(t)

	_, makerTok := registerAndLogin(t, srv, uniqueEmail("ms-m"), "supersecret")
	fund(t, srv, makerTok, "USD", 100000)
	resp, _ := do(t, srv, "POST", "/api/orders", makerTok, PlaceOrderRequest{
		Symbol: "BTC-USD", Side: "buy", Type: "limit", Price: 50000, Size: 0.1,
	})
	if resp.StatusCode == http.StatusNotImplemented {
		t.Skip("PlaceOrder not implemented")
	}

	_, takerTok := registerAndLogin(t, srv, uniqueEmail("ms-t"), "supersecret")
	fund(t, srv, takerTok, "BTC", 1.0)
	resp, raw := do(t, srv, "POST", "/api/orders", takerTok, PlaceOrderRequest{
		Symbol: "BTC-USD", Side: "sell", Type: "market", Price: 0, Size: 0.1,
	})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("market sell failed: %d %s", resp.StatusCode, string(raw))
	}
	var got PlaceOrderResponse
	decode(t, raw, &got)
	if got.Order.Status != OrderStatusFilled {
		t.Fatalf("expected market sell filled, got %+v", got.Order)
	}
}

// A market order with not enough opposing liquidity must NOT rest on the book.
// It can only fill what's available; the rest is dropped (status filled or
// partially_filled, but RemainingSize is reported and the order is not added
// to the book).
func TestMatching_MarketOrderInsufficientLiquidity(t *testing.T) {
	srv, _ := newTestServer(t)

	_, makerTok := registerAndLogin(t, srv, uniqueEmail("mil-m"), "supersecret")
	fund(t, srv, makerTok, "BTC", 1.0)
	resp, _ := do(t, srv, "POST", "/api/orders", makerTok, PlaceOrderRequest{
		Symbol: "BTC-USD", Side: "sell", Type: "limit", Price: 50000, Size: 0.05,
	})
	if resp.StatusCode == http.StatusNotImplemented {
		t.Skip("PlaceOrder not implemented")
	}

	_, takerTok := registerAndLogin(t, srv, uniqueEmail("mil-t"), "supersecret")
	fund(t, srv, takerTok, "USD", 100000)
	// Wants 0.10 but only 0.05 is available.
	resp, raw := do(t, srv, "POST", "/api/orders", takerTok, PlaceOrderRequest{
		Symbol: "BTC-USD", Side: "buy", Type: "market", Price: 0, Size: 0.10,
	})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("market buy failed: %d %s", resp.StatusCode, string(raw))
	}

	var got PlaceOrderResponse
	decode(t, raw, &got)
	if len(got.Trades) != 1 || got.Trades[0].Size != 0.05 {
		t.Fatalf("expected 1 partial trade size 0.05, got %+v", got.Trades)
	}
	// Book must remain empty — market remainder is NOT added.
	resp, raw = do(t, srv, "GET", "/api/orderbook/BTC-USD", "", nil)
	expectStatus(t, resp, raw, http.StatusOK)
	var ob OrderbookSnapshot
	decode(t, raw, &ob)
	if len(ob.Bids) != 0 {
		t.Fatalf("market order remainder should NOT rest on the book, got %+v", ob.Bids)
	}
}

// ---------------------------------------------------------------------------
// 12. Trade endpoints
// ---------------------------------------------------------------------------

func TestRecentTrades_UnknownMarket(t *testing.T) {
	srv, _ := newTestServer(t)
	resp, raw := do(t, srv, "GET", "/api/trades/FAKE-XYZ", "", nil)
	if resp.StatusCode == http.StatusNotImplemented {
		t.Skip("GetRecentTrades not implemented")
	}
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("expected 404, got %d: %s", resp.StatusCode, string(raw))
	}
}

// Newest trade first.
func TestRecentTrades_SortDescByCreatedAt(t *testing.T) {
	srv, _ := newTestServer(t)

	_, makerTok := registerAndLogin(t, srv, uniqueEmail("rtsort-m"), "supersecret")
	fund(t, srv, makerTok, "BTC", 1.0)
	for _, price := range []float64{50000, 50100, 50200} {
		resp, _ := do(t, srv, "POST", "/api/orders", makerTok, PlaceOrderRequest{
			Symbol: "BTC-USD", Side: "sell", Type: "limit", Price: price, Size: 0.01,
		})
		if resp.StatusCode == http.StatusNotImplemented {
			t.Skip("PlaceOrder not implemented")
		}
	}

	_, takerTok := registerAndLogin(t, srv, uniqueEmail("rtsort-t"), "supersecret")
	fund(t, srv, takerTok, "USD", 100000)
	// Walk the book to generate three trades in order 50000 -> 50100 -> 50200.
	do(t, srv, "POST", "/api/orders", takerTok, PlaceOrderRequest{
		Symbol: "BTC-USD", Side: "buy", Type: "limit", Price: 50300, Size: 0.03,
	})

	resp, raw := do(t, srv, "GET", "/api/trades/BTC-USD", "", nil)
	if resp.StatusCode == http.StatusNotImplemented {
		t.Skip("GetRecentTrades not implemented")
	}
	expectStatus(t, resp, raw, http.StatusOK)
	var trades []Trade
	decode(t, raw, &trades)
	if len(trades) != 3 {
		t.Fatalf("expected 3 trades, got %d", len(trades))
	}
	// Newest first: 50200 -> 50100 -> 50000.
	for i, expected := range []float64{50200, 50100, 50000} {
		if trades[i].Price != expected {
			t.Fatalf("trade[%d].price = %f, want %f (sort newest-first)",
				i, trades[i].Price, expected)
		}
	}
}

func TestUserTrades_Empty(t *testing.T) {
	srv, _ := newTestServer(t)
	_, token := registerAndLogin(t, srv, uniqueEmail("ute"), "supersecret")

	resp, raw := do(t, srv, "GET", "/api/user/trades", token, nil)
	if resp.StatusCode == http.StatusNotImplemented {
		t.Skip("GetUserTrades not implemented")
	}
	expectStatus(t, resp, raw, http.StatusOK)
	var trades []Trade
	decode(t, raw, &trades)
	if trades == nil {
		t.Fatalf("expected [] not null: %s", string(raw))
	}
	if len(trades) != 0 {
		t.Fatalf("expected empty user trades, got %+v", trades)
	}
}

// User A trades on BTC-USD; user B should NEVER see A's trades on /api/user/trades.
func TestUserTrades_OnlyOwnTrades(t *testing.T) {
	srv, _ := newTestServer(t)

	_, makerTok := registerAndLogin(t, srv, uniqueEmail("oot-m"), "supersecret")
	fund(t, srv, makerTok, "BTC", 1.0)
	resp, _ := do(t, srv, "POST", "/api/orders", makerTok, PlaceOrderRequest{
		Symbol: "BTC-USD", Side: "sell", Type: "limit", Price: 50000, Size: 0.1,
	})
	if resp.StatusCode == http.StatusNotImplemented {
		t.Skip("PlaceOrder not implemented")
	}

	_, takerTok := registerAndLogin(t, srv, uniqueEmail("oot-t"), "supersecret")
	fund(t, srv, takerTok, "USD", 10000)
	do(t, srv, "POST", "/api/orders", takerTok, PlaceOrderRequest{
		Symbol: "BTC-USD", Side: "buy", Type: "limit", Price: 50000, Size: 0.1,
	})

	// A bystander.
	_, eveTok := registerAndLogin(t, srv, uniqueEmail("oot-eve"), "supersecret")
	resp, raw := do(t, srv, "GET", "/api/user/trades", eveTok, nil)
	if resp.StatusCode == http.StatusNotImplemented {
		t.Skip("GetUserTrades not implemented")
	}
	expectStatus(t, resp, raw, http.StatusOK)
	var eveTrades []Trade
	decode(t, raw, &eveTrades)
	if len(eveTrades) != 0 {
		t.Fatalf("Eve should not see other users' trades, got %+v", eveTrades)
	}
}

// Trade across two markets, ?symbol filter on /api/user/trades.
func TestUserTrades_FilterBySymbol(t *testing.T) {
	srv, _ := newTestServer(t)

	_, makerTok := registerAndLogin(t, srv, uniqueEmail("utfs-m"), "supersecret")
	fund(t, srv, makerTok, "BTC", 1.0)
	fund(t, srv, makerTok, "ETH", 10.0)
	for _, sym := range []string{"BTC-USD", "ETH-USD"} {
		price := 50000.0
		if sym == "ETH-USD" {
			price = 3000.0
		}
		resp, _ := do(t, srv, "POST", "/api/orders", makerTok, PlaceOrderRequest{
			Symbol: sym, Side: "sell", Type: "limit", Price: price, Size: 0.05,
		})
		if resp.StatusCode == http.StatusNotImplemented {
			t.Skip("PlaceOrder not implemented")
		}
	}

	_, takerTok := registerAndLogin(t, srv, uniqueEmail("utfs-t"), "supersecret")
	fund(t, srv, takerTok, "USD", 100000)
	do(t, srv, "POST", "/api/orders", takerTok, PlaceOrderRequest{
		Symbol: "BTC-USD", Side: "buy", Type: "limit", Price: 50000, Size: 0.05,
	})
	do(t, srv, "POST", "/api/orders", takerTok, PlaceOrderRequest{
		Symbol: "ETH-USD", Side: "buy", Type: "limit", Price: 3000, Size: 0.05,
	})

	resp, raw := do(t, srv, "GET", "/api/user/trades?symbol=BTC-USD", takerTok, nil)
	if resp.StatusCode == http.StatusNotImplemented {
		t.Skip("GetUserTrades not implemented")
	}
	expectStatus(t, resp, raw, http.StatusOK)
	var trades []Trade
	decode(t, raw, &trades)
	if len(trades) != 1 || trades[0].Symbol != "BTC-USD" {
		t.Fatalf("expected exactly 1 BTC-USD trade, got %+v", trades)
	}
}

// ---------------------------------------------------------------------------
// 13. Ticker
// ---------------------------------------------------------------------------

func TestGetTicker_UnknownMarket(t *testing.T) {
	srv, _ := newTestServer(t)
	resp, raw := do(t, srv, "GET", "/api/markets/FAKE-XYZ/ticker", "", nil)
	if resp.StatusCode == http.StatusNotImplemented {
		t.Skip("GetTicker not implemented")
	}
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("expected 404 for unknown market ticker, got %d: %s",
			resp.StatusCode, string(raw))
	}
}

// After resting a bid and an ask without crossing, the ticker must reflect
// best-bid / best-ask exactly.
func TestTicker_BidAskFromBook(t *testing.T) {
	srv, _ := newTestServer(t)

	_, buyer := registerAndLogin(t, srv, uniqueEmail("tba-b"), "supersecret")
	fund(t, srv, buyer, "USD", 100000)
	resp, _ := do(t, srv, "POST", "/api/orders", buyer, PlaceOrderRequest{
		Symbol: "BTC-USD", Side: "buy", Type: "limit", Price: 49000, Size: 0.05,
	})
	if resp.StatusCode == http.StatusNotImplemented {
		t.Skip("PlaceOrder not implemented")
	}

	_, seller := registerAndLogin(t, srv, uniqueEmail("tba-s"), "supersecret")
	fund(t, srv, seller, "BTC", 1.0)
	do(t, srv, "POST", "/api/orders", seller, PlaceOrderRequest{
		Symbol: "BTC-USD", Side: "sell", Type: "limit", Price: 51000, Size: 0.05,
	})

	resp, raw := do(t, srv, "GET", "/api/markets/BTC-USD/ticker", "", nil)
	if resp.StatusCode == http.StatusNotImplemented {
		t.Skip("GetTicker not implemented")
	}
	expectStatus(t, resp, raw, http.StatusOK)
	var got Ticker
	decode(t, raw, &got)
	if got.BidPrice != 49000 {
		t.Fatalf("expected bid_price=49000, got %f (full: %+v)", got.BidPrice, got)
	}
	if got.AskPrice != 51000 {
		t.Fatalf("expected ask_price=51000, got %f", got.AskPrice)
	}
	if got.LastPrice != 0 {
		t.Fatalf("expected last_price=0 (no trades yet), got %f", got.LastPrice)
	}
}

// ---------------------------------------------------------------------------
// 14. Markets
// ---------------------------------------------------------------------------

// Seeded markets must come back sorted by symbol.
func TestListMarkets_SortOrder(t *testing.T) {
	srv, _ := newTestServer(t)
	resp, raw := do(t, srv, "GET", "/api/markets", "", nil)
	if resp.StatusCode == http.StatusNotImplemented {
		t.Skip("ListMarkets not implemented")
	}
	expectStatus(t, resp, raw, http.StatusOK)
	var markets []Market
	decode(t, raw, &markets)
	for i := 1; i < len(markets); i++ {
		if markets[i].Symbol < markets[i-1].Symbol {
			t.Fatalf("markets not sorted asc by symbol: %+v", markets)
		}
	}
}

// All three seeded markets must be present.
func TestListMarkets_AllSeededPresent(t *testing.T) {
	srv, _ := newTestServer(t)
	resp, raw := do(t, srv, "GET", "/api/markets", "", nil)
	if resp.StatusCode == http.StatusNotImplemented {
		t.Skip("ListMarkets not implemented")
	}
	expectStatus(t, resp, raw, http.StatusOK)
	var markets []Market
	decode(t, raw, &markets)
	want := map[string]bool{"BTC-USD": false, "ETH-USD": false, "ETH-BTC": false}
	for _, m := range markets {
		if _, ok := want[m.Symbol]; ok {
			want[m.Symbol] = true
		}
	}
	for sym, present := range want {
		if !present {
			t.Fatalf("seeded market %s missing from /api/markets: %+v", sym, markets)
		}
	}
}
