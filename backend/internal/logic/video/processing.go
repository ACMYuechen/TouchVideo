package video

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"image/jpeg"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"syscall"
	"time"

	model "github.com/ACMYuechen/TouchVideo/backend/internal/model/video"
	"github.com/zeromicro/go-zero/core/logx"
)

const (
	processLimit  = 5 * time.Minute
	playbackName  = "preview.mp4"
	coverName     = "cover.jpg"
	missingSource = "SOURCE_MISSING"
)

var generationName = regexp.MustCompile(`^([1-9][0-9]*)-([A-Z2-7]{26})$`)

func (l *CommonLogic) source(v *model.Videos) (string, bool) {
	parts := uploadName.FindStringSubmatch(v.StorageKey)
	if parts == nil || parts[3] != "mp4" || parts[1] != strconv.FormatUint(v.UploadID, 10) {
		return "", false
	}
	path := filepath.Join(l.dir, v.StorageKey)
	info, err := os.Lstat(path)
	return path, err == nil && info.Mode().IsRegular() && info.Size() > 0
}

func (l *CommonLogic) generation(v *model.Videos) string {
	return filepath.Join(l.dir, "processed", fmt.Sprintf("%d-%s", v.ID, v.ProcessKey))
}

// One worker per local API. Polling MySQL also picks up pre-migration uploads
// and commits that succeeded just before the server stopped.
func (l *CommonLogic) worker(ctx context.Context) {
	timer := time.NewTimer(0)
	defer timer.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-timer.C:
		}
		v, err := l.videos.ClaimNext(ctx, rand.Text())
		if err != nil || v == nil {
			if err != nil && ctx.Err() == nil {
				logx.Error("cannot claim video processing job")
			}
			timer.Reset(2 * time.Second)
			continue
		}
		l.process(ctx, v, processLimit)
		timer.Reset(0)
	}
}

func (l *CommonLogic) process(ctx context.Context, v *model.Videos, limit time.Duration) {
	start := time.Now()
	dir := l.generation(v)
	work, cancel := context.WithTimeout(ctx, limit)
	code := l.render(work, v, dir)
	if errors.Is(work.Err(), context.DeadlineExceeded) {
		code = "PROCESSING_TIMEOUT"
	}
	cancel()
	if ctx.Err() != nil {
		// The next startup recovers the uncommitted generation.
		return
	}
	err := l.videos.Finish(ctx, v, code)
	if err != nil {
		// A commit may have succeeded. Let the sweeper check the DB before deleting.
		if !errors.Is(err, model.ErrStale) {
			logx.Errorf("video=%d could not confirm processing state", v.ID)
		}
		return
	}
	if code != "" {
		if err := os.RemoveAll(dir); err != nil {
			logx.Errorf("video=%d failed to clean processing files", v.ID)
		}
	}
	logx.Infof("video=%d processing elapsed=%s code=%s", v.ID, time.Since(start), code)
}

func (l *CommonLogic) render(ctx context.Context, v *model.Videos, dir string) string {
	source, ok := l.source(v)
	if !ok {
		return missingSource
	}
	var stat syscall.Statfs_t
	if syscall.Statfs(l.dir, &stat) != nil || stat.Bavail*uint64(stat.Bsize) < 96<<20 || os.Mkdir(dir, 0700) != nil {
		return "STORAGE_UNAVAILABLE"
	}
	// Only the DB transition to pending_review exposes this attempt's files.
	out := filepath.Join(dir, playbackName)
	args := append([]string{"-nostdin", "-xerror", "-filter_threads", "1"}, mediaInput(source)...)
	args = append(args, "-map", "0:v:0", "-map", "0:a:0?", "-map_metadata", "-1", "-map_chapters", "-1",
		"-vf", "scale=w='min(iw,1280)':h='min(ih,1280)':force_original_aspect_ratio=decrease:force_divisible_by=2",
		"-c:v", "libx264", "-threads", "2", "-preset", "veryfast", "-pix_fmt", "yuv420p", "-crf", "23",
		"-maxrate", "6M", "-bufsize", "12M", "-c:a", "aac", "-ac", "2", "-b:a", "128k", "-t", "60", "-movflags", "+faststart", out)
	if err := mediaCommand(ctx, "ffmpeg", args...).Run(); err != nil {
		return "TRANSCODE_FAILED"
	}
	ms, err := checkMedia(ctx, out)
	if err != nil {
		return "TRANSCODE_FAILED"
	}
	at := int64(1000)
	if ms <= 1000 {
		at = ms / 2
	}
	// A very short or low-frame-rate clip may have no frame beyond the seek position.
	cover := filepath.Join(dir, coverName)
	if !extractCover(ctx, out, cover, at) && !extractCover(ctx, out, cover, 0) {
		return "COVER_FAILED"
	}
	return ""
}

func extractCover(ctx context.Context, video, path string, at int64) bool {
	args := append([]string{"-nostdin", "-y", "-filter_threads", "1"}, mediaInput(video)...)
	args = append(args, "-ss", fmt.Sprintf("%.3f", float64(at)/1000), "-map", "0:v:0", "-frames:v", "1",
		"-vf", "scale=w='min(iw,480)':h='min(ih,480)':force_original_aspect_ratio=decrease:force_divisible_by=2",
		"-threads", "1", "-q:v", "3", "-update", "1", path)
	if mediaCommand(ctx, "ffmpeg", args...).Run() != nil {
		return false
	}
	f, err := os.Open(path)
	if err != nil {
		return false
	}
	defer f.Close()
	_, err = jpeg.Decode(f)
	return err == nil
}

func (l *CommonLogic) sweepProcessed(ctx context.Context, startup bool) error {
	// Compose runs one API. At startup no jobs from the previous process are alive.
	before := time.Now().UTC().Add(-processLimit - time.Minute)
	if startup {
		before = time.Now().UTC().Add(time.Second)
	}
	if err := l.videos.Recover(ctx, before); err != nil {
		return err
	}
	root := filepath.Join(l.dir, "processed")
	entries, err := os.ReadDir(root)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		parts := generationName.FindStringSubmatch(entry.Name())
		if parts == nil || !entry.IsDir() {
			continue
		}
		id, err := strconv.ParseUint(parts[1], 10, 64)
		if err != nil {
			continue
		}
		keep, err := l.videos.InUse(ctx, id, parts[2])
		if err != nil {
			return err
		}
		if !keep {
			if err = os.RemoveAll(filepath.Join(root, entry.Name())); err != nil {
				return err
			}
		}
	}
	return nil
}
