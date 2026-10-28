package api

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"seanpe-api/internal/db"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

// The sample pack from poker-drills (examples/sample-pack.v1.json), canonical bytes.
const samplePackHash = "6e595574a35c8c4506061f815bbf608d71ea08d62a785a0673ffa76c22e77c84"

// fakePackStore stands in for Postgres. Embedding db.Querier satisfies the rest of the
// interface; calling a method it doesn't override panics, which is fine for these tests.
// It derives pack_id and generator_version from the bytes, like the table's trigger does.
// The semver "latest" ordering lives in SQL, so here "latest" is simply the last insert.
type fakePackStore struct {
	db.Querier
	revisions []db.InsertPackRevisionRow
	raw       map[string][]byte // by sha256
}

func newFakePackStore() *fakePackStore {
	return &fakePackStore{raw: map[string][]byte{}}
}

func (f *fakePackStore) InsertPackRevision(_ context.Context, packRaw []byte) (db.InsertPackRevisionRow, error) {
	var p struct {
		PackID    string `json:"packId"`
		Generator struct {
			Version string `json:"version"`
		} `json:"generator"`
	}
	if err := json.Unmarshal(packRaw, &p); err != nil {
		return db.InsertPackRevisionRow{}, err
	}
	for _, r := range f.revisions {
		if r.PackID == p.PackID && r.GeneratorVersion == p.Generator.Version {
			return db.InsertPackRevisionRow{}, sql.ErrNoRows // ON CONFLICT DO NOTHING
		}
	}
	row := db.InsertPackRevisionRow{PackID: p.PackID, GeneratorVersion: p.Generator.Version, Sha256: sha256Hex(packRaw)}
	f.revisions = append(f.revisions, row)
	f.raw[row.Sha256] = packRaw
	return row, nil
}

func (f *fakePackStore) GetPackRevisionHash(_ context.Context, arg db.GetPackRevisionHashParams) (string, error) {
	for _, r := range f.revisions {
		if r.PackID == arg.PackID && r.GeneratorVersion == arg.GeneratorVersion {
			return r.Sha256, nil
		}
	}
	return "", sql.ErrNoRows
}

func (f *fakePackStore) GetLatestPack(_ context.Context, packID string) (db.GetLatestPackRow, error) {
	for i := len(f.revisions) - 1; i >= 0; i-- {
		if r := f.revisions[i]; r.PackID == packID {
			return db.GetLatestPackRow{Sha256: r.Sha256, PackRaw: f.raw[r.Sha256]}, nil
		}
	}
	return db.GetLatestPackRow{}, sql.ErrNoRows
}

func (f *fakePackStore) GetPackByHash(_ context.Context, hash string) ([]byte, error) {
	if raw, ok := f.raw[hash]; ok {
		return raw, nil
	}
	return nil, sql.ErrNoRows
}

func (f *fakePackStore) ListLatestPacks(_ context.Context) ([]db.ListLatestPacksRow, error) {
	rows := []db.ListLatestPacksRow{}
	for _, r := range f.revisions {
		rows = append(rows, db.ListLatestPacksRow{
			PackID: r.PackID, Module: "equity", Title: "Sample", SchemaVersion: 1,
			GeneratorVersion: r.GeneratorVersion, Sha256: r.Sha256, DrillCount: 5,
		})
	}
	return rows, nil
}

func sha256Hex(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

func samplePack(t *testing.T) []byte {
	t.Helper()
	raw, err := os.ReadFile("testdata/sample-pack.v1.json")
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

// editPack decodes the sample pack, changes it, and re-encodes it. The result isn't canonical,
// which doesn't matter here: the server hashes whatever bytes it gets.
func editPack(t *testing.T, change func(p map[string]any)) []byte {
	t.Helper()
	var p map[string]any
	if err := json.Unmarshal(samplePack(t), &p); err != nil {
		t.Fatal(err)
	}
	change(p)
	out, err := json.Marshal(p)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// newPokerTestRouter mounts the poker routes the way main.go does.
func newPokerTestRouter(store db.Querier) *gin.Engine {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	v1 := router.Group("/api/v1", RequireAPIKeyForWrites("secret"))
	PokerRouter(v1.Group("/poker"), store)
	return router
}

func doRequest(router http.Handler, method, path string, body []byte, headers map[string]string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, bytes.NewReader(body))
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}

func putSample(router http.Handler, body []byte) *httptest.ResponseRecorder {
	return doRequest(router, http.MethodPut, "/api/v1/poker/packs/sample-equity.s0", body,
		map[string]string{"X-API-Key": "secret", "Content-Type": "application/json"})
}

func TestPutPackPublishRules(t *testing.T) {
	store := newFakePackStore()
	router := newPokerTestRouter(store)
	pack := samplePack(t)

	// First publish: new pack, first revision
	rec := putSample(router, pack)
	if rec.Code != http.StatusCreated {
		t.Fatalf("first PUT: got %d, want 201 (body %s)", rec.Code, rec.Body.String())
	}
	var created PackPublishResponse
	json.Unmarshal(rec.Body.Bytes(), &created)
	want := PackPublishResponse{PackID: "sample-equity.s0", GeneratorVersion: "0.1.0", Sha256: samplePackHash, Created: true}
	if created != want {
		t.Errorf("first PUT body: got %+v, want %+v", created, want)
	}

	// Same bytes again: idempotent no-op
	rec = putSample(router, pack)
	if rec.Code != http.StatusOK {
		t.Fatalf("re-PUT: got %d, want 200 (body %s)", rec.Code, rec.Body.String())
	}
	var again PackPublishResponse
	json.Unmarshal(rec.Body.Bytes(), &again)
	if again.Created || again.Sha256 != samplePackHash {
		t.Errorf("re-PUT body: got %+v, want created=false and the same hash", again)
	}

	// Same packId and generator version, different bytes: a determinism bug, never overwritten
	changed := editPack(t, func(p map[string]any) { p["title"] = "Something else" })
	rec = putSample(router, changed)
	if rec.Code != http.StatusConflict {
		t.Fatalf("conflicting PUT: got %d, want 409 (body %s)", rec.Code, rec.Body.String())
	}
	var conflict PackConflictResponse
	json.Unmarshal(rec.Body.Bytes(), &conflict)
	if conflict.StoredSha256 != samplePackHash || conflict.SentSha256 != sha256Hex(changed) || conflict.GeneratorVersion != "0.1.0" {
		t.Errorf("409 body: got %+v", conflict)
	}

	// A new generator version is a new revision of the same pack
	bumped := editPack(t, func(p map[string]any) { p["generator"].(map[string]any)["version"] = "0.2.0" })
	rec = putSample(router, bumped)
	if rec.Code != http.StatusCreated {
		t.Fatalf("new revision PUT: got %d, want 201 (body %s)", rec.Code, rec.Body.String())
	}

	// The original revision is still there, byte for byte
	rec = doRequest(router, http.MethodGet, "/api/v1/poker/packs/by-hash/"+samplePackHash, nil, nil)
	if rec.Code != http.StatusOK || !bytes.Equal(rec.Body.Bytes(), pack) {
		t.Errorf("old revision by hash: got %d and %d bytes, want 200 and the original bytes", rec.Code, rec.Body.Len())
	}
}

func TestPutPackRejects(t *testing.T) {
	tests := []struct {
		name       string
		path       string
		key        string
		body       func(t *testing.T) []byte
		wantStatus int
	}{
		{"no API key", "/api/v1/poker/packs/sample-equity.s0", "", samplePack, http.StatusUnauthorized},
		{"over 2 MiB", "/api/v1/poker/packs/sample-equity.s0", "secret",
			func(t *testing.T) []byte { return bytes.Repeat([]byte(" "), maxPackBytes+1) }, http.StatusRequestEntityTooLarge},
		{"not JSON", "/api/v1/poker/packs/sample-equity.s0", "secret",
			func(t *testing.T) []byte { return []byte("not json") }, http.StatusBadRequest},
		{"invalid UTF-8", "/api/v1/poker/packs/sample-equity.s0", "secret",
			func(t *testing.T) []byte { return []byte("{\"title\":\"\xff\"}") }, http.StatusBadRequest},
		{"path and body packId differ", "/api/v1/poker/packs/other-pack.s0", "secret", samplePack, http.StatusBadRequest},
		{"unknown schemaVersion", "/api/v1/poker/packs/sample-equity.s0", "secret",
			func(t *testing.T) []byte { return editPack(t, func(p map[string]any) { p["schemaVersion"] = 2 }) }, http.StatusBadRequest},
		{"seed sent as a number", "/api/v1/poker/packs/sample-equity.s0", "secret",
			func(t *testing.T) []byte {
				return editPack(t, func(p map[string]any) { p["generator"].(map[string]any)["seed"] = 0 })
			}, http.StatusBadRequest},
		{"packId doesn't match rulesetId and seed", "/api/v1/poker/packs/sample-equity.s0", "secret",
			func(t *testing.T) []byte {
				return editPack(t, func(p map[string]any) { p["generator"].(map[string]any)["seed"] = "7" })
			}, http.StatusBadRequest},
		{"generator version isn't X.Y.Z", "/api/v1/poker/packs/sample-equity.s0", "secret",
			func(t *testing.T) []byte {
				return editPack(t, func(p map[string]any) { p["generator"].(map[string]any)["version"] = "0.1.0-beta" })
			}, http.StatusBadRequest},
		{"no drills", "/api/v1/poker/packs/sample-equity.s0", "secret",
			func(t *testing.T) []byte { return editPack(t, func(p map[string]any) { p["drills"] = []any{} }) }, http.StatusBadRequest},
		{"unknown drill types are accepted (additive)", "/api/v1/poker/packs/sample-equity.s0", "secret",
			func(t *testing.T) []byte {
				return editPack(t, func(p map[string]any) {
					p["drills"] = append(p["drills"].([]any), map[string]any{"type": "someFutureDrill"})
				})
			}, http.StatusCreated},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			router := newPokerTestRouter(newFakePackStore())
			headers := map[string]string{"Content-Type": "application/json"}
			if tt.key != "" {
				headers["X-API-Key"] = tt.key
			}
			rec := doRequest(router, http.MethodPut, tt.path, tt.body(t), headers)
			if rec.Code != tt.wantStatus {
				t.Errorf("got %d, want %d (body %s)", rec.Code, tt.wantStatus, rec.Body.String())
			}
		})
	}
}

func TestGetPacks(t *testing.T) {
	store := newFakePackStore()
	router := newPokerTestRouter(store)
	pack := samplePack(t)
	if rec := putSample(router, pack); rec.Code != http.StatusCreated {
		t.Fatalf("setup PUT: got %d", rec.Code)
	}
	strongETag := `"` + samplePackHash + `"`

	t.Run("latest revision is the exact bytes", func(t *testing.T) {
		rec := doRequest(router, http.MethodGet, "/api/v1/poker/packs/sample-equity.s0", nil, nil)
		if rec.Code != http.StatusOK || !bytes.Equal(rec.Body.Bytes(), pack) {
			t.Fatalf("got %d, want 200 and the stored bytes", rec.Code)
		}
		if got := rec.Header().Get("ETag"); got != strongETag {
			t.Errorf("ETag: got %s, want %s", got, strongETag)
		}
		if got := rec.Header().Get("Cache-Control"); got != "no-cache" {
			t.Errorf("Cache-Control: got %q, want no-cache (a generator bump changes this URL)", got)
		}
		if got := rec.Header().Get("Content-Type"); got != "application/json" {
			t.Errorf("Content-Type: got %q", got)
		}
	})

	t.Run("latest revision answers If-None-Match with 304", func(t *testing.T) {
		rec := doRequest(router, http.MethodGet, "/api/v1/poker/packs/sample-equity.s0", nil,
			map[string]string{"If-None-Match": strongETag})
		if rec.Code != http.StatusNotModified || rec.Body.Len() != 0 {
			t.Errorf("got %d with %d bytes, want 304 and no body", rec.Code, rec.Body.Len())
		}
	})

	t.Run("by hash is cached as immutable", func(t *testing.T) {
		rec := doRequest(router, http.MethodGet, "/api/v1/poker/packs/by-hash/"+samplePackHash, nil, nil)
		if rec.Code != http.StatusOK || !bytes.Equal(rec.Body.Bytes(), pack) {
			t.Fatalf("got %d, want 200 and the stored bytes", rec.Code)
		}
		if got := rec.Header().Get("Cache-Control"); got != "public, max-age=31536000, immutable" {
			t.Errorf("Cache-Control: got %q", got)
		}
		if got := rec.Header().Get("ETag"); got != strongETag {
			t.Errorf("ETag: got %s", got)
		}
	})

	for _, path := range []string{
		"/api/v1/poker/packs/no-such-pack.s1",
		"/api/v1/poker/packs/Not_A_Pack_Id",
		"/api/v1/poker/packs/by-hash/" + strings.Repeat("0", 64),
		"/api/v1/poker/packs/by-hash/not-a-hash",
	} {
		t.Run("404 for "+path, func(t *testing.T) {
			if rec := doRequest(router, http.MethodGet, path, nil, nil); rec.Code != http.StatusNotFound {
				t.Errorf("got %d, want 404", rec.Code)
			}
		})
	}

	t.Run("index has the contract's fields, and an ETag", func(t *testing.T) {
		rec := doRequest(router, http.MethodGet, "/api/v1/poker/packs", nil, nil)
		if rec.Code != http.StatusOK {
			t.Fatalf("got %d", rec.Code)
		}
		var entries []map[string]any
		if err := json.Unmarshal(rec.Body.Bytes(), &entries); err != nil || len(entries) != 1 {
			t.Fatalf("body %s: %v", rec.Body.String(), err)
		}
		for _, key := range []string{"packId", "module", "title", "schemaVersion", "generatorVersion", "sha256", "drillCount", "updatedAt"} {
			if _, ok := entries[0][key]; !ok {
				t.Errorf("index entry is missing %q", key)
			}
		}
		if len(entries[0]) != 8 {
			t.Errorf("index entry has %d fields, want exactly the contract's 8: %v", len(entries[0]), entries[0])
		}

		etag := rec.Header().Get("ETag")
		if etag == "" {
			t.Fatal("index has no ETag")
		}
		rec = doRequest(router, http.MethodGet, "/api/v1/poker/packs", nil, map[string]string{"If-None-Match": etag})
		if rec.Code != http.StatusNotModified {
			t.Errorf("index with If-None-Match: got %d, want 304", rec.Code)
		}
	})
}

func TestETagMatches(t *testing.T) {
	tests := []struct {
		header, etag string
		want         bool
	}{
		{"", `"abc"`, false},
		{`"abc"`, `"abc"`, true},
		{`W/"abc"`, `"abc"`, true},
		{`"abc"`, `W/"abc"`, true},
		{`"x", "abc"`, `"abc"`, true},
		{"*", `"abc"`, true},
		{`"abd"`, `"abc"`, false},
	}
	for _, tt := range tests {
		if got := etagMatches(tt.header, tt.etag); got != tt.want {
			t.Errorf("etagMatches(%q, %q) = %v, want %v", tt.header, tt.etag, got, tt.want)
		}
	}
}
