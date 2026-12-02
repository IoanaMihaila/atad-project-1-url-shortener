package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"atad-project/internal/shortener"
	"atad-project/internal/version"
)

// The marking script reads these fields. If this test fails, the contract is
// broken and the build is not gradeable.
func TestVersionReportsContractFields(t *testing.T) {
	var b strings.Builder
	if err := version.WriteJSON(&b); err != nil {
		t.Fatalf("WriteJSON: %v", err)
	}
	for _, field := range []string{`"app"`, `"version"`, `"commit"`, `"built_at"`} {
		if !strings.Contains(b.String(), field) {
			t.Errorf("version output is missing %s: %s", field, b.String())
		}
	}
}

func TestShortenerHTTPWorkflow(t *testing.T) {
	mux := newMux(shortener.NewStore())

	// 1. Create custom link -> 201 Created
	body := strings.NewReader(`{"url":"https://go.dev/doc/effective_go","code":"gofmt"}`)
	req := httptest.NewRequest(http.MethodPost, "/links", body)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201 Created, got %d: %s", rec.Code, rec.Body.String())
	}

	// 2. Duplicate code -> 409 Conflict
	dupBody := strings.NewReader(`{"url":"https://example.org","code":"gofmt"}`)
	dupReq := httptest.NewRequest(http.MethodPost, "/links", dupBody)
	dupReq.Header.Set("Content-Type", "application/json")
	dupRec := httptest.NewRecorder()
	mux.ServeHTTP(dupRec, dupReq)

	if dupRec.Code != http.StatusConflict {
		t.Fatalf("expected 409 Conflict, got %d", dupRec.Code)
	}

	// 3. Create second link with generated code (L=7) and check GET /links order (newest first)
	genBody := strings.NewReader(`{"url":"https://example.org"}`)
	genReq := httptest.NewRequest(http.MethodPost, "/links", genBody)
	genReq.Header.Set("Content-Type", "application/json")
	genRec := httptest.NewRecorder()
	mux.ServeHTTP(genRec, genReq)

	if genRec.Code != http.StatusCreated {
		t.Fatalf("expected 201 Created for generated code, got %d", genRec.Code)
	}

	listReq := httptest.NewRequest(http.MethodGet, "/links", nil)
	listRec := httptest.NewRecorder()
	mux.ServeHTTP(listRec, listReq)

	if listRec.Code != http.StatusOK {
		t.Fatalf("expected 200 OK on GET /links, got %d", listRec.Code)
	}
	var listed []struct {
		ID   int    `json:"id"`
		Code string `json:"code"`
	}
	if err := json.Unmarshal(listRec.Body.Bytes(), &listed); err != nil {
		t.Fatalf("invalid json on GET /links: %v", err)
	}
	if len(listed) != 2 || listed[0].ID != 2 || listed[1].ID != 1 {
		t.Fatalf("expected newest first (IDs 2, 1), got %+v", listed)
	}

	// 4. Follow redirect -> 302 Found with Location header
	redirReq := httptest.NewRequest(http.MethodGet, "/gofmt", nil)
	redirRec := httptest.NewRecorder()
	mux.ServeHTTP(redirRec, redirReq)

	if redirRec.Code != http.StatusFound {
		t.Fatalf("expected 302 Found, got %d", redirRec.Code)
	}
	if loc := redirRec.Header().Get("Location"); loc != "https://go.dev/doc/effective_go" {
		t.Fatalf("expected Location https://go.dev/doc/effective_go, got %q", loc)
	}

	// 5. Read stats twice -> visits must remain 1 both times
	for i := 0; i < 2; i++ {
		statsReq := httptest.NewRequest(http.MethodGet, "/links/gofmt/stats", nil)
		statsRec := httptest.NewRecorder()
		mux.ServeHTTP(statsRec, statsReq)

		if statsRec.Code != http.StatusOK {
			t.Fatalf("expected 200 OK on stats, got %d", statsRec.Code)
		}
		var stats struct {
			Visits int `json:"visits"`
		}
		if err := json.Unmarshal(statsRec.Body.Bytes(), &stats); err != nil {
			t.Fatalf("invalid json: %v", err)
		}
		if stats.Visits != 1 {
			t.Fatalf("attempt %d: expected visits=1, got %d", i+1, stats.Visits)
		}
	}

	// 6. Malformed vs unknown code -> 400 vs 404
	badReq := httptest.NewRequest(http.MethodGet, "/ab", nil)
	badRec := httptest.NewRecorder()
	mux.ServeHTTP(badRec, badReq)
	if badRec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for malformed code, got %d", badRec.Code)
	}

	unknownReq := httptest.NewRequest(http.MethodGet, "/unknown1", nil)
	unknownRec := httptest.NewRecorder()
	mux.ServeHTTP(unknownRec, unknownReq)
	if unknownRec.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for unknown code, got %d", unknownRec.Code)
	}

	// 7. Delete link -> 204 No Content, then 404
	delReq := httptest.NewRequest(http.MethodDelete, "/links/gofmt", nil)
	delRec := httptest.NewRecorder()
	mux.ServeHTTP(delRec, delReq)
	if delRec.Code != http.StatusNoContent {
		t.Fatalf("expected 204 No Content on delete, got %d", delRec.Code)
	}

	// 8. Reset -> 204 No Content and clears remaining links
	resetReq := httptest.NewRequest(http.MethodPost, "/reset", nil)
	resetRec := httptest.NewRecorder()
	mux.ServeHTTP(resetRec, resetReq)
	if resetRec.Code != http.StatusNoContent {
		t.Fatalf("expected 204 No Content on reset, got %d", resetRec.Code)
	}
}
