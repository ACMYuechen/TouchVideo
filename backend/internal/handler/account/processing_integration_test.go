//go:build integration

package account_test

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"image/jpeg"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	videologic "github.com/ACMYuechen/TouchVideo/backend/internal/logic/video"
	model "github.com/ACMYuechen/TouchVideo/backend/internal/model/video"
	"github.com/ACMYuechen/TouchVideo/backend/internal/types"
)

func (f *fixture) resource(method, path, token, byteRange string, status int) (http.Header, []byte) {
	f.Helper()
	r, err := http.NewRequestWithContext(f.Context(), method, os.Getenv("TOUCHVIDEO_API_URL")+"/api/v1/videos/"+path, nil)
	if err != nil {
		f.Fatal(err)
	}
	if token != "" {
		r.Header.Set("Authorization", "Bearer "+token)
	}
	if byteRange != "" {
		r.Header.Set("Range", byteRange)
	}
	res, err := http.DefaultClient.Do(r)
	if err != nil {
		f.Fatal(err)
	}
	defer res.Body.Close()
	data, err := io.ReadAll(res.Body)
	if err != nil || res.StatusCode != status || res.Header.Get("X-Request-ID") == "" {
		f.Fatalf("%s %s: status=%d want=%d err=%v", method, path, res.StatusCode, status, err)
	}
	return res.Header, data
}

func (f *fixture) waitReview(token, id string) types.Upload {
	f.Helper()
	deadline := time.Now().Add(40 * time.Second)
	for time.Now().Before(deadline) {
		item := f.upload("GET", "/"+id, token, nil, 200, "OK")
		if item.Status != model.Completed || item.Retryable {
			f.Fatal("processing changed upload state")
		}
		switch item.VideoStatus {
		case model.PendingReview:
			return item
		case model.PendingProcessing, model.Processing:
			time.Sleep(200 * time.Millisecond)
		default:
			f.Fatalf("video status %q: %s", item.VideoStatus, item.ProcessingError)
		}
	}
	f.Fatal("processing did not finish")
	return types.Upload{}
}

func (f *fixture) checkPreview(done types.Upload, author, same, other string) {
	f.Helper()
	ready := f.waitReview(author, done.ID)
	if ready.VideoID != done.VideoID || ready.ProcessingError != "" || ready.ProcessingRetryable {
		f.Fatal("invalid processing result")
	}
	id := ready.VideoID
	for _, action := range []string{"cover", "playback", "retry"} {
		method := "GET"
		if action == "retry" {
			method = "POST"
		}
		f.resource(method, id+"/"+action, "", "", 401)
		for _, token := range []string{same, other} {
			f.resource(method, id+"/"+action, token, "", 404)
		}
	}
	h, cover := f.resource("GET", id+"/cover", author, "", 200)
	if _, err := jpeg.Decode(bytes.NewReader(cover)); err != nil || h.Get("Content-Type") != "image/jpeg" {
		f.Fatal("invalid cover")
	}
	path := id + "/playback"
	h, full := f.resource("GET", path, author, "", 200)
	if h.Get("Content-Type") != "video/mp4" || h.Get("Accept-Ranges") != "bytes" || !bytes.Contains(full, []byte("ftyp")) || len(full) < 100 {
		f.Fatal("invalid playback")
	}
	n := strconv.Itoa(len(full))
	h, _ = f.resource("HEAD", path, author, "", 200)
	if h.Get("Content-Length") != n {
		f.Fatal("invalid HEAD length")
	}
	h, chunk := f.resource("GET", path, author, "bytes=13-45", 206)
	if h.Get("Content-Range") != "bytes 13-45/"+n || !bytes.Equal(chunk, full[13:46]) {
		f.Fatal("invalid range")
	}
	f.resource("GET", path, author, "bytes="+n+"-", 416)
	f.resource("GET", path, author, "bytes=0-10,20-30", 416)
	f.resource("HEAD", path, same, "", 404)
	f.resource("GET", path, other, "bytes=13-45", 404)
	f.resource("POST", id+"/retry", author, "", 200)
	if f.upload("GET", "/"+ready.ID, author, nil, 200, "OK").VideoStatus != model.PendingReview {
		f.Fatal("success requeued")
	}
}

func TestProcessingRecovery(t *testing.T) {
	f := setup(t, nil)
	token := f.author("processing@example.org", "demo-lake")
	const size = 1 << 20
	file := sample(t, size)
	sum := digest(io.NewSectionReader(file, 0, size))
	u := f.task(token, "test-retry", size, sum, 200, "OK")
	var row model.Uploads
	if err := f.DB.First(&row, "id = ?", u.ID).Error; err != nil {
		t.Fatal(err)
	}
	// Simulate an interrupted worker with an expired lease and no published output.
	key := u.ID + "-" + rand.Text() + ".mp4"
	source := filepath.Join(f.Config.UploadDir, key)
	v := model.Videos{UploadID: row.ID, UserID: row.UserID, SchoolID: row.SchoolID, StorageKey: key, DurationMS: 60000, Status: model.Processing, ProcessKey: rand.Text(), UpdatedAt: time.Now().Add(-time.Hour)}
	if err := f.DB.Create(&v).Error; err != nil {
		t.Fatal(err)
	}
	if err := f.DB.Model(&row).Updates(map[string]any{"video_id": v.ID, "status": model.Completed}).Error; err != nil {
		t.Fatal(err)
	}
	id := strconv.FormatUint(v.ID, 10)
	f.resource("GET", id+"/cover", token, "", 404)
	f.resource("GET", id+"/playback", token, "", 404)
	if err := os.WriteFile(source, []byte("broken"), 0600); err != nil {
		t.Fatal(err)
	}
	videos := model.NewVideosModel(f.DB)
	if err := videos.Recover(t.Context(), time.Now().Add(-6*time.Minute)); err != nil {
		t.Fatal(err)
	}
	if err := videos.Finish(t.Context(), &v, ""); !errors.Is(err, model.ErrStale) {
		t.Fatal("expired worker committed")
	}
	deadline := time.Now().Add(15 * time.Second)
	var failed types.Upload
	for time.Now().Before(deadline) {
		failed = f.upload("GET", "/"+u.ID, token, nil, 200, "OK")
		if failed.VideoStatus == model.ProcessingFailed {
			break
		}
		time.Sleep(200 * time.Millisecond)
	}
	if failed.Status != model.Completed || failed.ProcessingError != "TRANSCODE_FAILED" || !failed.ProcessingRetryable || failed.Retryable {
		t.Fatalf("wrong failure: %+v", failed)
	}
	data, err := os.ReadFile(file.Name())
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(source, data, 0600); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		_, data := f.resource("POST", id+"/retry", token, "", 200)
		var result types.UploadResponse
		if json.Unmarshal(data, &result) != nil || result.Data.ID != u.ID || result.Data.VideoID != id || result.Data.ProcessingError != "" {
			t.Fatal("invalid retry response")
		}
	}
	f.waitReview(token, u.ID)
	if err := videos.Finish(t.Context(), &v, "TRANSCODE_FAILED"); !errors.Is(err, model.ErrStale) {
		t.Fatal("stale failure replaced preview")
	}
	items := f.uploads(token, "")
	if len(items) != 1 || items[0].VideoStatus != model.PendingReview {
		t.Fatal("list out of date")
	}
	matches, err := filepath.Glob(filepath.Join(f.Config.UploadDir, "processed", id+"-*", "*"))
	if err != nil || len(matches) != 2 {
		t.Fatalf("expected only cover and playback, got %d files", len(matches))
	}
}

type cancelOnEOF struct {
	io.Reader
	cancel context.CancelFunc
}

func (r cancelOnEOF) Read(buf []byte) (int, error) {
	n, err := r.Reader.Read(buf)
	if errors.Is(err, io.EOF) {
		r.cancel()
	}
	return n, err
}

func TestDisconnectAfterBody(t *testing.T) {
	f := setup(t, nil)
	token := f.author("disconnect@example.org", "demo-lake")
	const size = 1 << 20
	file := sample(t, size)
	u := f.task(token, "disconnect", size, digest(io.NewSectionReader(file, 0, size)), 200, "OK")
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	req := httptest.NewRequestWithContext(ctx, "PUT", "/", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	f.Session(func(w http.ResponseWriter, r *http.Request) {
		id, _ := strconv.ParseUint(u.ID, 10, 64)
		body := cancelOnEOF{io.NewSectionReader(file, 0, size), cancel}
		_, err := videologic.NewUploadContentLogic(r.Context(), f.Video).UploadContent(&types.UploadRequest{ID: id}, body, token)
		if err == nil {
			t.Fatal("disconnect was ignored")
		}
	})(httptest.NewRecorder(), req)
	info := f.upload("GET", "/"+u.ID, token, nil, 200, "OK")
	if !info.Retryable || info.ErrorCode != "UPLOAD_INTERRUPTED" || info.VideoID != "" {
		t.Fatal("disconnect misclassified")
	}
}
