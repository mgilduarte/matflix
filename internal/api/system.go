package api

import (
	"context"
	"net/http"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"time"
)

func toolInfo(ctx context.Context, binary, versionArg string) map[string]any {
	out := map[string]any{"requested": binary, "available": false}
	if strings.TrimSpace(binary) == "" {
		return out
	}
	path, err := exec.LookPath(binary)
	if err != nil {
		return out
	}
	out["available"] = true
	out["path"] = path
	cctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	raw, err := exec.CommandContext(cctx, path, versionArg).Output()
	if err == nil {
		for _, line := range strings.Split(string(raw), "\n") {
			if line = strings.TrimSpace(line); line != "" {
				out["version"] = line
				break
			}
		}
	}
	return out
}

func (s *Server) handleSystemInfo(w http.ResponseWriter, r *http.Request) {
	vaapiAvailable := false
	if info, err := os.Stat(s.cfg.VAAPIDevice); err == nil && !info.IsDir() {
		vaapiAvailable = true
	}
	tmdbAvailable := s.cfg.TMDBAPIKey != ""

	// Hardware status (placeholder – will be populated when transcoder is implemented)
	hwStatus := map[string]any{
		"vaapi_device":      s.cfg.VAAPIDevice,
		"vaapi_detected":    vaapiAvailable,
		"used_by_transcoder": false,
	}
	if s.cfg.HWAccel != "" {
		hwStatus["hw_accel"] = s.cfg.HWAccel
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"version":               s.version,
		"go_version":            runtime.Version(),
		"os":                    runtime.GOOS,
		"arch":                  runtime.GOARCH,
		"num_cpu":               runtime.NumCPU(),
		"started_at":            s.started.UTC().Format(time.RFC3339),
		"uptime_sec":            int64(time.Since(s.started).Seconds()),
		"data_dir":              s.cfg.DataDir,
		"media_roots":           s.roots.RootInfos(),
		"ffmpeg":                toolInfo(r.Context(), s.cfg.FFmpegPath, "-version"),
		"ffprobe":               toolInfo(r.Context(), s.cfg.FFprobePath, "-version"),
		"direct_play":           true,
		"transcoding":           false, // TODO: activate when transcoder is fully implemented
		"scan_interval_seconds": int64(s.cfg.ScanInterval.Seconds()),
		"scan_on_start":         s.cfg.ScanOnStart,
		"tmdb": map[string]any{
			"available": tmdbAvailable,
			"lang":      s.cfg.TMDBLang,
		},
		"hwaccel": hwStatus,
	})
}
