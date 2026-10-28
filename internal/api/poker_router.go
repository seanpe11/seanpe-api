package api

import (
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"regexp"
	"seanpe-api/internal/db"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
)

// The pack format and these rules belong to poker-drills: see docs/api-contract.md in that repo.
// The database enforces the same rules (sql/schema/003_poker_tables.sql); checking here as well
// turns a constraint error into a clear 400.
const maxPackBytes = 2 << 20 // 2 MiB

var (
	packIDPattern    = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*\.s(0|[1-9][0-9]*)$`)
	rulesetIDPattern = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)
	semverPattern    = regexp.MustCompile(`^[0-9]+\.[0-9]+\.[0-9]+$`)
	seedPattern      = regexp.MustCompile(`^(0|[1-9][0-9]*)$`)
	sha256Pattern    = regexp.MustCompile(`^[0-9a-f]{64}$`)
)

// PackIndexEntry is one row of GET /poker/packs: the latest revision of a pack, without its drills.
type PackIndexEntry struct {
	PackID           string    `json:"packId" example:"flop-draws-01.s42"`
	Module           string    `json:"module" example:"equity"`
	Title            string    `json:"title" example:"Flop draws"`
	SchemaVersion    int32     `json:"schemaVersion" example:"1"`
	GeneratorVersion string    `json:"generatorVersion" example:"0.1.0"`
	Sha256           string    `json:"sha256"`
	DrillCount       int32     `json:"drillCount" example:"40"`
	UpdatedAt        time.Time `json:"updatedAt"`
}

// PackPublishResponse is the body of a 201 or 200 from PUT /poker/packs/{packId}.
type PackPublishResponse struct {
	PackID           string `json:"packId"`
	GeneratorVersion string `json:"generatorVersion"`
	Sha256           string `json:"sha256"`
	Created          bool   `json:"created"`
}

// PackConflictResponse is the body of a 409: the revision exists with different bytes.
type PackConflictResponse struct {
	PackID           string `json:"packId"`
	GeneratorVersion string `json:"generatorVersion"`
	StoredSha256     string `json:"storedSha256"`
	SentSha256       string `json:"sentSha256"`
}

// packEnvelope is the part of a pack the API checks. Drills are only counted: validating them
// against the full schema is the publisher's job, so new drill types don't need an API deploy.
type packEnvelope struct {
	SchemaVersion *int    `json:"schemaVersion"`
	PackID        *string `json:"packId"`
	Module        *string `json:"module"`
	Title         *string `json:"title"`
	Generator     *struct {
		Version     *string `json:"version"`
		RulesetID   *string `json:"rulesetId"`
		RulesetHash *string `json:"rulesetHash"`
		Seed        *string `json:"seed"`
	} `json:"generator"`
	Drills *[]json.RawMessage `json:"drills"`
}

// PokerRouter sets up the drill pack routes. Reads are public; PUT needs X-API-Key (main.go).
// It takes the db.Querier interface instead of *db.Queries so tests can pass a fake.
func PokerRouter(router *gin.RouterGroup, queries db.Querier) {
	router.GET("/packs", func(c *gin.Context) { listPacks(c, queries) })
	router.GET("/packs/by-hash/:sha256", func(c *gin.Context) { getPackByHash(c, queries) })
	router.GET("/packs/:packId", func(c *gin.Context) { getLatestPack(c, queries) })
	router.PUT("/packs/:packId", func(c *gin.Context) { putPack(c, queries) })
}

// listPacks godoc
//
//	@Summary		List drill packs
//	@Description	The latest revision (highest generator version) of each pack, sorted by packId. Supports If-None-Match.
//	@Tags			poker
//	@Produce		json
//	@Success		200	{array}		PackIndexEntry
//	@Success		304	"Not modified"
//	@Router			/poker/packs [get]
func listPacks(c *gin.Context, queries db.Querier) {
	rows, err := queries.ListLatestPacks(c.Request.Context())
	if err != nil {
		log.Println("poker: list packs:", err)
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: "failed to list packs"})
		return
	}

	// The index changes exactly when some pack's latest hash changes, so hash those pairs
	entries := make([]PackIndexEntry, 0, len(rows))
	h := sha256.New()
	for _, r := range rows {
		entries = append(entries, PackIndexEntry{
			PackID:           r.PackID,
			Module:           r.Module,
			Title:            r.Title,
			SchemaVersion:    r.SchemaVersion,
			GeneratorVersion: r.GeneratorVersion,
			Sha256:           r.Sha256,
			DrillCount:       r.DrillCount,
			UpdatedAt:        r.CreatedAt.UTC(), // revisions never change, so this is when the latest one landed
		})
		io.WriteString(h, r.PackID+" "+r.Sha256+"\n")
	}
	etag := `W/"` + hex.EncodeToString(h.Sum(nil)) + `"`

	c.Header("ETag", etag)
	c.Header("Cache-Control", "no-cache")
	if etagMatches(c.GetHeader("If-None-Match"), etag) {
		c.Status(http.StatusNotModified)
		return
	}
	c.JSON(http.StatusOK, entries)
}

// getLatestPack godoc
//
//	@Summary		Get a drill pack
//	@Description	The latest revision's exact bytes, with ETag = its sha256. Supports If-None-Match.
//	@Tags			poker
//	@Produce		json
//	@Param			packId	path	string	true	"Pack id, e.g. flop-draws-01.s42"
//	@Success		200		"The pack (schema owned by poker-drills)"
//	@Success		304		"Not modified"
//	@Failure		404		{object}	ErrorResponse
//	@Router			/poker/packs/{packId} [get]
func getLatestPack(c *gin.Context, queries db.Querier) {
	packID := c.Param("packId")
	if !validPackID(packID) {
		c.JSON(http.StatusNotFound, ErrorResponse{Error: "pack not found"})
		return
	}

	row, err := queries.GetLatestPack(c.Request.Context(), packID)
	if errors.Is(err, sql.ErrNoRows) {
		c.JSON(http.StatusNotFound, ErrorResponse{Error: "pack not found"})
		return
	}
	if err != nil {
		log.Println("poker: get pack:", err)
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: "failed to get pack"})
		return
	}

	// no-cache, not immutable: a generator bump changes what this URL returns
	servePackBytes(c, row.Sha256, row.PackRaw, "no-cache")
}

// getPackByHash godoc
//
//	@Summary		Get one exact pack revision
//	@Description	The revision whose bytes hash to sha256. Its content can never change, so it is cached as immutable.
//	@Tags			poker
//	@Produce		json
//	@Param			sha256	path	string	true	"64 lowercase hex"
//	@Success		200		"The pack (schema owned by poker-drills)"
//	@Success		304		"Not modified"
//	@Failure		404		{object}	ErrorResponse
//	@Router			/poker/packs/by-hash/{sha256} [get]
func getPackByHash(c *gin.Context, queries db.Querier) {
	hash := c.Param("sha256")
	if !sha256Pattern.MatchString(hash) {
		c.JSON(http.StatusNotFound, ErrorResponse{Error: "pack not found"})
		return
	}

	raw, err := queries.GetPackByHash(c.Request.Context(), hash)
	if errors.Is(err, sql.ErrNoRows) {
		c.JSON(http.StatusNotFound, ErrorResponse{Error: "pack not found"})
		return
	}
	if err != nil {
		log.Println("poker: get pack by hash:", err)
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: "failed to get pack"})
		return
	}

	servePackBytes(c, hash, raw, "public, max-age=31536000, immutable")
}

// putPack godoc
//
//	@Summary		Publish a drill pack revision
//	@Description	Body is the pack's canonical bytes, stored as sent. 201 for a new revision, 200 if this exact revision is already stored, 409 if it is stored with different bytes.
//	@Tags			poker
//	@Accept			json
//	@Produce		json
//	@Security		ApiKeyAuth
//	@Param			packId	path		string	true	"Pack id; must match the body's packId"
//	@Success		201		{object}	PackPublishResponse
//	@Success		200		{object}	PackPublishResponse
//	@Failure		400		{object}	ErrorResponse
//	@Failure		401		{object}	ErrorResponse
//	@Failure		409		{object}	PackConflictResponse
//	@Failure		413		{object}	ErrorResponse
//	@Router			/poker/packs/{packId} [put]
func putPack(c *gin.Context, queries db.Querier) {
	// Read the raw bytes: the hash is over exactly what was sent, never a re-serialisation
	body, err := io.ReadAll(http.MaxBytesReader(c.Writer, c.Request.Body, maxPackBytes))
	if err != nil {
		var tooBig *http.MaxBytesError
		if errors.As(err, &tooBig) {
			c.JSON(http.StatusRequestEntityTooLarge, ErrorResponse{Error: "pack is larger than 2 MiB"})
			return
		}
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "could not read the request body"})
		return
	}

	pathID := c.Param("packId")
	generatorVersion, problem := checkEnvelope(body, pathID)
	if problem != "" {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: problem})
		return
	}

	sum := sha256.Sum256(body)
	sentHash := hex.EncodeToString(sum[:])
	ctx := c.Request.Context()

	inserted, err := queries.InsertPackRevision(ctx, body)
	if err == nil {
		c.JSON(http.StatusCreated, PackPublishResponse{
			PackID: inserted.PackID, GeneratorVersion: inserted.GeneratorVersion, Sha256: inserted.Sha256, Created: true,
		})
		return
	}
	if !errors.Is(err, sql.ErrNoRows) {
		log.Println("poker: insert pack:", err)
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: "failed to store pack"})
		return
	}

	// ErrNoRows: ON CONFLICT DO NOTHING, so this revision already exists. Same bytes or not?
	storedHash, err := queries.GetPackRevisionHash(ctx, db.GetPackRevisionHashParams{
		PackID: pathID, GeneratorVersion: generatorVersion,
	})
	if err != nil {
		log.Println("poker: get revision hash:", err)
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: "failed to store pack"})
		return
	}
	if storedHash != sentHash {
		c.JSON(http.StatusConflict, PackConflictResponse{
			PackID: pathID, GeneratorVersion: generatorVersion, StoredSha256: storedHash, SentSha256: sentHash,
		})
		return
	}
	c.JSON(http.StatusOK, PackPublishResponse{
		PackID: pathID, GeneratorVersion: generatorVersion, Sha256: sentHash, Created: false,
	})
}

// checkEnvelope checks the fields the API relies on and returns the generator version,
// or a message saying what's wrong.
func checkEnvelope(body []byte, pathID string) (string, string) {
	// Go's decoder quietly replaces invalid UTF-8, but Postgres would refuse it, so check first
	if !utf8.Valid(body) {
		return "", "body is not valid UTF-8"
	}
	var p packEnvelope
	if err := json.Unmarshal(body, &p); err != nil {
		return "", "body is not a valid pack JSON object: " + err.Error()
	}
	switch {
	case p.SchemaVersion == nil || *p.SchemaVersion != 1:
		return "", "unsupported schemaVersion (this server accepts 1)"
	case p.PackID == nil || *p.PackID != pathID:
		return "", "body packId must equal the packId in the URL"
	case !validPackID(pathID):
		return "", "packId must look like <rulesetId>.s<seed>, at most 100 characters"
	case p.Module == nil || *p.Module == "":
		return "", "module is required"
	case p.Title == nil || *p.Title == "":
		return "", "title is required"
	case p.Generator == nil:
		return "", "generator is required"
	}

	g := p.Generator
	switch {
	case g.Version == nil || !semverPattern.MatchString(*g.Version):
		return "", "generator.version must be X.Y.Z"
	case g.RulesetID == nil || !rulesetIDPattern.MatchString(*g.RulesetID):
		return "", "generator.rulesetId is missing or malformed"
	case g.RulesetHash == nil || !sha256Pattern.MatchString(*g.RulesetHash):
		return "", "generator.rulesetHash must be 64 lowercase hex"
	case g.Seed == nil || !seedPattern.MatchString(*g.Seed):
		return "", "generator.seed must be a decimal string"
	case pathID != *g.RulesetID+".s"+*g.Seed:
		return "", "packId must equal generator.rulesetId + \".s\" + generator.seed"
	case p.Drills == nil || len(*p.Drills) < 1 || len(*p.Drills) > 2000:
		return "", "drills must be an array of 1 to 2000 drills"
	}
	return *g.Version, ""
}

func validPackID(id string) bool {
	return len(id) <= 100 && packIDPattern.MatchString(id)
}

// servePackBytes sends a stored pack unchanged, with its hash as a strong ETag.
func servePackBytes(c *gin.Context, hash string, raw []byte, cacheControl string) {
	etag := `"` + hash + `"`
	c.Header("ETag", etag)
	c.Header("Cache-Control", cacheControl)
	if etagMatches(c.GetHeader("If-None-Match"), etag) {
		c.Status(http.StatusNotModified)
		return
	}
	c.Data(http.StatusOK, "application/json", raw)
}

// etagMatches reports whether an If-None-Match header names etag. It's a weak comparison,
// which is what RFC 9110 asks for on If-None-Match: W/"x" and "x" match.
func etagMatches(ifNoneMatch, etag string) bool {
	if ifNoneMatch == "" {
		return false
	}
	want := strings.TrimPrefix(etag, "W/")
	for _, candidate := range strings.Split(ifNoneMatch, ",") {
		candidate = strings.TrimSpace(candidate)
		if candidate == "*" || strings.TrimPrefix(candidate, "W/") == want {
			return true
		}
	}
	return false
}
