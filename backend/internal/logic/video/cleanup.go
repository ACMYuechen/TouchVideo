package video

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"time"

	"github.com/zeromicro/go-zero/core/logx"
)

var uploadName = regexp.MustCompile(`^([1-9][0-9]*)-([A-Z2-7]{26})\.(part|mp4)$`)

func (l *CommonLogic) Start() (func(), error) {
	for _, tool := range []string{"ffprobe", "ffmpeg"} {
		if _, err := exec.LookPath(tool); err != nil {
			return nil, err
		}
	}
	if err := os.MkdirAll(filepath.Join(l.dir, "processed"), 0700); err != nil {
		return nil, err
	}
	ctx, cancel := context.WithCancel(context.Background())
	if err := l.maintain(ctx, true); err != nil {
		cancel()
		return nil, err
	}
	workerDone := make(chan struct{})
	go func() { defer close(workerDone); l.worker(ctx) }()
	done := make(chan struct{})
	go func() {
		defer close(done)
		tick := time.NewTicker(5 * time.Minute)
		defer tick.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-tick.C:
				if err := l.maintain(ctx, false); err != nil {
					logx.Error("upload cleanup failed")
				}
			}
		}
	}()
	return func() { cancel(); <-done; <-workerDone }, nil
}

func (l *CommonLogic) sweep(ctx context.Context, startup bool) error {
	now := time.Now().UTC()
	stale := now.Add(-12 * time.Minute)
	// Local Compose runs a single API process. No live writers survive its restart.
	if startup {
		stale = now
	}
	if err := l.uploads.Expire(ctx, stale, now.Add(-24*time.Hour)); err != nil {
		return err
	}
	files, err := os.ReadDir(l.dir)
	if err != nil {
		return err
	}
	for _, f := range files {
		parts := uploadName.FindStringSubmatch(f.Name())
		if parts == nil || !f.Type().IsRegular() {
			continue
		}
		id, err := strconv.ParseUint(parts[1], 10, 64)
		if err != nil {
			continue
		}
		keep, err := l.uploads.Referenced(ctx, id, parts[2])
		if err != nil {
			return err
		}
		if !keep {
			if err = os.Remove(filepath.Join(l.dir, f.Name())); err != nil && !errors.Is(err, os.ErrNotExist) {
				return err
			}
		}
	}
	return nil
}

func (l *CommonLogic) maintain(ctx context.Context, startup bool) error {
	if err := l.sweep(ctx, startup); err != nil {
		return err
	}
	return l.sweepProcessed(ctx, startup)
}
