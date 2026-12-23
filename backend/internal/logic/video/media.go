package video

import (
	"context"
	"encoding/json"
	"errors"
	"math"
	"os/exec"
	"strconv"
	"strings"
	"time"

	accountmodel "github.com/ACMYuechen/TouchVideo/backend/internal/model/account"
)

type probe struct {
	Format struct {
		Duration string
		Tags     struct {
			Brand string `json:"major_brand"`
		}
	}
	Streams []struct {
		Type          string `json:"codec_type"`
		Codec         string `json:"codec_name"`
		Width, Height int
		Duration      string
	}
}

func duration(s string) float64 {
	d, err := strconv.ParseFloat(s, 64)
	if err != nil || !(d > 0 && d <= 60) {
		return 0
	}
	return d
}

func validateProbe(data []byte) (int64, error) {
	var p probe
	if json.Unmarshal(data, &p) != nil {
		return 0, errMedia
	}
	switch strings.ToLower(p.Format.Tags.Brand) {
	case "isom", "mp41", "mp42", "avc1", "m4v ", "iso2", "iso3", "iso4", "iso5", "iso6", "iso7", "iso8", "iso9":
	default:
		return 0, errMedia
	}
	seconds := duration(p.Format.Duration)
	if seconds == 0 {
		return 0, errMedia
	}
	video, audio := false, false
	for _, s := range p.Streams {
		if s.Duration != "" && duration(s.Duration) == 0 {
			return 0, errMedia
		}
		switch {
		case s.Type == "video" && s.Codec == "h264" && !video && s.Width > 0 && s.Height > 0 && int64(s.Width)*int64(s.Height) <= 4096*2160:
			video = true
		case s.Type == "audio" && s.Codec == "aac" && !audio:
			audio = true
		default:
			return 0, errMedia
		}
	}
	if !video {
		return 0, errMedia
	}
	return int64(math.Ceil(seconds * 1000)), nil
}

func (l *CommonLogic) inspect(ctx context.Context, path string) (int64, error) {
	ctx, cancel := context.WithTimeout(ctx, time.Minute)
	defer cancel()
	select {
	case l.decoding <- struct{}{}:
		defer func() { <-l.decoding }()
	case <-ctx.Done():
		return 0, errTimeout
	}
	return checkMedia(ctx, path)
}

func mediaInput(path string) []string {
	// Pin the demuxer and disable external references. Never pass user filenames or URLs.
	return []string{"-v", "error", "-protocol_whitelist", "file", "-f", "mov", "-enable_drefs", "0", "-max_streams", "4", "-max_pixels", "8847360", "-threads", "1", "-i", path}
}

func checkMedia(ctx context.Context, path string) (int64, error) {
	args := mediaInput(path)
	data, err := mediaCommand(ctx, "ffprobe", append(args, "-show_entries", "format=duration:format_tags=major_brand:stream=codec_type,codec_name,width,height,duration", "-of", "json")...).Output()
	if err != nil {
		return 0, mediaError(ctx, err)
	}
	ms, err := validateProbe(data)
	if err != nil {
		return 0, err
	}
	args = append([]string{"-nostdin", "-xerror", "-abort_on", "empty_output_stream"}, args...)
	args = append(args, "-map", "0:v:0", "-map", "0:a?", "-f", "null", "-")
	if err = mediaCommand(ctx, "ffmpeg", args...).Run(); err != nil {
		return 0, mediaError(ctx, err)
	}
	return ms, nil
}

func mediaError(ctx context.Context, err error) error {
	if ctx.Err() != nil {
		return errTimeout
	}
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		return errMedia
	}
	return accountmodel.ErrDependency
}

// Child processes only need the input file, never API, mail or database credentials.
func mediaCommand(ctx context.Context, name string, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Env = []string{"LANG=C"}
	return cmd
}
