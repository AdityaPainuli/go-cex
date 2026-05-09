package main

import "net/http"

// RegisterRequest is the JSON payload for POST /api/auth/register.
type RegisterRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// RegisterResponse is returned on successful registration.
type RegisterResponse struct {
	UserID string `json:"user_id"`
	Email  string `json:"email"`
}

// LoginRequest is the JSON payload for POST /api/auth/login.
type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// LoginResponse is returned on successful login.
type LoginResponse struct {
	Token  string `json:"token"`
	UserID string `json:"user_id"`
}

// Register creates a new user account.
//
// Expected behavior:
//   - Decode RegisterRequest from r.Body (use readJSON).
//   - Validate: email non-empty and looks like an email; password length >= 8.
//   - Reject (409) if store.UsersByEmail already has the email.
//   - Hash the password (e.g. bcrypt) — never store the plaintext.
//   - Generate a unique user ID (e.g. crypto/rand hex or UUID).
//   - Insert into store.Users and store.UsersByEmail under Mu.Lock().
//   - Respond 201 with RegisterResponse{UserID, Email}.
func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	// TODO: implement
	writeError(w, http.StatusNotImplemented, "Register: not implemented")
}

// Login authenticates a user and issues a session token.
//
// Expected behavior:
//   - Decode LoginRequest.
//   - Look up user by email in store.UsersByEmail (read lock).
//   - Compare the supplied password against the stored hash; reject 401 if mismatch.
//   - Generate a random session token.
//   - Persist store.Sessions[token] = user.ID under write lock.
//   - Respond 200 with LoginResponse{Token, UserID}.
//
// The Auth middleware is already wired up to look tokens up here; once Login
// writes to Sessions, every authenticated endpoint will start working.
func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	// TODO: implement
	writeError(w, http.StatusNotImplemented, "Login: not implemented")
}

// Logout invalidates the caller's session token.
//
// Expected behavior:
//   - Read the bearer token from the Authorization header.
//   - Delete it from store.Sessions under write lock.
//   - Respond 204 No Content.
//
// This route is wrapped with the Auth middleware in the router, so by the
// time you get here userIDFromContext(r.Context()) is non-empty.
func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) {
	// TODO: implement
	writeError(w, http.StatusNotImplemented, "Logout: not implemented")
}
