package scanner

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	_ "image/gif"
	"image/jpeg"
	_ "image/png"
	"log/slog"
	"math"
	"os"
	"path/filepath"
	"strings"

	xdraw "golang.org/x/image/draw"
	_ "golang.org/x/image/webp" // register WebP decoder for local fanart

	"github.com/mgilduarte/matflix/internal/store"
)

const maxArtworkFileBytes = 20 << 20 // 20 MiB safety cap for local posters.

var posterNames = []string{
	"poster.jpg", "poster.jpeg", "poster.png", "poster.webp",
	"folder.jpg", "folder.jpeg", "folder.png", "folder.webp",
	"cover.jpg", "cover.jpeg", "cover.png", "cover.webp",
}

var backdropNames = []string{
	"backdrop.jpg", "backdrop.jpeg", "backdrop.png", "backdrop.webp",
	"fanart.jpg", "fanart.jpeg", "fanart.png", "fanart.webp",
	"background.jpg", "background.jpeg", "background.png", "background.webp",
}

// findArtwork looks for a local poster/backdrop next to the video file. For
// episodes it also checks up to three parent folders (show/season layouts),
// never crossing above the library root.
func findArtwork(filePath, kind, libraryPath string, isEpisode bool) (string, bool) {
	dir := filepath.Dir(filePath)
	dirs := []string{dir}
	if isEpisode {
		parent := filepath.Dir(dir)
		for depth := 0; depth < 3 && parent != dir && strictlyInside(libraryPath, parent); depth++ {
			dirs = append(dirs, parent)
			dir = parent
			parent = filepath.Dir(dir)
		}
	}

	base := strings.ToLower(strings.TrimSuffix(filepath.Base(filePath), filepath.Ext(filePath)))
	names := make([]string, 0, 20)
	if kind == "poster" {
		names = append(names, posterNames...)
		for _, ext := range []string{".jpg", ".jpeg", ".png", ".webp"} {
			names = append(names, base+ext, base+"-poster"+ext, base+"_poster"+ext, base+".poster"+ext)
		}
	} else {
		names = append(names, backdropNames...)
		for _, ext := range []string{".jpg", ".jpeg", ".png", ".webp"} {
			names = append(names, base+"-fanart"+ext, base+"-backdrop"+ext, base+"_fanart"+ext, base+"_backdrop"+ext)
		}
	}

	for _, d := range dirs {
		entries, err := os.ReadDir(d)
		if err != nil {
			continue
		}
		byLower := make(map[string]string, len(entries))
		for _, e := range entries {
			if e.IsDir() || !e.Type().IsRegular() {
				continue
			}
			byLower[strings.ToLower(e.Name())] = e.Name()
		}
		for _, candidate := range names {
			if actual, ok := byLower[candidate]; ok {
				return filepath.Join(d, actual), true
			}
		}
	}
	return "", false
}

func strictlyInside(root, p string) bool {
	rel, err := filepath.Rel(root, p)
	if err != nil || filepath.IsAbs(rel) {
		return false
	}
	return rel != "." && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

// compressArtwork decodes a local image and re-encodes a downscaled JPEG. This
// keeps the SQLite cache small (posters <= 500px, backdrops <= 1600px).
func compressArtwork(data []byte, maxWidth int) ([]byte, int, int, error) {
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, 0, 0, fmt.Errorf("decodificar imagen: %w", err)
	}
	b := img.Bounds()
	sw, sh := b.Dx(), b.Dy()
	if sw <= 0 || sh <= 0 {
		return nil, 0, 0, errors.New("imagen vacía")
	}
	if int64(sw)*int64(sh) > 80_000_000 {
		return nil, 0, 0, errors.New("imagen demasiado grande")
	}
	tw := sw
	if tw > maxWidth {
		tw = maxWidth
	}
	th := int(math.Round(float64(sh) * float64(tw) / float64(sw)))
	if th < 1 {
		th = 1
	}
	dst := image.NewRGBA(image.Rect(0, 0, tw, th))
	xdraw.CatmullRom.Scale(dst, dst.Bounds(), img, b, xdraw.Src, nil)
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, dst, &jpeg.Options{Quality: 82}); err != nil {
		return nil, 0, 0, err
	}
	return buf.Bytes(), tw, th, nil
}

// syncArtwork revalidates local artwork for one media file. It only decodes
// the image when the source path/mtime/size has changed, reusing cached rows
// across episodes that share a folder.jpg.
func syncArtwork(ctx context.Context, st *store.Store, mediaID int64, filePath, libraryPath string, isEpisode bool) (updated int, errs int) {
	for _, kind := range []string{"poster", "backdrop"} {
		if ctx.Err() != nil {
			return updated, errs + 1
		}
		changed, err := syncArtworkKind(ctx, st, mediaID, filePath, libraryPath, isEpisode, kind)
		if err != nil {
			slog.Warn("no se pudo procesar carátula local", "media_id", mediaID, "kind", kind, "error", err)
			errs++
			continue
		}
		if changed {
			updated++
		}
	}
	return updated, errs
}

func syncArtworkKind(ctx context.Context, st *store.Store, mediaID int64, filePath, libraryPath string, isEpisode bool, kind string) (bool, error) {
	candidate, ok := findArtwork(filePath, kind, libraryPath, isEpisode)
	if !ok {
		if err := st.UnsetMediaArtwork(ctx, mediaID, kind); err != nil {
			return false, err
		}
		return false, nil
	}
	stInfo, err := os.Stat(candidate)
	if err != nil {
		return false, err
	}
	if stInfo.Size() > maxArtworkFileBytes {
		return false, fmt.Errorf("carátula demasiado grande (%d bytes)", stInfo.Size())
	}
	etag := fmt.Sprintf("%d:%d", stInfo.ModTime().UnixNano(), stInfo.Size())
	cacheKey := "local:" + filepath.ToSlash(candidate)

	existing, err := st.GetArtworkByCacheKey(ctx, cacheKey)
	if err == nil && existing.ETag == etag {
		if err := st.SetMediaArtwork(ctx, mediaID, kind, existing.ID); err != nil {
			return false, err
		}
		return false, nil
	}
	if err != nil && !errors.Is(err, store.ErrNotFound) {
		return false, err
	}

	data, err := os.ReadFile(candidate)
	if err != nil {
		return false, err
	}
	maxWidth := 1600
	if kind == "poster" {
		maxWidth = 500
	}
	jpegData, w, h, err := compressArtwork(data, maxWidth)
	if err != nil {
		return false, err
	}
	id, err := st.UpsertArtwork(ctx, cacheKey, candidate, etag, "image/jpeg", w, h, jpegData)
	if err != nil {
		return false, err
	}
	if err := st.SetMediaArtwork(ctx, mediaID, kind, id); err != nil {
		return false, err
	}
	return true, nil
}
