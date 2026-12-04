package api_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"runtime"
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

func (c *capturedMail) link(t *testing.T, to string) string {
	t.Helper()
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.links[to] == "" {
		t.Fatalf("no link sent to %q", to)
	}
	return c.links[to]
}

func (c *capturedMail) token(t *testing.T, to string) string {
	t.Helper()
	link := c.link(t, to)
	u, err := url.Parse(link)
	if err != nil || u.Query().Get("token") == "" {
		t.Fatalf("no token in link %q", link)
	}
	return u.Query().Get("token")
}

func TestMain(m *testing.M) {
	if os.Getenv("TEST_DATABASE_URL") == "" {
		fmt.Fprintln(os.Stderr, "TEST_DATABASE_URL is required (Postgres). Refusing to skip the API suite silently.")
		os.Exit(1)
	}
	os.Exit(m.Run())
}

const raceTries = 20

type env struct {
	t      *testing.T
	pool   *pgxpool.Pool
	store  *storage.Store
	apiSrv *api.Server
	srv    *httptest.Server
	mail   *capturedMail
}

func newEnv(t *testing.T) *env {
	t.Helper()
	return newEnvWith(t, nil)
}

func newEnvWith(t *testing.T, trusted []*net.IPNet) *env {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	ctx := context.Background()
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		t.Fatal(err)
	}
	cfg.MaxConns = 25 // enough that concurrent requests overlap; low enough to loop race tests
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	if err := storage.Migrate(ctx, pool); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `TRUNCATE users, magic_tokens, sessions, attempts, link_issuances CASCADE`); err != nil {
		t.Fatal(err)
	}

	e := &env{t: t, pool: pool, store: storage.New(pool), mail: &capturedMail{links: map[string]string{}}}
	base, _ := url.Parse("https://app.test/signin")
	e.apiSrv = api.NewServer(e.store, e.mail, base).WithTrustedProxies(trusted)
	e.srv = httptest.NewServer(e.apiSrv.Handler())
	t.Cleanup(func() {
		e.srv.Close()
		e.apiSrv.Close()
	})
	return e
}

func (e *env) do(method, path, bearer string, body any) (int, map[string]any) {
	e.t.Helper()
	return e.doReq(method, path, body, func(req *http.Request) {
		if bearer != "" {
			req.Header.Set("Authorization", "Bearer "+bearer)
		}
	})
}

func (e *env) doIP(method, path, ip string, body any) (int, map[string]any) {
	e.t.Helper()
	return e.doReq(method, path, body, func(req *http.Request) {
		req.RemoteAddr = net.JoinHostPort(ip, "1")
	})
}

func (e *env) exchange(method, path, bearer, scheme, ip string, body any) (int, map[string]any) {
	e.t.Helper()
	return e.doReq(method, path, body, func(req *http.Request) {
		if bearer != "" {
			req.Header.Set("Authorization", scheme+bearer)
		}
		if ip != "" {
			req.RemoteAddr = net.JoinHostPort(ip, "1")
		}
	})
}

func (e *env) doReq(method, path string, body any, mutate func(*http.Request)) (int, map[string]any) {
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
	req, err := http.NewRequest(method, e.srv.URL+path, rdr)
	if err != nil {
		e.t.Fatal(err)
	}
	direct := false
	if mutate != nil {
		mutate(req)
		direct = req.RemoteAddr != ""
	}
	read := func(resp *http.Response) (int, map[string]any) {
		defer resp.Body.Close()
		out := map[string]any{}
		json.NewDecoder(resp.Body).Decode(&out)
		return resp.StatusCode, out
	}
	if direct {
		rec := httptest.NewRecorder()
		e.srv.Config.Handler.ServeHTTP(rec, req)
		return read(rec.Result())
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		e.t.Fatal(err)
	}
	return read(resp)
}

func (e *env) doIPRetry(method, path, ip string, body any) (int, string) {
	e.t.Helper()
	return e.doRetry(method, path, body, func(req *http.Request) {
		req.RemoteAddr = net.JoinHostPort(ip, "1")
	})
}

func (e *env) doRetry(method, path string, body any, mutate func(*http.Request)) (int, string) {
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
	req, err := http.NewRequest(method, e.srv.URL+path, rdr)
	if err != nil {
		e.t.Fatal(err)
	}
	direct := false
	if mutate != nil {
		mutate(req)
		direct = req.RemoteAddr != ""
	}
	if direct {
		rec := httptest.NewRecorder()
		e.srv.Config.Handler.ServeHTTP(rec, req)
		return rec.Code, rec.Header().Get("Retry-After")
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		e.t.Fatal(err)
	}
	defer resp.Body.Close()
	return resp.StatusCode, resp.Header.Get("Retry-After")
}

// insertToken stores a fresh magic token for email without going through the rate-limited endpoint.
func (e *env) insertToken(email string) string {
	e.t.Helper()
	token, hash, err := auth.NewToken()
	if err != nil {
		e.t.Fatal(err)
	}
	if _, err := e.pool.Exec(context.Background(),
		`INSERT INTO magic_tokens (token_hash, email, mailbox) VALUES ($1, $2, $3)`, hash, email, auth.Mailbox(email)); err != nil {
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
	link := e.mail.link(t, "alice@example.com")
	if !strings.HasPrefix(link, "https://app.test/signin?") {
		t.Fatalf("link %q should start with LINK_BASE_URL", link)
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
	const email = "dave@example.com"
	sessionsFor := `SELECT count(*) FROM sessions s JOIN users u ON u.id = s.user_id WHERE u.email = $1`
	for _, existingUser := range []bool{false, true} {
		for try := 0; try < raceTries; try++ {
			t.Run(fmt.Sprintf("existing=%v/%d", existingUser, try), func(t *testing.T) {
				e := newEnv(t)
				if existingUser {
					e.login(email)
				}
				token := e.insertToken(email)
				before := e.count(sessionsFor, email)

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
					t.Fatalf("%d succeeded, %d rejected; want 1 and 19", ok, rejected)
				}
				if n := e.count(sessionsFor, email) - before; n != 1 {
					t.Fatalf("%d sessions issued, want 1", n)
				}
			})
		}
	}
}

func TestConcurrentFirstLoginCreatesOneUser(t *testing.T) {
	for try := 0; try < raceTries; try++ {
		t.Run(fmt.Sprintf("%d", try), func(t *testing.T) {
			e := newEnv(t)
			tokens := make([]string, 20)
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
					t.Fatalf("login %d: status %d, user %v (want 200 and %v)", i, statuses[i], ids[i], ids[0])
				}
			}
			if n := e.count(`SELECT count(*) FROM users`); n != 1 {
				t.Fatalf("%d users created, want 1", n)
			}
		})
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
	for try := 0; try < raceTries; try++ {
		t.Run(fmt.Sprintf("store/%d", try), func(t *testing.T) {
			e := newEnv(t)
			var mu sync.Mutex
			var issued int
			parallel(80, func(i int) {
				_, hash, err := auth.NewToken()
				if err != nil {
					t.Error(err)
					return
				}
				ok, _, err := e.store.IssueMagicToken(context.Background(), hash, "gina@example.com", "gina@example.com")
				if err != nil {
					t.Error(err)
					return
				}
				if ok {
					mu.Lock()
					issued++
					mu.Unlock()
				}
			})
			if issued != 1 {
				t.Fatalf("issued %d, want 1", issued)
			}
			if n := e.count(`SELECT count(*) FROM magic_tokens WHERE email = 'gina@example.com'`); n != 1 {
				t.Fatalf("%d tokens stored, want 1", n)
			}
		})
	}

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
		t.Errorf("HTTP statuses %v, want one 200 and forty-nine 429", statuses)
	}
	if status, _ := e.do("POST", "/auth/request-link", "", map[string]string{"email": "hal@example.com"}); status != 200 {
		t.Errorf("same IP, other mailbox after one issue: %d, want 200 (burst)", status)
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

	for _, bad := range []any{1e39, -0.1, 1.0001, 100, nil} {
		if status := post(attempt(bad)); status != 400 {
			t.Errorf("score %v: status %d, want 400", bad, status)
		}
	}
	if status := post(`{"word_hanzi":"谢","word_pinyin":"xie","score":"NaN","passed":false}`); status != 400 {
		t.Errorf("score \"NaN\" (invalid JSON number): status %d, want 400", status)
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

func TestPlusTagAndPerIPLimits(t *testing.T) {
	e := newEnv(t)
	body := func(email string) map[string]string { return map[string]string{"email": email} }

	if status, _ := e.doIP("POST", "/auth/request-link", "10.0.0.1", body("victim+1@example.com")); status != 200 {
		t.Fatalf("first +tag: %d", status)
	}
	if status, retry := e.doIPRetry("POST", "/auth/request-link", "10.0.0.2", body("victim+2@example.com")); status != 429 || retry != "60" {
		t.Fatalf("+tag from another IP still shares the mailbox: %d retry %q, want 429 / 60", status, retry)
	}
	if status, _ := e.doIP("POST", "/auth/request-link", "10.0.0.3", body("victim@example.com")); status != 200 {
		t.Fatalf("bare address must not be locked out by +tags: %d", status)
	}

	e = newEnv(t)
	if status, _ := e.doIP("POST", "/auth/request-link", "10.1.0.1", body("a@example.com")); status != 200 {
		t.Fatalf("first address from IP: %d", status)
	}
	if status, _ := e.doIP("POST", "/auth/request-link", "10.1.0.1", body("b@example.com")); status != 200 {
		t.Fatalf("second address from same IP within burst: %d", status)
	}
	if status, _ := e.doIP("POST", "/auth/request-link", "10.1.0.2", body("c@example.com")); status != 200 {
		t.Fatalf("new IP: %d", status)
	}
}

func TestNewLinkInvalidatesOld(t *testing.T) {
	e := newEnv(t)
	if status, _ := e.doIP("POST", "/auth/request-link", "10.2.0.1", map[string]string{"email": "zoe@example.com"}); status != 200 {
		t.Fatalf("first link: %d", status)
	}
	old := e.mail.token(t, "zoe@example.com")
	if _, err := e.pool.Exec(context.Background(), `UPDATE magic_tokens SET created_at = now() - interval '61 seconds'`); err != nil {
		t.Fatal(err)
	}
	if _, err := e.pool.Exec(context.Background(), `UPDATE link_issuances SET created_at = now() - interval '61 seconds'`); err != nil {
		t.Fatal(err)
	}
	if status, _ := e.doIP("POST", "/auth/request-link", "10.2.0.2", map[string]string{"email": "zoe@example.com"}); status != 200 {
		t.Fatalf("second link: %d", status)
	}
	fresh := e.mail.token(t, "zoe@example.com")
	if old == fresh {
		t.Fatal("expected a new token")
	}
	if status, _ := e.do("POST", "/auth/verify", "", map[string]string{"token": old}); status != 400 {
		t.Fatalf("old link: %d, want 400", status)
	}
	if status, _ := e.do("POST", "/auth/verify", "", map[string]string{"token": fresh}); status != 200 {
		t.Fatalf("new link: %d, want 200", status)
	}
}

func TestTrailingJSONIsRejected(t *testing.T) {
	e := newEnv(t)
	if status, _ := e.do("POST", "/auth/request-link", "", `{"email":"pat@example.com"} this is not json`); status != 400 {
		t.Fatalf("trailing garbage: %d, want 400", status)
	}
}

func TestLowercaseBearerAndJSONErrors(t *testing.T) {
	e := newEnv(t)
	session, _ := e.login("quinn@example.com")
	if status, _ := e.exchange("GET", "/api/me", session, "bearer ", "", nil); status != 200 {
		t.Fatalf("lowercase bearer: %d", status)
	}
	if status, body := e.do("GET", "/nope", "", nil); status != 404 || body["error"] != "not found" {
		t.Fatalf("404: %d %v", status, body)
	}
	if status, body := e.do("GET", "/auth/verify", "", nil); status != 405 || body["error"] != "method not allowed" {
		t.Fatalf("405: %d %v", status, body)
	}
}

func TestIPBurst(t *testing.T) {
	e := newEnv(t)
	ip := "10.9.0.1"
	for i := 0; i < auth.IPBurst; i++ {
		email := fmt.Sprintf("burst%d@example.com", i)
		if status, _ := e.doIP("POST", "/auth/request-link", ip, map[string]string{"email": email}); status != 200 {
			t.Fatalf("burst %d: %d", i, status)
		}
	}
	if status, _ := e.doIP("POST", "/auth/request-link", ip, map[string]string{"email": "burst-over@example.com"}); status != 429 {
		t.Fatalf("burst+1: want 429")
	}
	if status, _ := e.doIP("POST", "/auth/request-link", "10.9.0.2", map[string]string{"email": "burst-over@example.com"}); status != 200 {
		t.Fatalf("other IP: want 200")
	}
}

func TestHourlyMailboxCap(t *testing.T) {
	e := newEnv(t)
	for i := 0; i < auth.LinkHourlyCap; i++ {
		email := fmt.Sprintf("cap+%d@example.com", i)
		if _, err := e.pool.Exec(context.Background(),
			`INSERT INTO link_issuances (email, mailbox, created_at)
			 VALUES ($1, $2, now() - interval '2 minutes')`, email, "cap@example.com"); err != nil {
			t.Fatal(err)
		}
	}
	status, retry := e.doIPRetry("POST", "/auth/request-link", "10.8.0.1", map[string]string{"email": "cap+more@example.com"})
	if status != 429 || retry != "3600" {
		t.Fatalf("tagged hourly cap: status %d retry %q, want 429 / 3600", status, retry)
	}
	status, retry = e.doIPRetry("POST", "/auth/request-link", "10.8.0.2", map[string]string{"email": "cap@example.com"})
	if status != 200 {
		t.Fatalf("bare address keeps its own hourly allowance: %d retry %q", status, retry)
	}
}

func TestIPLimitRecordsOnlyIssuedLinks(t *testing.T) {
	e := newEnv(t)
	if status, _ := e.doIP("POST", "/auth/request-link", "10.7.0.1", map[string]string{"email": "issued@example.com"}); status != 200 {
		t.Fatalf("seed: %d", status)
	}
	if status, _ := e.doIP("POST", "/auth/request-link", "10.7.0.2", map[string]string{"email": "issued+1@example.com"}); status != 429 {
		t.Fatalf("mailbox 429: %d", status)
	}
	for i := 0; i < auth.IPBurst; i++ {
		email := fmt.Sprintf("after-429-%d@example.com", i)
		if status, _ := e.doIP("POST", "/auth/request-link", "10.7.0.2", map[string]string{"email": email}); status != 200 {
			t.Fatalf("IP must not consume a slot on a mailbox 429 (burst %d): %d", i, status)
		}
	}
}

func TestStalledOversizedBodyGetsImmediate413(t *testing.T) {
	e := newEnv(t)
	pr, pw := io.Pipe()
	req, err := http.NewRequest("POST", e.srv.URL+"/auth/request-link", pr)
	if err != nil {
		t.Fatal(err)
	}
	req.ContentLength = 100000
	req.Header.Set("Content-Type", "application/json")

	done := make(chan int, 1)
	go func() {
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			done <- -1
			return
		}
		resp.Body.Close()
		done <- resp.StatusCode
	}()
	payload := append([]byte(`{"email":"`), bytes.Repeat([]byte("x"), 20<<10)...)
	if _, err := pw.Write(payload); err != nil {
		t.Fatal(err)
	}
	select {
	case code := <-done:
		if code != 413 {
			t.Fatalf("status %d, want 413", code)
		}
	case <-time.After(2 * time.Second):
		pw.Close()
		t.Fatal("413 was not immediate")
	}
	pw.Close()
}

func TestIPv6MaskedTo64(t *testing.T) {
	e := newEnv(t)
	for i := 0; i < auth.IPBurst; i++ {
		ip := fmt.Sprintf("2001:db8:1::%d", i+1)
		email := fmt.Sprintf("v6-%d@example.com", i)
		if status, _ := e.doIP("POST", "/auth/request-link", ip, map[string]string{"email": email}); status != 200 {
			t.Fatalf("%s: %d", ip, status)
		}
	}
	if status, _ := e.doIP("POST", "/auth/request-link", "2001:db8:1::99", map[string]string{"email": "v6-over@example.com"}); status != 429 {
		t.Fatalf("same /64: want 429")
	}
	if status, _ := e.doIP("POST", "/auth/request-link", "2001:db8:2::1", map[string]string{"email": "v6-over@example.com"}); status != 200 {
		t.Fatalf("other /64: want 200")
	}
}

func TestXForwardedForTrustedVsUntrusted(t *testing.T) {
	_, cidr, err := net.ParseCIDR("10.0.0.0/8")
	if err != nil {
		t.Fatal(err)
	}
	e := newEnvWith(t, []*net.IPNet{cidr})
	body := func(email string) map[string]string { return map[string]string{"email": email} }
	throughProxy := func(xff, email string) int {
		status, _ := e.doReq("POST", "/auth/request-link", body(email), func(req *http.Request) {
			req.RemoteAddr = "10.0.0.1:1"
			req.Header.Set("X-Forwarded-For", xff)
		})
		return status
	}

	for i := 0; i < auth.IPBurst; i++ {
		if status := throughProxy("203.0.113.10", fmt.Sprintf("xff-a-%d@example.com", i)); status != 200 {
			t.Fatalf("trusted proxy, client A burst %d: %d", i, status)
		}
	}
	if status := throughProxy("203.0.113.10", "xff-a-over@example.com"); status != 429 {
		t.Fatalf("trusted proxy must limit client A: %d", status)
	}
	if status := throughProxy("203.0.113.11, 10.0.0.2", "xff-b@example.com"); status != 200 {
		t.Fatalf("trusted proxy, client B (rightmost untrusted hop) should not share A's bucket: %d", status)
	}

	e = newEnvWith(t, []*net.IPNet{cidr})
	var status int
	for i := 0; i < auth.IPBurst; i++ {
		status, _ = e.doReq("POST", "/auth/request-link", body(fmt.Sprintf("spoof%d@example.com", i)), func(req *http.Request) {
			req.RemoteAddr = "198.51.100.9:1"
			req.Header.Set("X-Forwarded-For", fmt.Sprintf("203.0.113.%d", i+1))
		})
		if status != 200 {
			t.Fatalf("untrusted peer burst %d: %d", i, status)
		}
	}
	status, _ = e.doReq("POST", "/auth/request-link", body("spoof-over@example.com"), func(req *http.Request) {
		req.RemoteAddr = "198.51.100.9:1"
		req.Header.Set("X-Forwarded-For", "203.0.113.99")
	})
	if status != 429 {
		t.Fatalf("untrusted peer must ignore XFF and share RemoteAddr bucket: %d", status)
	}
}

func TestHourlyQuotaSurvivesTokenCleanup(t *testing.T) {
	e := newEnv(t)
	for i := 0; i < auth.LinkHourlyCap; i++ {
		email := fmt.Sprintf("old+%d@clean.test", i)
		_, hash, err := auth.NewToken()
		if err != nil {
			t.Fatal(err)
		}
		mins := 20 + i
		if _, err := e.pool.Exec(context.Background(),
			`INSERT INTO magic_tokens (token_hash, email, mailbox, created_at)
			 VALUES ($1, $2, $3, now() - make_interval(mins => $4))`, hash, email, "old@clean.test", mins); err != nil {
			t.Fatal(err)
		}
		if _, err := e.pool.Exec(context.Background(),
			`INSERT INTO link_issuances (email, mailbox, created_at)
			 VALUES ($1, $2, now() - make_interval(mins => $3))`, email, "old@clean.test", mins); err != nil {
			t.Fatal(err)
		}
	}
	status, retry := e.doIPRetry("POST", "/auth/request-link", "10.4.0.1", map[string]string{"email": "old+x@clean.test"})
	if status != 429 || retry != "3600" {
		t.Fatalf("before cleanup: status %d retry %q, want 429 / 3600", status, retry)
	}
	if err := e.store.DeleteExpired(context.Background(), auth.MagicLinkTTL); err != nil {
		t.Fatal(err)
	}
	if n := e.count(`SELECT count(*) FROM magic_tokens WHERE mailbox = 'old@clean.test'`); n != 0 {
		t.Fatalf("%d redemption tokens left after cleanup, want 0", n)
	}
	if n := e.count(`SELECT count(*) FROM link_issuances WHERE mailbox = 'old@clean.test'`); n != auth.LinkHourlyCap {
		t.Fatalf("%d issuance rows left, want %d", n, auth.LinkHourlyCap)
	}
	status, retry = e.doIPRetry("POST", "/auth/request-link", "10.4.0.2", map[string]string{"email": "old+y@clean.test"})
	if status != 429 || retry != "3600" {
		t.Fatalf("after cleanup tagged: status %d retry %q, want 429 / 3600", status, retry)
	}
	status, retry = e.doIPRetry("POST", "/auth/request-link", "10.4.0.3", map[string]string{"email": "old@clean.test"})
	if status != 200 {
		t.Fatalf("bare still allowed after tags filled the shared budget: %d retry %q", status, retry)
	}
}

func TestConcurrentSharedEgressQuota(t *testing.T) {
	e := newEnv(t)
	var mu sync.Mutex
	statuses := map[int]int{}
	parallel(8, func(i int) {
		email := fmt.Sprintf("office%d@example.com", i)
		status, _ := e.doIP("POST", "/auth/request-link", "203.0.113.50", map[string]string{"email": email})
		mu.Lock()
		statuses[status]++
		mu.Unlock()
	})
	if statuses[200] != auth.IPBurst || statuses[429] != 8-auth.IPBurst {
		t.Fatalf("statuses %v, want %d×200 and %d×429", statuses, auth.IPBurst, 8-auth.IPBurst)
	}
	if n := e.count(`SELECT count(*) FROM magic_tokens`); n != auth.IPBurst {
		t.Fatalf("%d tokens, want %d", n, auth.IPBurst)
	}
}

func TestProxyHeaderFieldEquivalence(t *testing.T) {
	_, cidr, err := net.ParseCIDR("10.0.0.0/8")
	if err != nil {
		t.Fatal(err)
	}
	e := newEnvWith(t, []*net.IPNet{cidr})
	combined := func(n int) int {
		status, _ := e.doReq("POST", "/auth/request-link", map[string]string{"email": fmt.Sprintf("comb%d@example.com", n)}, func(req *http.Request) {
			req.RemoteAddr = "10.0.0.1:1"
			req.Header.Set("X-Forwarded-For", fmt.Sprintf("10.0.0.2, 203.0.113.%d", n))
		})
		return status
	}
	for n := 1; n <= 6; n++ {
		if status := combined(n); status != 200 {
			t.Fatalf("combined client %d: %d", n, status)
		}
	}

	e = newEnvWith(t, []*net.IPNet{cidr})
	separate := func(n int) int {
		status, _ := e.doReq("POST", "/auth/request-link", map[string]string{"email": fmt.Sprintf("sep%d@example.com", n)}, func(req *http.Request) {
			req.RemoteAddr = "10.0.0.1:1"
			req.Header.Del("X-Forwarded-For")
			req.Header.Add("X-Forwarded-For", "10.0.0.2")
			req.Header.Add("X-Forwarded-For", fmt.Sprintf("203.0.113.%d", n))
		})
		return status
	}
	for n := 1; n <= 6; n++ {
		if status := separate(n); status != 200 {
			t.Fatalf("separate-field client %d: %d (Get-only XFF treats them as one bucket)", n, status)
		}
	}
}

func TestLimiterTickerStopsWhenServerCloses(t *testing.T) {
	e := newEnv(t)
	base, _ := url.Parse("https://app.test/signin")
	var servers []*api.Server
	var https []*httptest.Server
	done := make(chan struct{})
	go func() {
		for i := 0; i < 10; i++ {
			s := api.NewServer(e.store, e.mail, base)
			h := httptest.NewServer(s.Handler())
			servers = append(servers, s)
			https = append(https, h)
		}
		for i := range servers {
			https[i].Close()
			servers[i].Close()
		}
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("Close did not stop limiter tickers")
	}

	before := runtime.NumGoroutine()
	servers, https = nil, nil
	for i := 0; i < 10; i++ {
		s := api.NewServer(e.store, e.mail, base)
		h := httptest.NewServer(s.Handler())
		servers = append(servers, s)
		https = append(https, h)
	}
	for i := range servers {
		https[i].Close()
		servers[i].Close()
	}
	time.Sleep(50 * time.Millisecond)
	after := runtime.NumGoroutine()
	if after > before+5 {
		t.Fatalf("limiter tickers still alive: goroutines before %d after %d", before, after)
	}
}

func TestOversizedTrailingWhitespaceIs413(t *testing.T) {
	e := newEnv(t)
	body := `{"email":"sized@example.test"}` + strings.Repeat(" ", 20<<10)
	if status, _ := e.do("POST", "/auth/request-link", "", body); status != 413 {
		t.Fatalf("trailing whitespace past MaxBytes: %d, want 413", status)
	}
}

func TestMailboxBackfillMatchesGo(t *testing.T) {
	sql, err := os.ReadFile("../storage/migrations/003_mailbox.sql")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(sql, []byte(`regexp_replace(email, '\+[^@]*@', '@')`)) {
		t.Fatal("003 backfill must strip +tag only from the local part")
	}
	e := newEnv(t)
	email := "upgrade@example+tag.test"
	if auth.Mailbox(email) != email {
		t.Fatalf("Go mailbox %q", auth.Mailbox(email))
	}
	var sqlMailbox string
	if err := e.pool.QueryRow(context.Background(),
		`SELECT regexp_replace($1, '\+[^@]*@', '@')`, email).Scan(&sqlMailbox); err != nil {
		t.Fatal(err)
	}
	if sqlMailbox != email {
		t.Fatalf("SQL backfill %q, want %q", sqlMailbox, email)
	}
	_, hash, err := auth.NewToken()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.pool.Exec(context.Background(),
		`INSERT INTO magic_tokens (token_hash, email, mailbox) VALUES ($1, $2, $3)`,
		hash, email, auth.Mailbox(email)); err != nil {
		t.Fatal(err)
	}
	var stored string
	if err := e.pool.QueryRow(context.Background(),
		`SELECT mailbox FROM magic_tokens WHERE email = $1`, email).Scan(&stored); err != nil {
		t.Fatal(err)
	}
	if stored != email {
		t.Fatalf("stored mailbox %q", stored)
	}
}
