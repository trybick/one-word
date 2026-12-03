package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestParseConfig(t *testing.T) {
	ok := map[string]string{
		"DATABASE_URL":  "postgres://oneword@localhost/oneword",
		"LINK_BASE_URL": "https://app.test/signin",
		"EMAIL_MODE":    "dev",
	}
	getenv := func(m map[string]string) func(string) string {
		return func(k string) string { return m[k] }
	}

	t.Run("ok", func(t *testing.T) {
		c, err := parseConfig(getenv(ok))
		if err != nil {
			t.Fatal(err)
		}
		if c.databaseURL != ok["DATABASE_URL"] || c.linkBase.String() != ok["LINK_BASE_URL"] || c.port != "8080" {
			t.Fatalf("%+v", c)
		}
		if len(c.trusted) != 0 {
			t.Fatalf("trusted=%v", c.trusted)
		}
	})
	t.Run("port override", func(t *testing.T) {
		m := map[string]string{}
		for k, v := range ok {
			m[k] = v
		}
		m["PORT"] = "9090"
		c, err := parseConfig(getenv(m))
		if err != nil || c.port != "9090" {
			t.Fatalf("port=%q err=%v", c.port, err)
		}
	})
	t.Run("trusted proxies", func(t *testing.T) {
		m := map[string]string{}
		for k, v := range ok {
			m[k] = v
		}
		m["TRUSTED_PROXY_CIDRS"] = "10.0.0.0/8, 192.168.0.0/16"
		c, err := parseConfig(getenv(m))
		if err != nil || len(c.trusted) != 2 {
			t.Fatalf("trusted=%v err=%v", c.trusted, err)
		}
	})

	for _, tc := range []struct {
		name   string
		drop   string
		set    map[string]string
		errSub string
	}{
		{"missing DATABASE_URL", "DATABASE_URL", nil, "DATABASE_URL is required"},
		{"missing LINK_BASE_URL", "LINK_BASE_URL", nil, "LINK_BASE_URL is required"},
		{"missing EMAIL_MODE", "EMAIL_MODE", nil, `EMAIL_MODE must be "dev"`},
		{"EMAIL_MODE smtp", "", map[string]string{"EMAIL_MODE": "smtp"}, `EMAIL_MODE must be "dev"`},
		{"relative LINK_BASE_URL", "", map[string]string{"LINK_BASE_URL": "signin"}, "absolute URL"},
		{"empty LINK_BASE_URL", "", map[string]string{"LINK_BASE_URL": ""}, "LINK_BASE_URL is required"},
		{"bad TRUSTED_PROXY_CIDRS", "", map[string]string{"TRUSTED_PROXY_CIDRS": "not-a-cidr"}, "TRUSTED_PROXY_CIDRS"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := map[string]string{}
			for k, v := range ok {
				m[k] = v
			}
			if tc.drop != "" {
				delete(m, tc.drop)
			}
			for k, v := range tc.set {
				m[k] = v
			}
			_, err := parseConfig(getenv(m))
			if err == nil || !strings.Contains(err.Error(), tc.errSub) {
				t.Fatalf("err=%v, want substring %q", err, tc.errSub)
			}
		})
	}
}

func TestWithTimeoutCancelsRequestContext(t *testing.T) {
	h := withTimeout(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-r.Context().Done():
			w.WriteHeader(http.StatusGatewayTimeout)
		case <-time.After(500 * time.Millisecond):
			w.WriteHeader(http.StatusOK)
		}
	}), 20*time.Millisecond)

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	if rec.Code != http.StatusGatewayTimeout {
		t.Fatalf("code %d: request context was not canceled (withTimeout missing?)", rec.Code)
	}
}

func TestBeginShutdownCallsStop(t *testing.T) {
	stopped := false
	baseCanceled := false
	err := beginShutdown(func() { stopped = true }, &http.Server{}, func() { baseCanceled = true })
	if err != nil && err != http.ErrServerClosed {
		t.Fatalf("shutdown: %v", err)
	}
	if !stopped {
		t.Fatal("stop was not called; a second SIGTERM would be ignored")
	}
	if !baseCanceled {
		t.Fatal("BaseContext was not canceled")
	}
}
