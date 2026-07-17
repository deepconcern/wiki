package httpctx

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestMiddlewareMakesRequestAndResponseWriterAvailable(t *testing.T) {
	var gotWriter http.ResponseWriter
	var gotRequest *http.Request

	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotWriter = ResponseWriter(r.Context())
		gotRequest = Request(r.Context())
	})

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/query", nil)

	Middleware(next).ServeHTTP(rec, req)

	require.NotNil(t, gotWriter)
	require.Same(t, rec, gotWriter)
	require.NotNil(t, gotRequest)
	require.Equal(t, req.URL.Path, gotRequest.URL.Path)
}

func TestAccessorsReturnZeroValueWithoutMiddleware(t *testing.T) {
	ctx := context.Background()

	require.Nil(t, ResponseWriter(ctx))
	require.Nil(t, Request(ctx))
}
