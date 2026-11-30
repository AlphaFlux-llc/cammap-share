package main

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func newTestServer(t *testing.T, open bool) *Server {
	t.Helper()
	store, err := NewStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	return NewServer(Config{ShareDir: store.dir, SharesOpen: open}, store)
}

func do(t *testing.T, srv *Server, method, path string, body []byte) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, bytes.NewReader(body))
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	return rec
}

func TestCreateThenGetByteIdentical(t *testing.T) {
	srv := newTestServer(t, true)
	body := []byte(`{"units":[{"num":1}],"cameras":[]}`)
	rec := do(t, srv, "POST", "/shares", body)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create status = %d, want 201; body %s", rec.Code, rec.Body)
	}
	var created struct {
		ID  string `json:"id"`
		URL string `json:"url"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil {
		t.Fatal(err)
	}
	if !ValidToken(created.ID) {
		t.Fatalf("id %q is not a valid token", created.ID)
	}
	if created.URL != "/cammap-share/shares/"+created.ID {
		t.Fatalf("url = %q", created.URL)
	}
	rec = do(t, srv, "GET", "/shares/"+created.ID, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("get status = %d, want 200", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
		t.Fatalf("content type = %q", ct)
	}
	if !bytes.Equal(rec.Body.Bytes(), body) {
		t.Fatalf("stored bytes differ:\n got %q\nwant %q", rec.Body.Bytes(), body)
	}
}

func TestCreateTokenLengthsVaryPerShare(t *testing.T) {
	srv := newTestServer(t, true)
	lengths := map[int]bool{}
	for i := 0; i < 12; i++ {
		rec := do(t, srv, "POST", "/shares", []byte(`{"a":1}`))
		if rec.Code != http.StatusCreated {
			t.Fatalf("create %d status = %d, want 201", i, rec.Code)
		}
		var created struct {
			ID string `json:"id"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil {
			t.Fatal(err)
		}
		if len(created.ID) < tokenMinLen || len(created.ID) > tokenMaxLen {
			t.Fatalf("token length %d outside %d..%d", len(created.ID), tokenMinLen, tokenMaxLen)
		}
		lengths[len(created.ID)] = true
	}
	if len(lengths) < 2 {
		t.Fatalf("12 shares all drew the same token length; lengths must vary per share")
	}
}

func TestGetUnknownToken404(t *testing.T) {
	srv := newTestServer(t, true)
	rec := do(t, srv, "GET", "/shares/AAAAAAAAAAAAAAAAAAAAAA", nil)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", rec.Code)
	}
	rec = do(t, srv, "GET", "/shares/not-a-token", nil)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", rec.Code)
	}
}

func TestCreateRejectsNonObjects(t *testing.T) {
	srv := newTestServer(t, true)
	for _, body := range []string{
		`[1,2,3]`, `"just a string"`, `42`, `null`, `true`,
		`{bad json`, ``, `{"a":1} {"b":2}`, `{"a":1} trailing`,
	} {
		rec := do(t, srv, "POST", "/shares", []byte(body))
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("body %q: status = %d, want 400", body, rec.Code)
		}
	}
	if srv.store.Count() != 0 {
		t.Fatalf("rejected bodies were stored; count = %d", srv.store.Count())
	}
}

func TestCreateSizeCap(t *testing.T) {
	srv := newTestServer(t, true)
	// An object just over the cap.
	over := []byte(`{"pad":"` + strings.Repeat("x", MaxShareBytes) + `"}`)
	rec := do(t, srv, "POST", "/shares", over)
	if rec.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("oversize status = %d, want 413", rec.Code)
	}
	// An object under the cap succeeds.
	under := []byte(`{"pad":"` + strings.Repeat("x", MaxShareBytes-100) + `"}`)
	rec = do(t, srv, "POST", "/shares", under)
	if rec.Code != http.StatusCreated {
		t.Fatalf("under-cap status = %d, want 201; body %s", rec.Code, rec.Body)
	}
}

func TestCreateRateLimited(t *testing.T) {
	srv := newTestServer(t, true)
	srv.creates = NewLimiter(3, time.Minute) // shrink the limit for the test
	for i := 0; i < 3; i++ {
		rec := do(t, srv, "POST", "/shares", []byte(`{"a":1}`))
		if rec.Code != http.StatusCreated {
			t.Fatalf("create %d status = %d, want 201", i, rec.Code)
		}
	}
	rec := do(t, srv, "POST", "/shares", []byte(`{"a":1}`))
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("status = %d, want 429", rec.Code)
	}
	// Reads are not rate limited.
	rec = do(t, srv, "GET", "/health", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("health status = %d, want 200", rec.Code)
	}
}

func TestSharesClosedFreezesCreateOnly(t *testing.T) {
	srv := newTestServer(t, true)
	rec := do(t, srv, "POST", "/shares", []byte(`{"a":1}`))
	if rec.Code != http.StatusCreated {
		t.Fatalf("setup create status = %d", rec.Code)
	}
	var created struct {
		ID string `json:"id"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &created)

	srv.cfg.SharesOpen = false
	rec = do(t, srv, "POST", "/shares", []byte(`{"b":2}`))
	if rec.Code != http.StatusForbidden {
		t.Fatalf("closed create status = %d, want 403", rec.Code)
	}
	rec = do(t, srv, "GET", "/shares/"+created.ID, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("closed get status = %d, want 200", rec.Code)
	}
}

func TestHealthShape(t *testing.T) {
	srv := newTestServer(t, true)
	rec := do(t, srv, "GET", "/health", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	var health struct {
		Service string `json:"service"`
		Version string `json:"version"`
		Shares  int64  `json:"shares"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &health); err != nil {
		t.Fatal(err)
	}
	if health.Service != "cammap-share" || health.Version != "0.1.0" || health.Shares != 0 {
		t.Fatalf("health = %+v", health)
	}
	_ = do(t, srv, "POST", "/shares", []byte(`{"a":1}`))
	rec = do(t, srv, "GET", "/health", nil)
	_ = json.Unmarshal(rec.Body.Bytes(), &health)
	if health.Shares != 1 {
		t.Fatalf("health shares = %d, want 1", health.Shares)
	}
}

func TestNoOtherEndpoints(t *testing.T) {
	srv := newTestServer(t, true)
	rec := do(t, srv, "POST", "/shares", []byte(`{"a":1}`))
	var created struct {
		ID string `json:"id"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &created)
	for _, tc := range []struct{ method, path string }{
		{"DELETE", "/shares/" + created.ID},
		{"PUT", "/shares/" + created.ID},
		{"PATCH", "/shares/" + created.ID},
		{"GET", "/shares"},
		{"POST", "/shares/" + created.ID},
	} {
		rec := do(t, srv, tc.method, tc.path, []byte(`{"a":9}`))
		if rec.Code != http.StatusMethodNotAllowed && rec.Code != http.StatusNotFound {
			t.Fatalf("%s %s status = %d, want 405 or 404", tc.method, tc.path, rec.Code)
		}
	}
	// And the share is untouched by all of it.
	rec = do(t, srv, "GET", "/shares/"+created.ID, nil)
	body, _ := io.ReadAll(rec.Body)
	if string(body) != `{"a":1}` {
		t.Fatalf("share changed: %s", body)
	}
}
