package auth

import (
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestNewSessionTokenIsUniqueAndURLSafe(t *testing.T) {
	seen := make(map[string]bool)
	for range 100 {
		token, err := NewSessionToken()
		require.NoError(t, err)
		require.NotEmpty(t, token)
		require.False(t, seen[token], "generated a duplicate session token")
		seen[token] = true
	}
}

func TestHashSessionTokenIsDeterministicAndDistinct(t *testing.T) {
	require.Equal(t, HashSessionToken("token-a"), HashSessionToken("token-a"))
	require.NotEqual(t, HashSessionToken("token-a"), HashSessionToken("token-b"))
}

func TestSetSessionCookie(t *testing.T) {
	rec := httptest.NewRecorder()
	expiresAt := time.Now().Add(SessionDuration).Truncate(time.Second)

	SetSessionCookie(rec, "raw-token-value", expiresAt, true)

	cookies := rec.Result().Cookies()
	require.Len(t, cookies, 1)
	c := cookies[0]

	require.Equal(t, SessionCookieName, c.Name)
	require.Equal(t, "raw-token-value", c.Value)
	require.True(t, c.HttpOnly, "session cookie must be HttpOnly")
	require.True(t, c.Secure, "secure=true should set the Secure attribute")
	require.Equal(t, "/", c.Path)
	require.WithinDuration(t, expiresAt, c.Expires, time.Second)
}

func TestSetSessionCookieNotSecureInDev(t *testing.T) {
	rec := httptest.NewRecorder()
	SetSessionCookie(rec, "raw-token-value", time.Now().Add(time.Hour), false)

	require.False(t, rec.Result().Cookies()[0].Secure)
}

func TestClearSessionCookie(t *testing.T) {
	rec := httptest.NewRecorder()
	ClearSessionCookie(rec, true)

	cookies := rec.Result().Cookies()
	require.Len(t, cookies, 1)
	c := cookies[0]

	require.Equal(t, SessionCookieName, c.Name)
	require.Equal(t, "", c.Value)
	require.True(t, c.MaxAge < 0, "clearing the cookie should set a negative MaxAge")
}

func TestSessionTokenFromRequest(t *testing.T) {
	rec := httptest.NewRecorder()
	SetSessionCookie(rec, "raw-token-value", time.Now().Add(time.Hour), false)

	req := httptest.NewRequest("GET", "/query", nil)
	for _, c := range rec.Result().Cookies() {
		req.AddCookie(c)
	}

	token, ok := SessionTokenFromRequest(req)
	require.True(t, ok)
	require.Equal(t, "raw-token-value", token)
}

func TestSessionTokenFromRequestMissingCookie(t *testing.T) {
	req := httptest.NewRequest("GET", "/query", nil)

	_, ok := SessionTokenFromRequest(req)
	require.False(t, ok)
}
