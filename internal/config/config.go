// Package config loads Matflix runtime configuration from environment variables.
package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// DefaultAddr is the default HTTP listen address inside the container.
const DefaultAddr = ":8080"

// MediaRoot is a directory exposed to the web folder browser.
type MediaRoot struct {
	Path  string `json:"path"`
	Label string `json:"label"`
}

// Config holds all runtime settings. Everything has a sensible default so the
// container can start with an almost empty environment.
type Config struct {
	Addr         string
	DataDir      string
	DBPath       string
	MediaRoots   []MediaRoot
	ScanInterval time.Duration
	ScanOnStart  bool
	FFprobePath  string
	FFmpegPath   string
	VAAPIDevice  string
	Workers      int
	TMDBAPIKey   string
	TMDBLang     string
	HWAccel      string // rockchip-vcodec, vaapi, o vacío
}

// Load reads the environment. Invalid values return an explanatory error
// instead of silently falling back, which makes NAS misconfigurations obvious.
func Load() (Config, error) {
	cfg := Config{
		Addr:         envOr("MATFLIX_ADDR", DefaultAddr),
		DataDir:      envOr("MATFLIX_DATA_DIR", "./data"),
		FFprobePath:  envOr("MATFLIX_FFPROBE", "ffprobe"),
		FFmpegPath:   envOr("MATFLIX_FFMPEG", "ffmpeg"),
		VAAPIDevice:  envOr("MATFLIX_VAAPI_DEVICE", "/dev/dri/renderD128"),
		ScanInterval: 6 * time.Hour,
		ScanOnStart:  true,
		Workers:      0,
		TMDBAPIKey:   envOr("TMDB_API_KEY", ""),
		TMDBLang:     envOr("TMDB_LANG", "es-ES,en-US"),
	}

	absData, err := filepath.Abs(cfg.DataDir)
	if err != nil {
		return cfg, fmt.Errorf("resolver MATFLIX_DATA_DIR: %w", err)
	}
	cfg.DataDir = absData
	cfg.DBPath = filepath.Join(absData, "matflix.db")

	rootsRaw := envOr("MATFLIX_MEDIA_ROOTS", "/media")
	roots, err := ParseMediaRoots(rootsRaw)
	if err != nil {
		return cfg, err
	}
	if len(roots) == 0 {
		return cfg, fmt.Errorf("MATFLIX_MEDIA_ROOTS no contiene ninguna carpeta válida")
	}
	cfg.MediaRoots = roots

	if raw := strings.TrimSpace(os.Getenv("MATFLIX_SCAN_INTERVAL")); raw != "" && raw != "0" && !strings.EqualFold(raw, "off") {
		d, err := time.ParseDuration(raw)
		if err != nil || d < 0 {
			return cfg, fmt.Errorf("MATFLIX_SCAN_INTERVAL inválido %q (usa duraciones como 6h, 30m o 0)", raw)
		}
		cfg.ScanInterval = d
	} else if raw == "0" || strings.EqualFold(raw, "off") {
		cfg.ScanInterval = 0
	}

	if raw := strings.TrimSpace(os.Getenv("MATFLIX_SCAN_ON_START")); raw != "" {
		v, err := strconv.ParseBool(raw)
		if err != nil {
			return cfg, fmt.Errorf("MATFLIX_SCAN_ON_START inválido %q", raw)
		}
		cfg.ScanOnStart = v
	}

	if raw := strings.TrimSpace(os.Getenv("MATFLIX_WORKERS")); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 1 || n > 16 {
			return cfg, fmt.Errorf("MATFLIX_WORKERS debe ser un entero entre 1 y 16")
		}
		cfg.Workers = n
	}

	return cfg, nil
}

// ParseMediaRoots accepts "Path" or "Label=Path" entries separated by commas.
// Commas inside paths are not supported (rare on NAS shares).
func ParseMediaRoots(raw string) ([]MediaRoot, error) {
	var roots []MediaRoot
	seen := make(map[string]struct{})
	for _, part := range strings.Split(raw, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		label := ""
		path := part
		if i := strings.Index(part, "="); i > 0 {
			label = strings.TrimSpace(part[:i])
			path = strings.TrimSpace(part[i+1:])
		}
		if path == "" {
			return nil, fmt.Errorf("ruta de medios vacía en MATFLIX_MEDIA_ROOTS")
		}
		abs, err := filepath.Abs(path)
		if err != nil {
			return nil, fmt.Errorf("resolver ruta de medios %q: %w", path, err)
		}
		abs = filepath.Clean(abs)
		if _, ok := seen[abs]; ok {
			continue
		}
		seen[abs] = struct{}{}
		if label == "" {
			if abs == string(filepath.Separator) || filepath.Base(abs) == "media" || filepath.Base(abs) == "Media" {
				label = "Medios"
			} else {
				label = filepath.Base(abs)
			}
		}
		roots = append(roots, MediaRoot{Path: abs, Label: label})
	}
	return roots, nil
}

func envOr(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}
