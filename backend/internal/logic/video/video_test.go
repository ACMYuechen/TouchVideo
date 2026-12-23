package video

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	model "github.com/ACMYuechen/TouchVideo/backend/internal/model/video"
	"github.com/ACMYuechen/TouchVideo/backend/internal/types"
)

func TestMetadata(t *testing.T) {
	r := types.CreateUploadRequest{ClientUploadID: "a-b_2", Description: strings.Repeat("🎬", 100), SizeBytes: MaxBytes, SHA256: strings.Repeat("a", 64)}
	if !validUpload(&r) {
		t.Fatal("valid metadata rejected")
	}
	for _, change := range []func(*types.CreateUploadRequest){
		func(r *types.CreateUploadRequest) { r.ClientUploadID = "../video" },
		func(r *types.CreateUploadRequest) { r.Description += "湖" },
		func(r *types.CreateUploadRequest) { r.SHA256 = strings.Repeat("z", 64) },
		func(r *types.CreateUploadRequest) { r.SizeBytes = 0 },
	} {
		invalid := r
		change(&invalid)
		if validUpload(&invalid) {
			t.Fatal("invalid metadata")
		}
	}
}

func TestStreamLimit(t *testing.T) {
	u := &model.Uploads{SizeBytes: 3, SHA256: fmt.Sprintf("%x", sha256.Sum256([]byte("abc")))}
	for _, tc := range []struct {
		input string
		limit int64
		want  error
	}{
		{"abc", 3, nil}, {"ab", 3, errInterrupted}, {"abcd", 3, errLarge}, {"abcd", 4, errMismatch}, {"bad", 3, errMismatch},
	} {
		body := http.MaxBytesReader(nil, io.NopCloser(strings.NewReader(tc.input)), tc.limit)
		_, err := writeFile(filepath.Join(t.TempDir(), "clip.part"), body, u)
		if err != tc.want {
			t.Fatalf("input %q limit %d: %v", tc.input, tc.limit, err)
		}
	}
	if _, err := writeFile(filepath.Join(t.TempDir(), "missing", "clip"), strings.NewReader("abc"), u); err != errStorage {
		t.Fatal("storage error not reported")
	}
}

func TestMedia(t *testing.T) {
	valid := `{"format":{"duration":"60.000","tags":{"major_brand":"mp42"}},"streams":[{"codec_name":"h264","codec_type":"video","width":1080,"height":1920},{"codec_name":"aac","codec_type":"audio"}]}`
	if d, err := validateProbe([]byte(valid)); err != nil || d != 60000 {
		t.Fatalf("valid media: %v", err)
	}
	for from, to := range map[string]string{"mp42": "qt  ", "60.000": "60.001", "60.00": "0.00", "h264": "hevc", "video": "audio", "aac": "mp3", "1920": "9000"} {
		if _, err := validateProbe([]byte(strings.Replace(valid, from, to, 1))); err != errMedia {
			t.Errorf("accepted %s", to)
		}
	}
	if _, err := validateProbe([]byte(`{"format":{"duration":"1","tags":{"major_brand":"isom"}},"streams":[]}`)); err != errMedia {
		t.Fatal("accepted empty media")
	}
	c := NewCommonLogic(nil, nil, nil, t.TempDir())
	c.decoding <- struct{}{}
	ctx, cancel := context.WithTimeout(t.Context(), time.Millisecond)
	defer cancel()
	if _, err := c.inspect(ctx, "unused"); err != errTimeout {
		t.Fatal("timeout while waiting for decoder")
	}
}

type cleanupStore struct {
	model.UploadsModel
	protected string
	expired   bool
}

func (s *cleanupStore) Expire(context.Context, time.Time, time.Time) error {
	s.expired = true
	return nil
}
func (s *cleanupStore) Referenced(_ context.Context, id uint64, key string) (bool, error) {
	if !s.expired {
		panic("cleaning before invalidating writers")
	}
	return key == s.protected, nil
}

func TestOrphanCleanup(t *testing.T) {
	store := &cleanupStore{protected: rand.Text()}
	dir := t.TempDir()
	for _, name := range []string{"1-" + store.protected + ".mp4", "2-" + rand.Text() + ".part", "3-" + rand.Text() + ".mp4", "unrelated.mp4"} {
		if err := os.WriteFile(filepath.Join(dir, name), nil, 0600); err != nil {
			t.Fatal(err)
		}
	}
	c := NewCommonLogic(store, nil, nil, dir)
	if err := c.sweep(t.Context(), false); err != nil {
		t.Fatal(err)
	}
	files, err := os.ReadDir(dir)
	if err != nil || len(files) != 2 || files[0].Name() != "1-"+store.protected+".mp4" || files[1].Name() != "unrelated.mp4" {
		t.Fatal("incorrect orphan cleanup")
	}
}
