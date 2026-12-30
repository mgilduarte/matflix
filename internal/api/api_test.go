package api_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	stddraw "image/draw"
	"image/png"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/mgilduarte/matflix/internal/api"
	"github.com/mgilduarte/matflix/internal/config"
	"github.com/mgilduarte/matflix/internal/fsguard"
	"github.com/mgilduarte/matflix/internal/jobs"
	"github.com/mgilduarte/matflix/internal/scanner"
	"github.com/mgilduarte/matflix/internal/store"
)

type testEnv struct {
	t       *testing.T
	base    string
	media   string
	client  *http.Client
	handler http.Handler
}

func setupEnv(t *testing.T) *testEnv {
	t.Helper()
	base := t.TempDir()
	media := filepath.Join(base, "media")
	dataDir := filepath.Join(base, "data")

	files := map[string][]byte{
		"movies/Dune.Part.Two.2024.2160p.WEB-DL.mkv":                                           bytes.Repeat([]byte("DUNE"), 512),
		"movies/The Matrix (1999)/The.Matrix.1999.1080p.BluRay.x264-GRP.mkv":                   bytes.Repeat([]byte("MATRIX"), 700),
		"movies/The Matrix (1999)/notes.txt":                                                   []byte("ignorado"),
		"movies/Dune.Part.Two.2024.sample.mkv":                                                 []byte("sample ignorada"),
		"movies/.oculta/Pelicula.Oculta.2020.mkv":                                              []byte("hidden"),
		"series/Breaking Bad (2008)/Season 01/Breaking.Bad.S01E01.Pilot.1080p.BluRay.x264.mkv": bytes.Repeat([]byte("PILOT"), 300),
		"series/Breaking Bad (2008)/Season 01/Breaking.Bad.S01E02.Cats.in.the.Bag.1080p.mkv":   bytes.Repeat([]byte("CATS"), 320),
		"other/Concierto.2022.1080p.mkv":                                                       bytes.Repeat([]byte("LIVE"), 256),
		"moved/Moved.Movie.2021.1080p.mkv":                                                     []byte("moved movie bytes"),
	}
	for rel, data := range files {
		full := filepath.Join(media, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	writePNG(t, filepath.Join(media, "movies", "The Matrix (1999)", "poster.png"), color.RGBA{R: 180, G: 40, B: 220, A: 255})
	writePNG(t, filepath.Join(media, "series", "Breaking Bad (2008)", "folder.jpg"), color.RGBA{R: 30, G: 160, B: 90, A: 255})

	roots, err := fsguard.New([]fsguard.Root{{Path: media, Label: "Medios"}})
	if err != nil {
		t.Fatal(err)
	}
	st, err := store.Open(filepath.Join(dataDir, "matflix.db"))
	if err != nil {
		t.Fatal(err)
	}
	appCtx, cancel := context.WithCancel(context.Background())
	sc := scanner.New(st, "", 2) // no ffprobe in unit tests
	mgr := jobs.NewManager(appCtx, st, sc)
	cfg := config.Config{DataDir: dataDir, DBPath: filepath.Join(dataDir, "matflix.db"), FFmpegPath: "", FFprobePath: "", MediaRoots: []config.MediaRoot{{Path: media, Label: "Medios"}}}
	h := api.New(api.Options{Config: cfg, Store: st, Roots: roots, Jobs: mgr, Version: "test"}).Handler()
	srv := httptest.NewServer(h)
	t.Cleanup(func() {
		cancel()
		mgr.Wait()
		srv.Close()
		_ = st.Close()
	})
	return &testEnv{t: t, base: srv.URL, media: media, client: srv.Client(), handler: h}
}

func writePNG(t *testing.T, path string, c color.Color) {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 60, 90))
	stddraw.Draw(img, img.Bounds(), &image.Uniform{C: c}, image.Point{}, stddraw.Src)
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
}

func (e *testEnv) request(method, path string, body any, headers map[string]string) (*http.Response, []byte) {
	e.t.Helper()
	var reader io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			e.t.Fatal(err)
		}
		reader = bytes.NewReader(b)
	}
	req, err := http.NewRequest(method, e.base+path, reader)
	if err != nil {
		e.t.Fatal(err)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := e.client.Do(req)
	if err != nil {
		e.t.Fatal(err)
	}
	data, err := io.ReadAll(resp.Body)
	resp.Body.Close()
	if err != nil {
		e.t.Fatal(err)
	}
	return resp, data
}

func (e *testEnv) json(method, path string, body any, want int) map[string]any {
	e.t.Helper()
	resp, data := e.request(method, path, body, nil)
	if resp.StatusCode != want {
		e.t.Fatalf("%s %s => %d, want %d; body=%s", method, path, resp.StatusCode, want, data)
	}
	if want == http.StatusNoContent {
		return nil
	}
	var out map[string]any
	if err := json.Unmarshal(data, &out); err != nil {
		e.t.Fatalf("%s %s: JSON inválido: %v; body=%s", method, path, err, data)
	}
	return out
}

func (e *testEnv) waitJob(job map[string]any) map[string]any {
	e.t.Helper()
	id := job["id"].(string)
	deadline := time.Now().Add(10 * time.Second)
	for {
		got := e.json("GET", "/api/jobs/"+id, nil, 200)["job"].(map[string]any)
		status := got["status"].(string)
		if status != "running" && status != "queued" {
			if status != "success" {
				e.t.Fatalf("job %s terminó con %s: %+v", id, status, got)
			}
			return got
		}
		if time.Now().After(deadline) {
			e.t.Fatalf("timeout esperando job %s", id)
		}
		time.Sleep(15 * time.Millisecond)
	}
}

func (e *testEnv) createLibrary(name, typ, path string) map[string]any {
	e.t.Helper()
	out := e.json("POST", "/api/libraries", map[string]any{"name": name, "type": typ, "path": path}, http.StatusCreated)
	if job, ok := out["job"].(map[string]any); ok {
		e.waitJob(job)
	}
	id := int64(out["library"].(map[string]any)["id"].(float64))
	return e.json("GET", fmt.Sprintf("/api/libraries/%d", id), nil, 200)["library"].(map[string]any)
}

func arr(v any) []any {
	a, _ := v.([]any)
	return a
}

func obj(v any) map[string]any {
	m, _ := v.(map[string]any)
	return m
}

func num(v any) int64 {
	f, _ := v.(float64)
	return int64(f)
}

func findMedia(items []any, title string) map[string]any {
	for _, it := range items {
		m := obj(it)
		if m["title"] == title {
			return m
		}
	}
	return nil
}

func findSection(sections []any, id string) map[string]any {
	for _, s := range sections {
		m := obj(s)
		if m["id"] == id {
			return m
		}
	}
	return nil
}

func TestAPIOfficialFlow(t *testing.T) {
	e := setupEnv(t)

	// Health + filesystem browser.
	health := e.json("GET", "/api/health", nil, 200)
	if health["status"] != "ok" {
		t.Fatalf("health: %+v", health)
	}
	roots := arr(e.json("GET", "/api/fs/roots", nil, 200)["roots"])
	if len(roots) != 1 || obj(roots[0])["path"] != e.media || obj(roots[0])["exists"] != true {
		t.Fatalf("roots: %+v", roots)
	}
	browse := e.json("GET", "/api/fs/browse?path="+url.QueryEscape(e.media), nil, 200)
	if browse["path"] != e.media || browse["is_root"] != true || browse["parent"] != nil {
		t.Fatalf("browse root: %+v", browse)
	}
	// movies, series, other and moved; hidden .oculta is filtered out.
	if len(arr(browse["entries"])) != 4 {
		t.Fatalf("expected folders in browse: %+v", browse["entries"])
	}
	moviesBrowse := e.json("GET", "/api/fs/browse?path="+url.QueryEscape(filepath.Join(e.media, "movies")), nil, 200)
	if len(arr(moviesBrowse["entries"])) != 1 || obj(arr(moviesBrowse["entries"])[0])["name"] != "The Matrix (1999)" {
		t.Fatalf("hidden/system folders should be filtered: %+v", moviesBrowse["entries"])
	}
	// Solo Dune está directamente en movies/; Matrix vive en una subcarpeta y
	// el archivo .sample.mkv se excluye igual que en el escáner.
	if num(moviesBrowse["video_files"]) != 1 {
		t.Fatalf("direct video_files = %v, want 1 (sample excluded)", moviesBrowse["video_files"])
	}
	// Traversal and outside paths are rejected.
	if resp, _ := e.request("GET", "/api/fs/browse?path="+url.QueryEscape(filepath.Dir(e.media)), nil, nil); resp.StatusCode != http.StatusForbidden {
		t.Fatalf("outside browse = %d, want 403", resp.StatusCode)
	}
	if resp, _ := e.request("GET", "/api/fs/browse?path="+url.QueryEscape(filepath.Join(e.media, "movies", "..", "..")), nil, nil); resp.StatusCode != http.StatusForbidden {
		t.Fatalf("traversal browse = %d, want 403", resp.StatusCode)
	}

	// Create libraries: scan starts automatically and indexes incrementally.
	moviesLib := e.createLibrary("Películas", "movies", filepath.Join(e.media, "movies"))
	if num(moviesLib["item_count"]) != 2 {
		got := e.json("GET", fmt.Sprintf("/api/libraries/%d/items", num(moviesLib["id"])), nil, 200)
		t.Fatalf("movies item_count = %v, want 2 (sample + hidden excluded); items=%+v", moviesLib["item_count"], got["items"])
	}
	seriesLib := e.createLibrary("Series", "series", filepath.Join(e.media, "series"))
	if num(seriesLib["item_count"]) != 2 || num(seriesLib["series_count"]) != 1 {
		t.Fatalf("series counts: %+v", seriesLib)
	}
	otherLib := e.createLibrary("Otros", "other", filepath.Join(e.media, "other"))
	if num(otherLib["item_count"]) != 1 {
		t.Fatalf("other counts: %+v", otherLib)
	}
	musicLike := e.json("POST", "/api/libraries", map[string]any{"name": "Mala", "type": "music", "path": filepath.Join(e.media, "other")}, http.StatusBadRequest)
	if musicLike["error"] == "" {
		t.Fatal("invalid type should return an error")
	}
	// Overlapping/duplicate libraries are rejected.
	e.json("POST", "/api/libraries", map[string]any{"name": "Dup", "type": "movies", "path": filepath.Join(e.media, "movies", "The Matrix (1999)")}, http.StatusConflict)
	e.json("POST", "/api/libraries", map[string]any{"name": "Fuera", "type": "movies", "path": filepath.Dir(e.media)}, http.StatusForbidden)

	// Movies library items + metadata parsing.
	items := e.json("GET", fmt.Sprintf("/api/libraries/%d/items?sort=title", num(moviesLib["id"])), nil, 200)
	if num(items["total"]) != 2 {
		t.Fatalf("movie total = %v", items["total"])
	}
	matrix := findMedia(arr(items["items"]), "The Matrix")
	dune := findMedia(arr(items["items"]), "Dune Part Two")
	if matrix == nil || dune == nil {
		t.Fatalf("unexpected movies: %+v", items["items"])
	}
	if num(matrix["year"]) != 1999 || matrix["kind"] != "movie" || num(dune["year"]) != 2024 {
		t.Fatalf("parsed movie metadata wrong: matrix=%+v dune=%+v", matrix, dune)
	}
	if matrix["stream_url"] != fmt.Sprintf("/api/media/%d/stream", num(matrix["id"])) {
		t.Fatalf("stream_url = %v", matrix["stream_url"])
	}
	matrixID := num(matrix["id"])
	duneID := num(dune["id"])

	// Cached artwork: local poster is resized to JPEG and supports ETag/304; no-art falls back to SVG.
	resp, body := e.request("GET", fmt.Sprintf("/api/artwork/media/%d/poster", matrixID), nil, nil)
	if resp.StatusCode != 200 || resp.Header.Get("Content-Type") != "image/jpeg" || len(body) == 0 {
		t.Fatalf("matrix poster: status=%d ct=%s len=%d", resp.StatusCode, resp.Header.Get("Content-Type"), len(body))
	}
	etag := resp.Header.Get("ETag")
	if etag == "" {
		t.Fatal("missing ETag on cached artwork")
	}
	notMod, _ := e.request("GET", fmt.Sprintf("/api/artwork/media/%d/poster", matrixID), nil, map[string]string{"If-None-Match": etag})
	if notMod.StatusCode != http.StatusNotModified {
		t.Fatalf("conditional artwork = %d, want 304", notMod.StatusCode)
	}
	resp, body = e.request("GET", fmt.Sprintf("/api/artwork/media/%d/poster", duneID), nil, nil)
	if resp.StatusCode != 200 || !strings.HasPrefix(resp.Header.Get("Content-Type"), "image/svg+xml") || !bytes.Contains(body, []byte("Dune Part Two")) {
		t.Fatalf("dune placeholder: status=%d ct=%s body=%s", resp.StatusCode, resp.Header.Get("Content-Type"), body[:min(len(body), 120)])
	}

	// Series aggregation, season/episode ordering and shared folder artwork.
	series := e.json("GET", "/api/series/breaking-bad-2008", nil, 200)["series"].(map[string]any)
	if series["title"] != "Breaking Bad" || num(series["year"]) != 2008 || num(series["episode_count"]) != 2 {
		t.Fatalf("series detail: %+v", series)
	}
	seasons := arr(series["seasons"])
	if len(seasons) != 1 || num(obj(seasons[0])["number"]) != 1 {
		t.Fatalf("seasons: %+v", seasons)
	}
	eps := arr(obj(seasons[0])["episodes"])
	if len(eps) != 2 || num(obj(eps[0])["episode"]) != 1 || obj(eps[0])["title"] != "Pilot" || obj(eps[1])["title"] != "Cats in the Bag" {
		t.Fatalf("episodes: %+v", eps)
	}
	resp, _ = e.request("GET", "/api/series/breaking-bad-2008/artwork/poster", nil, nil)
	if resp.StatusCode != 200 || resp.Header.Get("Content-Type") != "image/jpeg" {
		t.Fatalf("series poster: status=%d ct=%s", resp.StatusCode, resp.Header.Get("Content-Type"))
	}
	seriesBrowse := e.json("GET", fmt.Sprintf("/api/libraries/%d/items?sort=title", num(seriesLib["id"])), nil, 200)
	seriesItems := arr(seriesBrowse["items"])
	if len(seriesItems) != 1 || obj(seriesItems[0])["key"] != "breaking-bad-2008" || obj(seriesItems[0])["title"] != "Breaking Bad" {
		t.Fatalf("series listing: %+v", seriesItems)
	}
	otherBrowse := e.json("GET", fmt.Sprintf("/api/libraries/%d/items", num(otherLib["id"])), nil, 200)
	otherItems := arr(otherBrowse["items"])
	if len(otherItems) != 1 || obj(otherItems[0])["title"] != "Concierto" || obj(otherItems[0])["kind"] != "other" {
		t.Fatalf("other listing: %+v", otherItems)
	}

	// Streaming with Range requests (Direct Play path).
	streamPath := fmt.Sprintf("/api/media/%d/stream", matrixID)
	resp, body = e.request("GET", streamPath, nil, map[string]string{"Range": "bytes=0-9"})
	if resp.StatusCode != http.StatusPartialContent {
		t.Fatalf("range status = %d, want 206", resp.StatusCode)
	}
	if string(body) != "MATRIXMATR" {
		t.Fatalf("range body = %q", body)
	}
	if cr := resp.Header.Get("Content-Range"); !strings.HasPrefix(cr, "bytes 0-9/") {
		t.Fatalf("Content-Range = %q", cr)
	}
	if resp.Header.Get("Accept-Ranges") != "bytes" {
		t.Fatalf("Accept-Ranges = %q", resp.Header.Get("Accept-Ranges"))
	}
	resp, body = e.request("GET", streamPath, nil, map[string]string{"Range": "bytes=999999999-"})
	if resp.StatusCode != http.StatusRequestedRangeNotSatisfiable {
		t.Fatalf("unsatisfiable range = %d, want 416", resp.StatusCode)
	}
	resp, body = e.request("GET", streamPath, nil, nil)
	if resp.StatusCode != 200 || len(body) != 4200 {
		t.Fatalf("full stream = %d, len=%d", resp.StatusCode, len(body))
	}
	resp, body = e.request("HEAD", streamPath, nil, nil)
	if resp.StatusCode != 200 || len(body) != 0 || resp.Header.Get("Content-Length") == "" {
		t.Fatalf("HEAD stream: status=%d body=%d headers=%v", resp.StatusCode, len(body), resp.Header)
	}

	// Home layout: default order, empty sections omitted.
	home := e.json("GET", "/api/home?profile_id=1", nil, 200)
	homeSections := arr(home["sections"])
	wantOrder := []string{"featured", "recently-added", "libraries", "movies", "series"}
	if len(homeSections) != len(wantOrder) {
		t.Fatalf("home sections = %d, want %d: %+v", len(homeSections), len(wantOrder), homeSections)
	}
	for i, id := range wantOrder {
		if obj(homeSections[i])["id"] != id {
			t.Fatalf("section[%d] = %v, want %s", i, obj(homeSections[i])["id"], id)
		}
	}
	featured := obj(homeSections[0])
	if featured["layout"] != "hero" || len(arr(featured["items"])) != 1 {
		t.Fatalf("featured: %+v", featured)
	}

	// Progress: continue watching, completion, removal.
	e.json("PUT", "/api/progress", map[string]any{"profile_id": 1, "media_id": matrixID, "position_sec": 120, "duration_sec": 600, "played": false}, 200)
	home = e.json("GET", "/api/home?profile_id=1", nil, 200)
	cw := findSection(arr(home["sections"]), "continue-watching")
	if cw == nil || len(arr(cw["items"])) != 1 || num(obj(arr(cw["items"])[0])["id"]) != matrixID {
		t.Fatalf("continue-watching missing: %+v", home["sections"])
	}
	if p := obj(obj(arr(cw["items"])[0])["progress"]); p == nil || num(p["position_sec"]) != 120 {
		t.Fatalf("progress not attached: %+v", arr(cw["items"])[0])
	}
	done := e.json("PUT", "/api/progress", map[string]any{"profile_id": 1, "media_id": matrixID, "position_sec": 590, "duration_sec": 600, "played": false}, 200)
	if obj(done["progress"])["played"] != true {
		t.Fatalf(">=95%% should mark played: %+v", done)
	}
	home = e.json("GET", "/api/home?profile_id=1", nil, 200)
	if findSection(arr(home["sections"]), "continue-watching") != nil {
		t.Fatal("finished item should not appear in continue-watching")
	}
	e.json("DELETE", fmt.Sprintf("/api/progress?profile_id=1&media_id=%d", matrixID), nil, http.StatusNoContent)
	noProg := e.json("GET", fmt.Sprintf("/api/progress?profile_id=1&media_id=%d", matrixID), nil, 200)
	if noProg["progress"] != nil {
		t.Fatalf("progress should be null: %+v", noProg)
	}

	// Profiles + independent preferences/home layout.
	created := e.json("POST", "/api/profiles", map[string]any{"name": "Ana", "avatar_color": "#34d399"}, http.StatusCreated)
	ana := obj(created["profile"])
	anaID := num(ana["id"])
	prefs := map[string]any{
		"theme": map[string]any{"primary": "#ff0066"},
		"home": map[string]any{"sections": []map[string]any{
			{"id": "series", "enabled": true, "layout": "grid"},
			{"id": "recently-added", "enabled": true, "layout": "carousel"},
			{"id": "featured", "enabled": false, "layout": "hero"},
			{"id": "continue-watching", "enabled": false, "layout": "carousel"},
			{"id": "libraries", "enabled": false, "layout": "grid"},
			{"id": "collections", "enabled": false, "layout": "carousel"},
			{"id": "movies", "enabled": false, "layout": "carousel"},
		}},
	}
	patched := e.json("PATCH", fmt.Sprintf("/api/profiles/%d", anaID), map[string]any{"preferences": prefs}, 200)
	if obj(patched["profile"])["name"] != "Ana" {
		t.Fatalf("patch profile: %+v", patched)
	}
	anaHome := e.json("GET", fmt.Sprintf("/api/home?profile_id=%d", anaID), nil, 200)
	anaSections := arr(anaHome["sections"])
	if len(anaSections) != 2 || obj(anaSections[0])["id"] != "series" || obj(anaSections[0])["layout"] != "grid" || obj(anaSections[1])["id"] != "recently-added" {
		t.Fatalf("Ana home should be personalized: %+v", anaSections)
	}
	// Principal keeps defaults (independent preferences).
	if len(arr(e.json("GET", "/api/home?profile_id=1", nil, 200)["sections"])) != len(wantOrder) {
		t.Fatal("Principal preferences were affected by Ana")
	}
	e.json("PATCH", fmt.Sprintf("/api/profiles/%d", anaID), map[string]any{"preferences": []any{1, 2}}, http.StatusBadRequest)

	// Collections CRUD + membership + home section.
	col := obj(e.json("POST", "/api/collections", map[string]any{"name": "Favoritas", "description": "Mis imprescindibles"}, http.StatusCreated)["collection"])
	colID := num(col["id"])
	e.json("POST", fmt.Sprintf("/api/collections/%d/items", colID), map[string]any{"media_id": matrixID}, http.StatusNoContent)
	e.json("POST", fmt.Sprintf("/api/collections/%d/items", colID), map[string]any{"media_id": matrixID}, http.StatusNoContent) // idempotent
	colDetail := obj(e.json("GET", fmt.Sprintf("/api/collections/%d", colID), nil, 200)["collection"])
	if num(colDetail["item_count"]) != 1 || len(arr(colDetail["items"])) != 1 {
		t.Fatalf("collection detail: %+v", colDetail)
	}
	colsForMedia := arr(e.json("GET", fmt.Sprintf("/api/collections?media_id=%d", matrixID), nil, 200)["collections"])
	if len(colsForMedia) != 1 || obj(colsForMedia[0])["contains_media"] != true {
		t.Fatalf("contains_media: %+v", colsForMedia)
	}
	home = e.json("GET", "/api/home?profile_id=1", nil, 200)
	colSection := findSection(arr(home["sections"]), "collections")
	if colSection == nil || len(arr(colSection["items"])) != 1 || obj(arr(colSection["items"])[0])["name"] != "Favoritas" {
		t.Fatalf("collections home section: %+v", home["sections"])
	}
	e.json("DELETE", fmt.Sprintf("/api/collections/%d/items/%d", colID, matrixID), nil, http.StatusNoContent)
	e.json("DELETE", fmt.Sprintf("/api/collections/%d", colID), nil, http.StatusNoContent)
	e.json("GET", fmt.Sprintf("/api/collections/%d", colID), nil, http.StatusNotFound)

	// Global search.
	search := e.json("GET", "/api/search?q=matrix", nil, 200)
	if len(arr(search["media"])) != 1 || obj(arr(search["media"])[0])["title"] != "The Matrix" {
		t.Fatalf("search media: %+v", search)
	}
	search = e.json("GET", "/api/search?q=breaking", nil, 200)
	if len(arr(search["series"])) != 1 || obj(arr(search["series"])[0])["key"] != "breaking-bad-2008" {
		t.Fatalf("search series: %+v", search)
	}

	// Edit library: rename only does not rescan; changing path resets + rescans.
	moviesID := num(moviesLib["id"])
	renamed := e.json("PATCH", fmt.Sprintf("/api/libraries/%d", moviesID), map[string]any{"name": "Cine"}, 200)
	if renamed["job"] != nil || obj(renamed["library"])["name"] != "Cine" || num(obj(renamed["library"])["item_count"]) != 2 {
		t.Fatalf("rename: %+v", renamed)
	}
	moved := e.json("PATCH", fmt.Sprintf("/api/libraries/%d", moviesID), map[string]any{"path": filepath.Join(e.media, "moved")}, 200)
	e.waitJob(obj(moved["job"]))
	movedLib := obj(e.json("GET", fmt.Sprintf("/api/libraries/%d", moviesID), nil, 200)["library"])
	if num(movedLib["item_count"]) != 1 {
		t.Fatalf("moved library: %+v", movedLib)
	}
	movedItems := arr(e.json("GET", fmt.Sprintf("/api/libraries/%d/items", moviesID), nil, 200)["items"])
	if len(movedItems) != 1 || obj(movedItems[0])["title"] != "Moved Movie" || obj(movedItems[0])["kind"] != "movie" {
		t.Fatalf("moved items: %+v", movedItems)
	}
	// Old artwork/rows are gone with the path change.
	e.json("GET", fmt.Sprintf("/api/media/%d", matrixID), nil, http.StatusNotFound)

	// Manual scan-all + per-library scan accept and complete.
	all := e.json("POST", "/api/libraries/scan-all", nil, http.StatusAccepted)
	scanJobs := arr(all["jobs"])
	if len(scanJobs) != 3 {
		t.Fatalf("scan-all jobs = %d, want 3", len(scanJobs))
	}
	for _, j := range scanJobs {
		e.waitJob(obj(j))
	}
	single := e.json("POST", fmt.Sprintf("/api/libraries/%d/scan", moviesID), nil, http.StatusAccepted)
	doneJob := e.waitJob(obj(single["job"]))
	if stats := obj(doneJob["stats"]); num(stats["found"]) != 1 || num(stats["added"]) != 0 || num(stats["unchanged"]) != 1 {
		t.Fatalf("incremental rescan stats: %+v", stats)
	}

	// Delete libraries + profile safety.
	e.json("DELETE", fmt.Sprintf("/api/libraries/%d", moviesID), nil, http.StatusNoContent)
	e.json("GET", fmt.Sprintf("/api/libraries/%d", moviesID), nil, http.StatusNotFound)
	e.json("DELETE", fmt.Sprintf("/api/libraries/%d", num(seriesLib["id"])), nil, http.StatusNoContent)
	e.json("DELETE", fmt.Sprintf("/api/libraries/%d", num(otherLib["id"])), nil, http.StatusNoContent)
	e.json("DELETE", fmt.Sprintf("/api/profiles/%d", anaID), nil, http.StatusNoContent)
	e.json("DELETE", "/api/profiles/1", nil, http.StatusConflict)
	// Home is empty now (no libraries/media) instead of failing.
	if sections := arr(e.json("GET", "/api/home?profile_id=1", nil, 200)["sections"]); len(sections) != 0 {
		t.Fatalf("empty home sections: %+v", sections)
	}
}

func TestStaticSPAAndSystemInfo(t *testing.T) {
	base := t.TempDir()
	media := filepath.Join(base, "media")
	if err := os.MkdirAll(media, 0o755); err != nil {
		t.Fatal(err)
	}
	roots, _ := fsguard.New([]fsguard.Root{{Path: media, Label: "Medios"}})
	st, err := store.Open(filepath.Join(base, "matflix.db"))
	if err != nil {
		t.Fatal(err)
	}
	appCtx, cancel := context.WithCancel(context.Background())
	mgr := jobs.NewManager(appCtx, st, scanner.New(st, "", 1))
	t.Cleanup(func() { cancel(); mgr.Wait(); _ = st.Close() })
	static := fstest.MapFS{
		"index.html":    {Data: []byte("<html>matflix-spa</html>")},
		"assets/app.js": {Data: []byte("console.log('ok')")},
		"favicon.svg":   {Data: []byte("<svg/>")},
	}
	cfg := config.Config{DataDir: base, MediaRoots: []config.MediaRoot{{Path: media}}, FFmpegPath: "", FFprobePath: "", ScanInterval: 0}
	h := api.New(api.Options{Config: cfg, Store: st, Roots: roots, Jobs: mgr, Static: static, Version: "9.9.9-test"}).Handler()
	srv := httptest.NewServer(h)
	defer srv.Close()

	get := func(path string) (*http.Response, string) {
		resp, err := srv.Client().Get(srv.URL + path)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		b, _ := io.ReadAll(resp.Body)
		return resp, string(b)
	}
	resp, body := get("/library/3")
	if resp.StatusCode != 200 || body != "<html>matflix-spa</html>" || resp.Header.Get("Cache-Control") != "no-cache" {
		t.Fatalf("SPA fallback: status=%d cache=%q body=%q", resp.StatusCode, resp.Header.Get("Cache-Control"), body)
	}
	resp, body = get("/assets/app.js")
	if resp.StatusCode != 200 || body != "console.log('ok')" || !strings.Contains(resp.Header.Get("Cache-Control"), "immutable") {
		t.Fatalf("hashed asset: status=%d cache=%q body=%q", resp.StatusCode, resp.Header.Get("Cache-Control"), body)
	}
	resp, _ = get("/assets/missing.js")
	if resp.StatusCode != 404 {
		t.Fatalf("missing asset = %d, want 404", resp.StatusCode)
	}
	resp, _ = get("/api/unknown")
	if resp.StatusCode != 404 || !strings.HasPrefix(resp.Header.Get("Content-Type"), "application/json") {
		t.Fatalf("unknown API = %d ct=%s", resp.StatusCode, resp.Header.Get("Content-Type"))
	}
	sysResp, sysBody := get("/api/system/info")
	if sysResp.StatusCode != 200 || !strings.Contains(sysBody, `"version":"9.9.9-test"`) || !strings.Contains(sysBody, `"transcoding":false`) {
		t.Fatalf("system info: %d %s", sysResp.StatusCode, sysBody)
	}
	_, browseBody := get("/api/fs/browse")
	if !strings.Contains(browseBody, `"is_root":true`) {
		t.Fatalf("default browse should open the first existing root: %s", browseBody)
	}
}
