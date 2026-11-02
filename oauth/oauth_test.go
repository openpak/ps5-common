package oauth

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

var key = []byte(strings.Repeat("k", 32))

func TestRoundTrip(t *testing.T) {
	s, _ := NewSigner(key)
	want := Claims{AccountID: "123", OnlineID: "Ann", Scopes: []string{"psn:s2s", "user:account.get"}, Expires: time.Now().Add(time.Hour).Unix()}
	tok, err := s.Sign(want)
	if err != nil {
		t.Fatal(err)
	}
	got, err := s.Verify(tok)
	if err != nil || got.AccountID != "123" || got.OnlineID != "Ann" || !got.HasScope("psn:s2s") || got.HasScope("x") {
		t.Fatalf("%+v %v", got, err)
	}
}

func TestVerifyFailures(t *testing.T) {
	s, _ := NewSigner(key)
	other, _ := NewSigner([]byte(strings.Repeat("o", 32)))
	tok, _ := s.Sign(Claims{AccountID: "1", Expires: time.Now().Add(time.Hour).Unix()})
	if _, err := other.Verify(tok); err != ErrSignature {
		t.Fatal(err)
	}
	old, _ := s.Sign(Claims{AccountID: "1", Expires: time.Now().Add(-time.Second).Unix()})
	if _, err := s.Verify(old); err != ErrExpired {
		t.Fatal(err)
	}
	for _, bad := range []string{"", "x", "a.b.c", ".sig", "!!.!!"} {
		if _, err := s.Verify(bad); err == nil {
			t.Fatalf("accepted %q", bad)
		}
	}
	// tampered payload
	p, sig, _ := strings.Cut(tok, ".")
	if _, err := s.Verify(p + "A." + sig); err == nil {
		t.Fatal("tampered accepted")
	}
	if _, err := NewSigner([]byte("short")); err == nil {
		t.Fatal("short key accepted")
	}
}

func TestRequire(t *testing.T) {
	s, _ := NewSigner(key)
	tok, _ := s.Sign(Claims{AccountID: "77", Expires: time.Now().Add(time.Hour).Unix()})
	h := Require(s)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, ok := FromContext(r.Context())
		if !ok {
			t.Error("no claims")
		}
		w.Write([]byte(c.AccountID))
	}))
	do := func(auth string) *httptest.ResponseRecorder {
		req := httptest.NewRequest("GET", "/", nil)
		if auth != "" {
			req.Header.Set("Authorization", auth)
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec
	}
	if r := do("Bearer " + tok); r.Code != 200 || r.Body.String() != "77" {
		t.Fatalf("%d %s", r.Code, r.Body)
	}
	for _, a := range []string{"", "Basic abc", "Bearer nope", "Bearer"} {
		if r := do(a); r.Code != 401 || !strings.Contains(r.Body.String(), "referenceId") {
			t.Fatalf("%q: %d %s", a, r.Code, r.Body)
		}
	}
}
