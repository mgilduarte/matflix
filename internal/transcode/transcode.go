// Package transcode provides video transcoding with hardware acceleration support.
// Currently supports VAAPI (Intel/AMD) and rockchip-vcodec (ARM Mali).
// Direct Play is always prioritized when no transcoding is needed.
package transcode

import (
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"strings"
)

// HWAccel represents hardware acceleration backend.
type HWAccel string

const (
	HWNone      HWAccel = "none"
	HWVAAPI     HWAccel = "vaapi"
	HWRockchip  HWAccel = "rockchip-vcodec"
	HWDummy     HWAccel = "dummy" // para testing sin HW real
)

// Service handles transcoding operations.
type Service struct {
	ffmpegPath string
	hwAccel    HWAccel
	vaapiDev   string
	detected   HWAccel
}

// New creates a transcode service. HW detection happens on first use.
func New(ffmpegPath, vaapiDevice string) *Service {
	return &Service{
		ffmpegPath: ffmpegPath,
		vaapiDev:   vaapiDevice,
		hwAccel:    HWNone,
	}
}

// DetectHardware probes for hardware acceleration support.
func (s *Service) DetectHardware() HWAccel {
	if s.detected != "" {
		return s.detected
	}
	// Primero, detección manual basada en variable de entorno
	if env := os.Getenv("MATFLIX_HWACCEL"); env != "" {
		switch hw := HWAccel(strings.ToLower(env)); hw {
		case HWVAAPI:
			if s.checkVAAPI() {
				s.detected = HWVAAPI
				return s.detected
			}
		case HWRockchip:
			if s.checkRockchip() {
				s.detected = HWRockchip
				return s.detected
			}
		}
	}
	// Auto-detección automática
	if s.checkVAAPI() {
		s.detected = HWVAAPI
	} else if s.checkRockchip() {
		s.detected = HWRockchip
	} else {
		s.detected = HWNone
	}
	slog.Info("Hardware acceleration detected", "hw", string(s.detected))
	return s.detected
}

func (s *Service) checkVAAPI() bool {
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		return false
	}
	if _, err := os.Stat(s.vaapiDev); os.IsNotExist(err) {
		return false
	}
	// Verificar que ffmpeg tiene soporte VAAPI
	out, err := exec.Command("ffmpeg", "-hwaccels").Output()
	if err != nil {
		return false
	}
	return strings.Contains(string(out), "vaapi")
}

func (s *Service) checkRockchip() bool {
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		return false
	}
	// Verificar que el dispositivo de vídeo Rockchip existe
	if _, err := os.Stat("/dev/video0"); err == nil {
		return true
	}
	// También puede ser el renderD128 en Rockchip
	if _, err := os.Stat("/dev/dri/renderD128"); err == nil {
		return true
	}
	return false
}

// TranscoderStatus representa el estado del transcoder.
type TranscoderStatus struct {
	Available    bool       `json:"available"`
	HWAccel      HWAccel    `json:"hw_accel"`
	HWDevice     string     `json:"hw_device,omitempty"`
	Encoder      string     `json:"encoder,omitempty"`
	Profile      string     `json:"profile,omitempty"`
}

// GetStatus returns the current hardware transcoding status.
func (s *Service) GetStatus() TranscoderStatus {
	hw := s.DetectHardware()
	status := TranscoderStatus{
		Available: hw != HWNone,
		HWAccel:   hw,
		HWDevice:  s.vaapiDev,
	}
	switch hw {
	case HWVAAPI:
		status.Encoder = "h264_vaapi"
		status.Profile = "high"
	case HWRockchip:
		status.Encoder = "h264_v4l2m2m"
		status.Profile = "main"
	}
	return status
}

// TranscodeJob represents a transcoding request.
type TranscodeJob struct {
	Input      string
	Output     string
	Format     string // "h264", "h265", etc.
	Quality    string // "360p", "480p", "720p", "1080p"
	AudioCodec string // "aac", "mp3", etc.
	Hardware   bool
}

// BuildCommand creates the ffmpeg command line for transcoding.
func (j *TranscodeJob) BuildCommand() ([]string, error) {
	args := []string{"-y"}

	// Input options
	args = append(args, "-i", j.Input)
	args = append(args, "-c:a", "copy") // Copy audio (soporte común)

	// Hardware acceleration
	if j.Hardware {
		switch detectHW() {
		case HWVAAPI:
			args = append(args, "-hwaccel", "vaapi", "-hwaccel_device", "/dev/dri/renderD128")
		case HWRockchip:
			args = append(args, "-hwaccel", "v4l2m2m", "-thread_queue_size", "512")
		}
	}

	// Resolution based on quality
	width, height := resolutionForQuality(j.Quality)
	if width > 0 && height > 0 {
		args = append(args, "-vf", fmt.Sprintf("scale=%d:%d", width, height))
	}

	// Video codec
	switch j.Format {
	case "h264":
		if j.Hardware {
			switch detectHW() {
			case HWVAAPI:
				args = append(args, "-c:v", "h264_vaapi")
				args = append(args, "-qp", "28") // Calidad equitativa
			case HWRockchip:
				args = append(args, "-c:v", "h264_v4l2m2m")
				args = append(args, "-b:v", "4M")
			default:
				args = append(args, "-c:v", "libx264", "-preset", "fast", "-crf", "23")
			}
		} else {
			args = append(args, "-c:v", "libx264", "-preset", "fast", "-crf", "23")
		}
	case "h265":
		args = append(args, "-c:v", "libx265", "-preset", "fast", "-crf", "28")
	default:
		args = append(args, "-c:v", "libx264", "-preset", "fast", "-crf", "23")
	}

	// Output
	args = append(args, "-movflags", "+faststart")
	args = append(args, j.Output)

	return args, nil
}

// DetectHW global helper para compatibility.
var detectHW = func() HWAccel {
	// Placeholder que será reemplazado por Service.DetectHardware()
	return HWNone
}

func resolutionForQuality(q string) (int, int) {
	switch q {
	case "240p":
		return 426, 240
	case "360p":
		return 640, 360
	case "480p":
		return 854, 480
	case "720p":
		return 1280, 720
	case "1080p":
		return 1920, 1080
	default:
		return 0, 0
	}
}

// CanDirectPlay checks if the file can be served natively.
// Returns true if the file format and codecs are widely supported.
func CanDirectPlay(container, videoCodec, audioCodec string) bool {
	switch strings.ToLower(container) {
	case "mp4", "m4v":
		// MP4 con audio AAC o MP3 es universal
		ac := strings.ToLower(audioCodec)
		return ac == "aac" || ac == "mp3" || ac == "" || ac == "ac-3" || ac == "ec-3"
	case "mkv":
		// MKV con H.264/H.265 y AAC es mayormente compatible
		vc := strings.ToLower(videoCodec)
		ac := strings.ToLower(audioCodec)
		return (vc == "h264" || vc == "hevc" || vc == "h265") && (ac == "aac" || ac == "mp3")
	default:
		// Otros contenedores requieren transcodificación
		return false
	}
}