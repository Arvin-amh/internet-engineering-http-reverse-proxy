package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"web-programming/http-practical/internal/token"
)

var testKey = []byte("0123456789abcdef0123456789abcdef")

func validClaims() jwt.RegisteredClaims {
	now := time.Now()
	return jwt.RegisteredClaims{
		Issuer: token.Issuer, Subject: "student", Audience: jwt.ClaimStrings{token.Audience},
		IssuedAt: jwt.NewNumericDate(now), ExpiresAt: jwt.NewNumericDate(now.Add(time.Minute)),
	}
}

func signed(t *testing.T, claims jwt.RegisteredClaims, method jwt.SigningMethod, key any) string {
	t.Helper()
	raw, err := jwt.NewWithClaims(method, claims).SignedString(key)
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

func TestRejectsInvalidCredentialsBeforeUpstream(t *testing.T) {
	var hits atomic.Int32
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
	}))
	defer upstream.Close()
	target, _ := url.Parse(upstream.URL)
	proxy := newProxy(target, testKey)

	tests := []struct {
		name   string
		change func(*jwt.RegisteredClaims)
	}{
		{"expired", func(c *jwt.RegisteredClaims) { c.ExpiresAt = jwt.NewNumericDate(time.Now().Add(-time.Minute)) }},
		{"missing expiry", func(c *jwt.RegisteredClaims) { c.ExpiresAt = nil }},
		{"wrong issuer", func(c *jwt.RegisteredClaims) { c.Issuer = "other" }},
		{"missing issuer", func(c *jwt.RegisteredClaims) { c.Issuer = "" }},
		{"wrong audience", func(c *jwt.RegisteredClaims) { c.Audience = jwt.ClaimStrings{"other"} }},
		{"missing audience", func(c *jwt.RegisteredClaims) { c.Audience = nil }},
		{"missing subject", func(c *jwt.RegisteredClaims) { c.Subject = "" }},
		{"future not-before", func(c *jwt.RegisteredClaims) { c.NotBefore = jwt.NewNumericDate(time.Now().Add(time.Hour)) }},
		{"future issued-at", func(c *jwt.RegisteredClaims) { c.IssuedAt = jwt.NewNumericDate(time.Now().Add(time.Hour)) }},
	}
	headers := map[string]string{
		"missing": "", "malformed": "Bearer not.a.jwt", "basic": "Basic abc",
		"wrong signature": "Bearer " + signed(t, validClaims(), jwt.SigningMethodHS256, []byte("a different key with enough characters")),
		"wrong algorithm": "Bearer " + signed(t, validClaims(), jwt.SigningMethodHS384, testKey),
		"unsigned":        "Bearer " + signed(t, validClaims(), jwt.SigningMethodNone, jwt.UnsafeAllowNoneSignatureType),
	}
	for _, tc := range tests {
		claims := validClaims()
		tc.change(&claims)
		headers[tc.name] = "Bearer " + signed(t, claims, jwt.SigningMethodHS256, testKey)
	}
	for name, header := range headers {
		t.Run(name, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodGet, "/get", nil)
			if header != "" {
				r.Header.Set("Authorization", header)
			}
			w := httptest.NewRecorder()
			proxy.ServeHTTP(w, r)
			if w.Code != http.StatusUnauthorized || w.Header().Get("WWW-Authenticate") == "" {
				t.Fatalf("got %d, expected 401 with a challenge", w.Code)
			}
		})
	}
	if hits.Load() != 0 {
		t.Fatal("an unauthorized request reached the legacy service")
	}
}

func TestForwardsRequestAndKeepsTrustedIdentity(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		if r.Method != "POST" || r.URL.Path != "/anything" || r.URL.RawQuery != "a=1&a=2" || string(body) != `{"message":"hello"}` {
			t.Errorf("request changed: %s %s %s", r.Method, r.URL, body)
		}
		if r.Header.Get("Authorization") != "" || r.Header.Get("X-Authenticated-User") != "student" {
			t.Error("credentials leaked or identity was not overwritten")
		}
		if r.Header.Get("X-Forwarded-For") != "192.0.2.10" || r.Header.Get("X-Forwarded-Proto") != "http" {
			t.Error("client-supplied forwarding headers were trusted")
		}
		w.Header().Set("X-Legacy", "yes")
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte("saved"))
	}))
	defer upstream.Close()
	target, _ := url.Parse(upstream.URL)
	proxy := newProxy(target, testKey)
	r := httptest.NewRequest(http.MethodPost, "/anything?a=1&a=2", strings.NewReader(`{"message":"hello"}`))
	r.RemoteAddr = "192.0.2.10:12345"
	r.Header.Set("Authorization", "bEaReR "+signed(t, validClaims(), jwt.SigningMethodHS256, testKey))
	r.Header.Set("X-Authenticated-User", "admin")
	r.Header.Set("X-Forwarded-For", "1.1.1.1")
	r.Header.Set("X-Forwarded-Proto", "https")
	w := httptest.NewRecorder()
	proxy.ServeHTTP(w, r)
	if w.Code != http.StatusCreated || w.Body.String() != "saved" || w.Header().Get("X-Legacy") != "yes" {
		t.Fatalf("upstream response changed: %d %s", w.Code, w.Body)
	}
}

func TestUnavailableUpstreamReturnsBadGateway(t *testing.T) {
	upstream := httptest.NewServer(http.NotFoundHandler())
	target, _ := url.Parse(upstream.URL)
	upstream.Close()
	r := httptest.NewRequest(http.MethodGet, "/get", nil)
	r.Header.Set("Authorization", "Bearer "+signed(t, validClaims(), jwt.SigningMethodHS256, testKey))
	w := httptest.NewRecorder()
	newProxy(target, testKey).ServeHTTP(w, r)
	if w.Code != http.StatusBadGateway {
		t.Fatalf("got %d, expected 502", w.Code)
	}
}
