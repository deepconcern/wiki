// Package httpctx makes the underlying http.ResponseWriter and *http.Request
// available inside gqlgen resolvers (which otherwise only receive a
// context.Context), so resolvers can read and set cookies.
package httpctx

import (
	"context"
	"net/http"
)

type contextKey int

const (
	responseWriterKey contextKey = iota
	requestKey
)

// Middleware stashes the ResponseWriter and Request in the request context.
func Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := context.WithValue(r.Context(), responseWriterKey, w)
		ctx = context.WithValue(ctx, requestKey, r)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func ResponseWriter(ctx context.Context) http.ResponseWriter {
	w, _ := ctx.Value(responseWriterKey).(http.ResponseWriter)
	return w
}

func Request(ctx context.Context) *http.Request {
	r, _ := ctx.Value(requestKey).(*http.Request)
	return r
}
