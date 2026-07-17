package graph_test

// Integration tests exercise resolvers directly against a real Postgres
// database (bypassing the HTTP/GraphQL transport layer, which is thin
// generated code). They're gated on TEST_DATABASE_URL and skip themselves
// individually if it isn't set — see AGENTS.md for how to run them.

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/require"
	"github.com/wyattbarnes/wiki/server/graph"
	"github.com/wyattbarnes/wiki/server/graph/model"
	"github.com/wyattbarnes/wiki/server/internal/auth"
	"github.com/wyattbarnes/wiki/server/internal/db/sqlcgen"
	"github.com/wyattbarnes/wiki/server/internal/httpctx"
	"github.com/wyattbarnes/wiki/server/internal/migrate"
)

var testPool *pgxpool.Pool

func TestMain(m *testing.M) {
	code := func() int {
		dbURL := os.Getenv("TEST_DATABASE_URL")
		if dbURL == "" {
			// Every test calls requireDB(t), which skips itself with a
			// clear message, so we still run (and immediately skip) rather
			// than silently exiting the whole binary.
			return m.Run()
		}

		if err := migrate.Up(dbURL); err != nil {
			fmt.Fprintf(os.Stderr, "apply migrations: %v\n", err)
			return 1
		}

		ctx := context.Background()
		pool, err := pgxpool.New(ctx, dbURL)
		if err != nil {
			fmt.Fprintf(os.Stderr, "connect to TEST_DATABASE_URL: %v\n", err)
			return 1
		}
		defer pool.Close()

		// migrate.Up is a schema no-op if already applied, but data from a
		// previous run against a persistent test database would still be
		// there — clear it for a clean slate.
		if _, err := pool.Exec(ctx, `TRUNCATE sessions, password_credentials, users, pages RESTART IDENTITY CASCADE`); err != nil {
			fmt.Fprintf(os.Stderr, "truncate app tables: %v\n", err)
			return 1
		}

		testPool = pool
		return m.Run()
	}()

	os.Exit(code)
}

func requireDB(t *testing.T) {
	t.Helper()
	if testPool == nil {
		t.Skip("TEST_DATABASE_URL not set; skipping integration test")
	}
}

func newResolver(t *testing.T) *graph.Resolver {
	t.Helper()
	requireDB(t)
	return &graph.Resolver{
		DB:           sqlcgen.New(testPool),
		Pool:         testPool,
		Passwords:    auth.NewPasswordHasher("integration-test-pepper"),
		CookieSecure: false,
	}
}

// testRequest simulates one HTTP round trip through httpctx.Middleware, so
// resolvers under test can read/set cookies exactly as they would in
// production.
type testRequest struct {
	ctx context.Context
	rec *httptest.ResponseRecorder
}

func newTestRequest(cookies ...*http.Cookie) *testRequest {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/query", nil)
	for _, c := range cookies {
		req.AddCookie(c)
	}

	var ctx context.Context
	httpctx.Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx = r.Context()
	})).ServeHTTP(rec, req)

	return &testRequest{ctx: ctx, rec: rec}
}

func (tr *testRequest) sessionCookie() *http.Cookie {
	for _, c := range tr.rec.Result().Cookies() {
		if c.Name == auth.SessionCookieName {
			return c
		}
	}
	return nil
}

var usernameSeq atomic.Int64

func uniqueUsername() string {
	return fmt.Sprintf("testuser%d", usernameSeq.Add(1))
}

var slugSeq atomic.Int64

func uniqueSlug() string {
	return fmt.Sprintf("test-page-%d", slugSeq.Add(1))
}

func TestSignUpLoginLogoutMe(t *testing.T) {
	r := newResolver(t)
	username := uniqueUsername()

	signUpReq := newTestRequest()
	user, err := r.UserMutation().SignUp(signUpReq.ctx, &model.UserMutation{}, model.SignUpInput{
		Username: username,
		Password: "correcthorsebatterystaple",
	})
	require.NoError(t, err)
	require.Equal(t, username, user.Username)
	require.Equal(t, model.UserKindHuman, user.Kind)

	sessionCookie := signUpReq.sessionCookie()
	require.NotNil(t, sessionCookie, "signUp should set a session cookie")

	meReq := newTestRequest(sessionCookie)
	me, err := r.UserQuery().Me(meReq.ctx, &model.UserQuery{})
	require.NoError(t, err)
	require.NotNil(t, me)
	require.Equal(t, user.ID, me.ID)

	logoutReq := newTestRequest(sessionCookie)
	ok, err := r.UserMutation().Logout(logoutReq.ctx, &model.UserMutation{})
	require.NoError(t, err)
	require.True(t, ok)

	meAfterLogoutReq := newTestRequest(sessionCookie)
	meAfterLogout, err := r.UserQuery().Me(meAfterLogoutReq.ctx, &model.UserQuery{})
	require.NoError(t, err)
	require.Nil(t, meAfterLogout, "session should be invalidated after logout")
}

func TestSignUpDuplicateUsername(t *testing.T) {
	r := newResolver(t)
	username := uniqueUsername()

	req1 := newTestRequest()
	_, err := r.UserMutation().SignUp(req1.ctx, &model.UserMutation{}, model.SignUpInput{
		Username: username,
		Password: "correcthorsebatterystaple",
	})
	require.NoError(t, err)

	req2 := newTestRequest()
	_, err = r.UserMutation().SignUp(req2.ctx, &model.UserMutation{}, model.SignUpInput{
		Username: username,
		Password: "anotherpassword1",
	})
	require.ErrorContains(t, err, "already taken")
}

func TestSignUpValidation(t *testing.T) {
	cases := []struct {
		name     string
		username string
		password string
		wantErr  string
	}{
		{"short username", "ab", "validpassword1", "username must be"},
		{"long username", strings.Repeat("a", 33), "validpassword1", "username must be"},
		{"short password", "validusername", "short1", "password must be"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := newResolver(t)
			req := newTestRequest()
			_, err := r.UserMutation().SignUp(req.ctx, &model.UserMutation{}, model.SignUpInput{
				Username: tc.username,
				Password: tc.password,
			})
			require.ErrorContains(t, err, tc.wantErr)
		})
	}
}

func TestLoginWrongPassword(t *testing.T) {
	r := newResolver(t)
	username := uniqueUsername()

	signUpReq := newTestRequest()
	_, err := r.UserMutation().SignUp(signUpReq.ctx, &model.UserMutation{}, model.SignUpInput{
		Username: username,
		Password: "correcthorsebatterystaple",
	})
	require.NoError(t, err)

	loginReq := newTestRequest()
	_, err = r.UserMutation().Login(loginReq.ctx, &model.UserMutation{}, model.LoginInput{
		Username: username,
		Password: "wrong-password",
	})
	require.ErrorContains(t, err, "invalid username or password")
}

func TestLoginNonexistentUser(t *testing.T) {
	r := newResolver(t)

	req := newTestRequest()
	_, err := r.UserMutation().Login(req.ctx, &model.UserMutation{}, model.LoginInput{
		Username: uniqueUsername(),
		Password: "whatever-password",
	})
	require.ErrorContains(t, err, "invalid username or password")
}

func TestMeWithoutSession(t *testing.T) {
	r := newResolver(t)

	req := newTestRequest()
	me, err := r.UserQuery().Me(req.ctx, &model.UserQuery{})
	require.NoError(t, err)
	require.Nil(t, me)
}

func TestCreateListAndGetPage(t *testing.T) {
	r := newResolver(t)
	ctx := newTestRequest().ctx
	slug := uniqueSlug()
	content := `{"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"hello world"}]}]}`

	created, err := r.PageMutation().Create(ctx, &model.PageMutation{}, model.NewPage{
		Slug:    slug,
		Title:   "Test Page",
		Content: content,
	})
	require.NoError(t, err)
	require.Equal(t, slug, created.Slug)
	require.JSONEq(t, content, created.Content)

	fetched, err := r.PageQuery().BySlug(ctx, &model.PageQuery{}, slug)
	require.NoError(t, err)
	require.Equal(t, created.ID, fetched.ID)
	require.JSONEq(t, content, fetched.Content)

	all, err := r.PageQuery().All(ctx, &model.PageQuery{})
	require.NoError(t, err)

	found := false
	for _, p := range all {
		if p.ID == created.ID {
			found = true
		}
	}
	require.True(t, found, "created page should show up in the list")
}

func TestCreatePageRejectsInvalidJSON(t *testing.T) {
	r := newResolver(t)
	ctx := newTestRequest().ctx

	_, err := r.PageMutation().Create(ctx, &model.PageMutation{}, model.NewPage{
		Slug:    uniqueSlug(),
		Title:   "Test Page",
		Content: "not json",
	})
	require.ErrorContains(t, err, "content must be valid JSON")
}

func TestGetPageBySlugNotFound(t *testing.T) {
	r := newResolver(t)
	ctx := newTestRequest().ctx

	page, err := r.PageQuery().BySlug(ctx, &model.PageQuery{}, "does-not-exist")
	require.Error(t, err)
	require.Nil(t, page)
}
