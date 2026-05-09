package main

import "net/http"

// GetProfile returns the authenticated user's profile (without password hash).
//
// Expected behavior:
//   - userID := userIDFromContext(r.Context())
//   - Look up the user in store.Users under a read lock.
//   - Respond 200 with the *User. The Password field is tagged json:"-" so it
//     will be omitted automatically.
//   - Respond 404 if somehow the user is not found (should be rare since
//     Auth middleware already validated the session).
func (h *Handler) GetProfile(w http.ResponseWriter, r *http.Request) {
	// TODO: implement
	writeError(w, http.StatusNotImplemented, "GetProfile: not implemented")
}
