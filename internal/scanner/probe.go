package scanner

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

// probeResult is the small subset of ffprobe output Matflix needs.
type probeResult struct {
	DurationSec float64
	Width       int
	Height      int
	VideoCodec  string
	AudioCodec  string
}

// ffprobeData is the JSON structure emitted by ffprobe.
type ffprobeData struct {
	Format struct {
		Duration string `json:"duration"`
	} `json:"format"`
	Streams []struct {
		CodecType string `json:"codec_type"`
		CodecName string `json:"codec_name"`
		Width     int    `json:"width"`
		Height    int    `json:"height"`
	} `json:"streams"`
}

// runFFprobe invokes ffprobe with a per-file timeout. It is only called for
// new or changed files, and the results are cached in SQLite afterward.
func runFFprobe(ctx context.Context, binary, path string) (*probeResult, error) {
	probeCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(probeCtx, binary,
		"-v", "error", "-print_format", "json", "-show_format", "-show_streams", path)
	out, err := cmd.Output()
	if err != nil {
		if probeCtx.Err() != nil {
			return nil, fmt.Errorf("ffprobe: %w", probeCtx.Err())
		}
		return nil, fmt.Errorf("ffprobe: %w", err)
	}
	var data ffprobeData
	if err := json.Unmarshal(out, &data); err != nil {
		return nil, fmt.Errorf("interpretar ffprobe: %w", err)
	}
	res := &probeResult{}
	if d, err := strconv.ParseFloat(strings.TrimSpace(data.Format.Duration), 64); err == nil && d > 0 {
		res.DurationSec = d
	}
	for _, st := range data.Streams {
		switch st.CodecType {
		case "video":
			if res.VideoCodec == "" {
				res.VideoCodec = st.CodecName
				res.Width = st.Width
				res.Height = st.Height
			}
		case "audio":
			if res.AudioCodec == "" {
				res.AudioCodec = st.CodecName
			}
		}
	}
	if res.VideoCodec == "" && res.DurationSec == 0 {
		return nil, errors.New("ffprobe no encontró pistas de vídeo")
	}
	return res, nil
}
