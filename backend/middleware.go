package main

import (
	"context"
	"net/http"
	"strings"
)

// ctxKey is an unexported type used as a context key to avoid collisions.
type ctxKey string

const ctxKeyUserID ctxKey = "user_id"

// userIDFromContext returns the authenticated user's ID from the request context,
// or "" if no user is bound to the request. Handlers protected by Auth can rely
// on this returning a non-empty value.
func userIDFromContext(ctx context.Context) string {
	v, _ := ctx.Value(ctxKeyUserID).(string)
	return v
}

// Auth is HTTP middleware that requires a valid Bearer token on the request.
//
// Behavior:
//   - Reads Authorization: Bearer <token> from the request header.
//   - Looks up the token in store.Sessions; if missing, responds 401.
//   - On success, injects the resolved user_id into the request context
//     and calls next. Handlers can read it via userIDFromContext(r.Context()).
//
// This middleware is fully implemented for you. To make it succeed end-to-end,
// your Login handler must populate store.Sessions[token] = user_id.
func Auth(store *Store, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		header := r.Header.Get("Authorization")
		token := strings.TrimSpace(strings.TrimPrefix(header, "Bearer "))
		if token == "" || token == header {
			writeError(w, http.StatusUnauthorized, "missing or malformed Authorization header")
			return
		}

		store.Mu.RLock()
		userID, ok := store.Sessions[token]
		store.Mu.RUnlock()
		if !ok {
			writeError(w, http.StatusUnauthorized, "invalid or expired token")
			return
		}

		ctx := context.WithValue(r.Context(), ctxKeyUserID, userID)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// authFunc is a small convenience for wrapping a HandlerFunc with Auth.
func authFunc(store *Store, h http.HandlerFunc) http.Handler {
	return Auth(store, h)
}

// CORS is permissive CORS middleware suitable for local development.
// Tighten the allowed origin/methods/headers before any real deployment.
func CORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}
