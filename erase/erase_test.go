package erase

import (
	"context"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/openpak/ps5-common/accountcore"
)

const acct = "11111111-1111-4111-8111-111111111111"

func do(h http.Handler, id, auth string) *httptest.ResponseRecorder {
	r := httptest.NewRequest("DELETE", "/internal/accounts/"+id+"/data", nil)
	if auth != "" {
		r.Header.Set("Authorization", auth)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

func TestHandlerAuthAndValidation(t *testing.T) {
	var got [][]string
	fn := func(_ context.Context, ids []string) (int, error) { got = append(got, ids); return 3, nil }
	h := Handler("svc", "k", nil, fn, nil)
	for _, c := range []struct {
		id, auth string
		code     int
	}{{acct, "", 401}, {acct, "Bearer x", 401}, {acct, "Basic k", 401}, {"nope", "Bearer k", 400}} {
		if w := do(h, c.id, c.auth); w.Code != c.code {
			t.Fatalf("%+v -> %d", c, w.Code)
		}
	}
	if w := do(Handler("svc", "", nil, fn, nil), acct, "Bearer "); w.Code != 503 {
		t.Fatalf("unset key -> %d", w.Code)
	}
	if len(got) != 0 {
		t.Fatal("erase ran without authorisation")
	}
	w := do(h, acct, "Bearer k")
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"rows":3`) || !strings.Contains(w.Body.String(), `"service":"svc"`) {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
}

func TestIDsAddsPS5LinkSubject(t *testing.T) {
	m := accountcore.NewMemory()
	ctx := context.Background()
	l, err := m.ReserveLink(ctx, acct, accountcore.Namespace, "9001", "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := m.ActivateLink(ctx, l.LinkID, ""); err != nil {
		t.Fatal(err)
	}
	ids, err := IDs(ctx, m, acct)
	if err != nil || !reflect.DeepEqual(ids, []string{acct, "9001"}) {
		t.Fatal(ids, err)
	}
	ids, err = IDs(ctx, m, "other")
	if err != nil || !reflect.DeepEqual(ids, []string{"other"}) {
		t.Fatal(ids, err)
	}
	if _, err := IDs(ctx, accountcore.NotConfigured{}, acct); err == nil {
		t.Fatal("core error swallowed")
	}
}
