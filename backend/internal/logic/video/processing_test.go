package video

import (
	"bytes"
	"context"
	"crypto/rand"
	"image/jpeg"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	model "github.com/ACMYuechen/TouchVideo/backend/internal/model/video"
)

func TestRender(t *testing.T) {
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		t.Skip("FFmpeg is provided by the API image")
	}
	for _, tc := range []struct {
		name, input, output string
		rotate, audio       bool
		width, height       int
	}{
		{"rotation", "1600x900:r=10:d=2", "h264,720,1280\naac", true, true, 270, 480},
		{"short", "320x180:r=2:d=0.5", "h264,320,180", false, false, 320, 180},
		{"portrait", "360x640:r=10:d=2", "h264,360,640", false, false, 270, 480},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := t.Context()
			l := &CommonLogic{dir: t.TempDir()}
			v := &model.Videos{ID: 1, UploadID: 1, StorageKey: "1-" + rand.Text() + ".mp4", ProcessKey: rand.Text()}
			src := filepath.Join(l.dir, v.StorageKey)
			dir := l.generation(v)
			if err := os.Mkdir(filepath.Dir(dir), 0700); err != nil {
				t.Fatal(err)
			}
			ffmpeg := func(args ...string) {
				t.Helper()
				if output, err := mediaCommand(ctx, "ffmpeg", append([]string{"-v", "error"}, args...)...).CombinedOutput(); err != nil {
					t.Fatalf("%s: %v", output, err)
				}
			}
			args := []string{"-f", "lavfi", "-i", "color=red:s=" + tc.input}
			if tc.audio {
				args = append(args, "-f", "lavfi", "-i", "sine=d=2", "-c:a", "aac")
			}
			args = append(args, "-c:v", "libx264", "-threads", "1")
			if tc.rotate {
				base := filepath.Join(l.dir, "base.mp4")
				ffmpeg(append(args, base)...)
				ffmpeg("-display_rotation:v:0", "90", "-i", base, "-c", "copy", src)
			} else {
				ffmpeg(append(args, src)...)
			}
			original, err := os.ReadFile(src)
			if err != nil {
				t.Fatal(err)
			}
			if code := l.render(ctx, v, dir); code != "" {
				t.Fatal(code)
			}
			if data, err := os.ReadFile(src); err != nil || !bytes.Equal(original, data) {
				t.Fatal("source changed")
			}
			info, err := mediaCommand(ctx, "ffprobe", "-v", "error", "-show_entries", "stream=codec_name,width,height", "-of", "csv=p=0", filepath.Join(dir, playbackName)).Output()
			if err != nil || strings.TrimSpace(string(info)) != tc.output {
				t.Fatalf("unexpected streams: %q %v", info, err)
			}
			cover, err := os.Open(filepath.Join(dir, coverName))
			if err != nil {
				t.Fatal(err)
			}
			defer cover.Close()
			c, err := jpeg.DecodeConfig(cover)
			if err != nil || c.Width != tc.width || c.Height != tc.height {
				t.Fatalf("invalid cover %dx%d %v", c.Width, c.Height, err)
			}
		})
	}
}

type processingResult struct {
	model.VideosModel
	code string
}

func (r *processingResult) Finish(_ context.Context, _ *model.Videos, code string) error {
	r.code = code
	return nil
}

func TestProcessFailure(t *testing.T) {
	result := &processingResult{}
	l := &CommonLogic{dir: t.TempDir(), videos: result}
	v := &model.Videos{ID: 7, UploadID: 3, StorageKey: "3-" + rand.Text() + ".mp4", ProcessKey: rand.Text()}
	l.process(t.Context(), v, processLimit)
	if result.code != missingSource || retryable(&model.Videos{Status: model.ProcessingFailed, ProcessingError: result.code}) {
		t.Fatal("missing original should require a new upload")
	}
	if err := os.WriteFile(filepath.Join(l.dir, v.StorageKey), []byte("invalid"), 0600); err != nil {
		t.Fatal(err)
	}
	l.process(t.Context(), v, processLimit)
	if result.code != "STORAGE_UNAVAILABLE" {
		t.Fatal(result.code)
	}
	if err := os.Mkdir(filepath.Dir(l.generation(v)), 0700); err != nil {
		t.Fatal(err)
	}
	l.process(t.Context(), v, 0)
	if result.code != "PROCESSING_TIMEOUT" {
		t.Fatal(result.code)
	}
	l.process(t.Context(), v, processLimit)
	if result.code != "TRANSCODE_FAILED" {
		t.Fatal(result.code)
	}
	if _, err := os.Stat(l.generation(v)); !os.IsNotExist(err) {
		t.Fatal("leftover processing files")
	}
}
