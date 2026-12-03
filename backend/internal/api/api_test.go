package api_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/oneword/backend/internal/api"
	"github.com/oneword/backend/internal/auth"
	"github.com/oneword/backend/internal/storage"
)

type capturedMail struct {
	mu    sync.Mutex
	links map[string]string
}

func (c *capturedMail) SendMagicLink(to, link string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.links[to] = link
	return nil
}

func (c *capturedMail) token(t *testing.T, to string) string {
	t.Helper()
	c.mu.Lock()
	defer c.mu.Unlock()
	u, err := url.Parse(c.links[to])
	if err != nil || u.Query().Get("token") == "" {
		t.Fatalf("no link sent to %q (got %q)", to, c.links[to])
	}
	return u.Query().Get("token")
}

type env struct {
	t     *testing.T
	pool  *pgxpool.Pool
	store *storage.Store
	srv   *httptest.Server
	mail  *capturedMail
}

func newEnv(t *testing.T) *env {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}
	ctx := context.Background()
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		t.Fatal(err)
	}
	cfg.MaxConns = 50 // enough that concurrent requests really overlap in the database
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	if err := storage.Migrate(ctx, pool); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `TRUNCATE users, magic_tokens, sessions, attempts CASCADE`); err != nil {
		t.Fatal(err)
	}

	e := &env{t: t, pool: pool, store: storage.New(pool), mail: &capturedMail{links: map[string]string{}}}
	base, _ := url.Parse("https://app.test/signin")
	e.srv = httptest.NewServer(api.NewServer(e.store, e.mail, base).Handler())
	t.Cleanup(e.srv.Close)
	return e
}

func (e *env) do(method, path, bearer string, body any) (int, map[string]any) {
	e.t.Helper()
	var rdr io.Reader = http.NoBody
	switch b := body.(type) {
	case nil:
	case string:
		rdr = strings.NewReader(b)
	default:
		raw, _ := json.Marshal(b)
		rdr = bytes.NewReader(raw)
	}
	req, _ := http.NewRequest(method, e.srv.URL+path, rdr)
	if bearer != "" {
		req.Header.Set("Authorization", "Bearer "+bearer)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		e.t.Fatal(err)
	}
	defer resp.Body.Close()
	out := map[string]any{}
	json.NewDecoder(resp.Body).Decode(&out)
	return resp.StatusCode, out
}

// insertToken stores a fresh magic token for email without going through the rate-limited endpoint.
func (e *env) insertToken(email string) string {
	e.t.Helper()
	token, hash, err := auth.NewToken()
	if err != nil {
		e.t.Fatal(err)
	}
	if _, err := e.pool.Exec(context.Background(),
		`INSERT INTO magic_tokens (token_hash, email) VALUES ($1, $2)`, hash, email); err != nil {
		e.t.Fatal(err)
	}
	return token
}

func (e *env) login(email string) (session, userID string) {
	e.t.Helper()
	status, body := e.do("POST", "/auth/verify", "", map[string]string{"token": e.insertToken(email)})
	if status != 200 {
		e.t.Fatalf("login: status %d, body %v", status, body)
	}
	return body["session_token"].(string), body["user"].(map[string]any)["id"].(string)
}

func (e *env) count(query string, args ...any) int {
	e.t.Helper()
	var n int
	if err := e.pool.QueryRow(context.Background(), query, args...).Scan(&n); err != nil {
		e.t.Fatal(err)
	}
	return n
}

func parallel(n int, f func(i int)) {
	var wg sync.WaitGroup
	start := make(chan struct{})
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			f(i)
		}()
	}
	close(start)
	wg.Wait()
}

func TestHappyPath(t *testing.T) {
	e := newEnv(t)

	if status, _ := e.do("POST", "/auth/request-link", "", map[string]string{"email": "alice@example.com"}); status != 200 {
		t.Fatalf("request-link: %d", status)
	}
	magic := e.mail.token(t, "alice@example.com")
	status, body := e.do("POST", "/auth/verify", "", map[string]string{"token": magic})
	if status != 200 {
		t.Fatalf("verify: %d %v", status, body)
	}
	session := body["session_token"].(string)

	if status, body := e.do("GET", "/api/me", session, nil); status != 200 || body["user"].(map[string]any)["email"] != "alice@example.com" {
		t.Fatalf("me: %d %v", status, body)
	}

	for _, score := range []float64{0.95, 2.0 / 3} {
		if status, body := e.do("POST", "/api/attempts", session, map[string]any{
			"word_hanzi": "你好", "word_pinyin": "nǐ hǎo", "score": score, "passed": score > 0.7,
		}); status != 201 {
			t.Fatalf("attempt: %d %v", status, body)
		}
	}
	status, body = e.do("GET", "/api/history", session, nil)
	attempts, _ := body["attempts"].([]any)
	if status != 200 || len(attempts) != 2 {
		t.Fatalf("history: %d %v", status, body)
	}
	newest, oldest := attempts[0].(map[string]any), attempts[1].(map[string]any)
	if newest["score"] != 0.667 || oldest["score"] != 0.95 {
		t.Errorf("scores should round-trip exactly (2/3 stored as 0.667): newest %v, oldest %v", newest["score"], oldest["score"])
	}
	tNew, _ := time.Parse(time.RFC3339Nano, newest["attempted_at"].(string))
	tOld, _ := time.Parse(time.RFC3339Nano, oldest["attempted_at"].(string))
	if !tNew.After(tOld) {
		t.Errorf("history should be newest first with sub-second timestamps: %v, %v", newest["attempted_at"], oldest["attempted_at"])
	}

	if n := e.count(`SELECT count(*) FROM magic_tokens WHERE token_hash = $1`, []byte(magic)); n != 0 {
		t.Error("magic token stored in plaintext")
	}
	if n := e.count(`SELECT count(*) FROM sessions WHERE token_hash = $1`, []byte(session)); n != 0 {
		t.Error("session token stored in plaintext")
	}
}

func TestMagicLinkIsSingleUseUnderConcurrency(t *testing.T) {
	for _, existingUser := range []bool{false, true} {
		e := newEnv(t)
		if existingUser {
			e.login("dave@example.com")
		}
		token := e.insertToken("dave@example.com")
		before := e.count(`SELECT count(*) FROM sessions`)

		var mu sync.Mutex
		var ok, rejected int
		parallel(20, func(int) {
			status, _ := e.do("POST", "/auth/verify", "", map[string]string{"token": token})
			mu.Lock()
			defer mu.Unlock()
			switch status {
			case 200:
				ok++
			case 400:
				rejected++
			}
		})
		if ok != 1 || rejected != 19 {
			t.Errorf("existingUser=%v: %d succeeded, %d rejected; want 1 and 19", existingUser, ok, rejected)
		}
		if n := e.count(`SELECT count(*) FROM sessions`) - before; n != 1 {
			t.Errorf("existingUser=%v: %d sessions issued, want 1", existingUser, n)
		}
	}
}

func TestConcurrentFirstLoginCreatesOneUser(t *testing.T) {
	e := newEnv(t)
	tokens := make([]string, 10)
	for i := range tokens {
		tokens[i] = e.insertToken("erin@example.com")
	}

	ids := make([]any, len(tokens))
	statuses := make([]int, len(tokens))
	parallel(len(tokens), func(i int) {
		var body map[string]any
		statuses[i], body = e.do("POST", "/auth/verify", "", map[string]string{"token": tokens[i]})
		if u, ok := body["user"].(map[string]any); ok {
			ids[i] = u["id"]
		}
	})
	for i := range tokens {
		if statuses[i] != 200 || ids[i] != ids[0] {
			t.Errorf("login %d: status %d, user %v (want 200 and %v)", i, statuses[i], ids[i], ids[0])
		}
	}
	if n := e.count(`SELECT count(*) FROM users`); n != 1 {
		t.Errorf("%d users created, want 1", n)
	}
}

func TestVerifyFailuresAreIndistinguishable(t *testing.T) {
	e := newEnv(t)
	used := e.insertToken("frank@example.com")
	e.do("POST", "/auth/verify", "", map[string]string{"token": used})
	expired := e.insertToken("frank@example.com")
	e.pool.Exec(context.Background(), `UPDATE magic_tokens SET created_at = now() - interval '16 minutes'`)
	fresh := e.insertToken("frank@example.com")

	// Sanity check: the unexpired token still works, so the expired one failed because of its age.
	if status, _ := e.do("POST", "/auth/verify", "", map[string]string{"token": fresh}); status != 200 {
		t.Fatalf("fresh token rejected: %d", status)
	}

	var first string
	for name, token := range map[string]string{"used": used, "expired": expired, "unknown": "nope", "empty": ""} {
		status, body := e.do("POST", "/auth/verify", "", map[string]string{"token": token})
		got, _ := json.Marshal(body)
		if status != 400 {
			t.Errorf("%s: status %d, want 400", name, status)
		}
		if first == "" {
			first = string(got)
		} else if string(got) != first {
			t.Errorf("%s: body %s differs from %s", name, got, first)
		}
	}
}

func TestEmailIsNormalizedAndValidated(t *testing.T) {
	e := newEnv(t)

	if status, _ := e.do("POST", "/auth/request-link", "", map[string]string{"email": "  Carol@Example.COM "}); status != 200 {
		t.Fatalf("request-link with mixed case: %d", status)
	}
	status, body := e.do("POST", "/auth/verify", "", map[string]string{"token": e.mail.token(t, "carol@example.com")})
	if status != 200 || body["user"].(map[string]any)["email"] != "carol@example.com" {
		t.Fatalf("verify: %d %v", status, body)
	}

	// Another spelling of the same address is the same mailbox, so it shares the rate limit.
	if status, _ := e.do("POST", "/auth/request-link", "", map[string]string{"email": "CAROL@example.com"}); status != 429 {
		t.Errorf("same address in another case: status %d, want 429", status)
	}
	for _, bad := range []string{"", "not an email; DROP", "Carol <carol@example.com>"} {
		if status, _ := e.do("POST", "/auth/request-link", "", map[string]string{"email": bad}); status != 400 {
			t.Errorf("email %q: status %d, want 400", bad, status)
		}
	}
	if n := e.count(`SELECT count(*) FROM users`); n != 1 {
		t.Errorf("%d users, want 1", n)
	}
}

func TestLinkRequestsAreRateLimitedPerEmail(t *testing.T) {
	e := newEnv(t)

	var mu sync.Mutex
	statuses := map[int]int{}
	parallel(50, func(int) {
		status, _ := e.do("POST", "/auth/request-link", "", map[string]string{"email": "gina@example.com"})
		mu.Lock()
		statuses[status]++
		mu.Unlock()
	})
	if statuses[200] != 1 || statuses[429] != 49 {
		t.Errorf("statuses %v, want one 200 and forty-nine 429", statuses)
	}
	if n := e.count(`SELECT count(*) FROM magic_tokens WHERE email = 'gina@example.com'`); n != 1 {
		t.Errorf("%d tokens stored, want 1", n)
	}
	if status, _ := e.do("POST", "/auth/request-link", "", map[string]string{"email": "hal@example.com"}); status != 200 {
		t.Errorf("another address should not be limited, got %d", status)
	}
}

func TestBadScoresAreRejectedAndNeverCorruptHistory(t *testing.T) {
	e := newEnv(t)
	session, _ := e.login("ivy@example.com")

	post := func(body any) int {
		status, _ := e.do("POST", "/api/attempts", session, body)
		return status
	}
	attempt := func(score any) map[string]any {
		return map[string]any{"word_hanzi": "谢谢", "word_pinyin": "xiè xie", "score": score, "passed": false}
	}

	for _, bad := range []any{1e39, -0.1, 1.0001, 100, "NaN", nil} {
		if status := post(attempt(bad)); status != 400 {
			t.Errorf("score %v: status %d, want 400", bad, status)
		}
	}
	for _, good := range []float64{0, 1} {
		if status := post(attempt(good)); status != 201 {
			t.Errorf("score %v: status %d, want 201", good, status)
		}
	}
	for name, body := range map[string]map[string]any{
		"empty hanzi": {"word_hanzi": "", "word_pinyin": "x", "score": 0.5},
		"long pinyin": {"word_hanzi": "谢", "word_pinyin": strings.Repeat("x", 65), "score": 0.5},
		"NUL byte":    {"word_hanzi": "谢\x00", "word_pinyin": "xiè", "score": 0.5},
	} {
		if status := post(body); status != 400 {
			t.Errorf("%s: status %d, want 400", name, status)
		}
	}

	status, body := e.do("GET", "/api/history", session, nil)
	if attempts, _ := body["attempts"].([]any); status != 200 || len(attempts) != 2 {
		t.Errorf("history after bad posts: %d %v, want 200 with the 2 valid attempts", status, body)
	}
}

func TestOversizedBodyIsRejected(t *testing.T) {
	e := newEnv(t)
	session, _ := e.login("jo@example.com")

	huge := `{"word_hanzi":"` + strings.Repeat("x", 2<<20) + `","word_pinyin":"x","score":0.5}`
	if status, _ := e.do("POST", "/api/attempts", session, huge); status != 413 {
		t.Errorf("2 MB body: status %d, want 413", status)
	}
}

func TestSessionsExpireAndLogoutRevokes(t *testing.T) {
	e := newEnv(t)
	me := func(session string) int {
		status, _ := e.do("GET", "/api/me", session, nil)
		return status
	}

	session, _ := e.login("kim@example.com")
	if got := me(session); got != 200 {
		t.Fatalf("fresh session: %d", got)
	}
	if got := me("not-a-session"); got != 401 {
		t.Errorf("unknown session: %d, want 401", got)
	}
	if status, _ := e.do("GET", "/api/me", "", nil); status != 401 {
		t.Errorf("no credentials: %d, want 401", status)
	}

	e.pool.Exec(context.Background(), `UPDATE sessions SET expires_at = now() - interval '1 second'`)
	if got := me(session); got != 401 {
		t.Errorf("expired session: %d, want 401", got)
	}

	session, _ = e.login("kim@example.com")
	if status, _ := e.do("POST", "/auth/logout", session, nil); status != 204 {
		t.Fatalf("logout: %d, want 204", status)
	}
	if got := me(session); got != 401 {
		t.Errorf("session after logout: %d, want 401", got)
	}
	if status, _ := e.do("POST", "/auth/logout", session, nil); status != 401 {
		t.Errorf("second logout: %d, want 401", status)
	}
}

func TestDeletingUserEndsTheirSessions(t *testing.T) {
	e := newEnv(t)
	session, userID := e.login("lee@example.com")
	other, _ := e.login("mo@example.com")

	if _, err := e.pool.Exec(context.Background(), `DELETE FROM users WHERE id = $1`, userID); err != nil {
		t.Fatal(err)
	}
	if status, _ := e.do("GET", "/api/me", session, nil); status != 401 {
		t.Errorf("deleted user's session: %d, want 401", status)
	}
	if status, _ := e.do("POST", "/api/attempts", session, map[string]any{"word_hanzi": "好", "word_pinyin": "hǎo", "score": 1}); status != 401 {
		t.Errorf("deleted user's attempt: %d, want 401", status)
	}
	if status, _ := e.do("GET", "/api/me", other, nil); status != 200 {
		t.Errorf("other user's session: %d, want 200", status)
	}
}

func TestExpiredRowsAreDeleted(t *testing.T) {
	e := newEnv(t)
	e.login("nia@example.com")
	e.insertToken("nia@example.com")
	e.pool.Exec(context.Background(), `UPDATE sessions SET expires_at = now() - interval '1 second'`)
	e.pool.Exec(context.Background(), `UPDATE magic_tokens SET created_at = now() - interval '1 hour'`)
	e.insertToken("fresh@example.com")
	e.login("fresh@example.com")

	if err := e.store.DeleteExpired(context.Background(), auth.MagicLinkTTL); err != nil {
		t.Fatal(err)
	}
	if n := e.count(`SELECT count(*) FROM sessions`); n != 1 {
		t.Errorf("%d sessions left, want only the live one", n)
	}
	if n := e.count(`SELECT count(*) FROM magic_tokens`); n != 2 {
		t.Errorf("%d magic tokens left, want the 2 recent ones", n)
	}
}
