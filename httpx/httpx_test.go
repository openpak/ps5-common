package httpx

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
)

func TestHealthz(t *testing.T) {
	rec := httptest.NewRecorder()
	Mux().ServeHTTP(rec, httptest.NewRequest("GET", "/healthz", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"ok"`) {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
}

func TestWriteError(t *testing.T) {
	rec := httptest.NewRecorder()
	WriteError(rec, 403, 2105858, "forbidden")
	var b ErrorBody
	if err := json.Unmarshal(rec.Body.Bytes(), &b); err != nil {
		t.Fatal(err)
	}
	if rec.Code != 403 || b.Error.Code != 2105858 || b.Error.Message != "forbidden" ||
		!regexp.MustCompile(`^[0-9a-f-]{36}$`).MatchString(b.Error.ReferenceID) {
		t.Fatalf("%d %+v", rec.Code, b)
	}
	if !strings.Contains(rec.Body.String(), `"referenceId"`) {
		t.Fatal(rec.Body)
	}
}

func TestReadJSON(t *testing.T) {
	var v struct{ A int }
	if err := ReadJSON(httptest.NewRequest("POST", "/", strings.NewReader(`{"A":2}`)), &v); err != nil || v.A != 2 {
		t.Fatal(v, err)
	}
	if err := ReadJSON(httptest.NewRequest("POST", "/", strings.NewReader(`{"A":2}{}`)), &v); err == nil {
		t.Fatal("trailing data accepted")
	}
	if err := ReadJSON(httptest.NewRequest("POST", "/", strings.NewReader(`nope`)), &v); err == nil {
		t.Fatal("garbage accepted")
	}
}

func TestLogger(t *testing.T) {
	var buf bytes.Buffer
	h := Logger(slog.New(slog.NewTextHandler(&buf, nil)), http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(418)
	}))
	h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/x", nil))
	if !strings.Contains(buf.String(), "status=418") || !strings.Contains(buf.String(), "path=/x") {
		t.Fatal(buf.String())
	}
}
