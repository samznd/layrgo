package app

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"sample/backend/internal/platform/db"
)

// newTestServer runs the whole API against an in-memory database.
func newTestServer(t *testing.T) *httptest.Server {
	t.Helper()
	ctx := context.Background()
	conn, err := db.Open(ctx, ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })
	if err := Migrate(ctx, conn); err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(Handler(conn, slog.New(slog.NewTextHandler(io.Discard, nil))))
	t.Cleanup(srv.Close)
	return srv
}

func do(t *testing.T, method, url, body string) (int, map[string]any) {
	t.Helper()
	req, err := http.NewRequest(method, url, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var out map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&out)
	return resp.StatusCode, out
}

func TestNotesEndToEnd(t *testing.T) {
	srv := newTestServer(t)
	base := srv.URL + BaseURL

	if code, body := do(t, "GET", base+"/health", ""); code != 200 || body["status"] != "ok" {
		t.Fatalf("health: %d %v", code, body)
	}

	code, created := do(t, "POST", base+"/notes", `{"title":"First","body":"hello"}`)
	if code != http.StatusCreated || created["title"] != "First" {
		t.Fatalf("create: %d %v", code, created)
	}

	if code, body := do(t, "GET", base+"/notes/1", ""); code != 200 || body["body"] != "hello" {
		t.Fatalf("get: %d %v", code, body)
	}

	if code, body := do(t, "GET", base+"/notes/99", ""); code != 404 || body["message"] != "note not found" {
		t.Fatalf("missing: %d %v", code, body)
	}

	if code, body := do(t, "POST", base+"/notes", `{"title":"  "}`); code != 400 || body["message"] != "title is required" {
		t.Fatalf("invalid: %d %v", code, body)
	}

	// Malformed JSON gets a 400 without the decoder's internal message.
	if code, body := do(t, "POST", base+"/notes", `{`); code != 400 || body["message"] != "the request is invalid" {
		t.Fatalf("malformed: %d %v", code, body)
	}
}
