//go:build integration

package account_test

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	videologic "github.com/ACMYuechen/TouchVideo/backend/internal/logic/video"
	accountmodel "github.com/ACMYuechen/TouchVideo/backend/internal/model/account"
	videomodel "github.com/ACMYuechen/TouchVideo/backend/internal/model/video"
	"github.com/ACMYuechen/TouchVideo/backend/internal/types"

	"gorm.io/gorm"
)

func (f *fixture) upload(method, path, token string, reader io.Reader, status int, code string) types.Upload {
	f.Helper()
	req, err := http.NewRequestWithContext(f.Context(), method, os.Getenv("TOUCHVIDEO_API_URL")+"/api/v1/uploads"+path, reader)
	if err != nil {
		f.Fatal(err)
	}
	req.Header.Set("Authorization", "Bearer "+token)
	media := "application/json"
	if method == "PUT" {
		media = "video/mp4"
	}
	req.Header.Set("Content-Type", media)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		f.Fatal(err)
	}
	defer resp.Body.Close()
	if code == "" && resp.StatusCode == status {
		return types.Upload{}
	}
	var out types.UploadResponse
	if json.NewDecoder(resp.Body).Decode(&out) != nil || resp.StatusCode != status || out.Code != code || out.RequestID == "" {
		f.Fatalf("%s %s got %d %s, want %d %s", method, path, resp.StatusCode, out.Code, status, code)
	}
	return out.Data
}

func (f *fixture) task(token, key string, size int64, digest string, status int, code string) types.Upload {
	f.Helper()
	meta := types.CreateUploadRequest{ClientUploadID: key, SizeBytes: size, SHA256: digest, Description: "青湖", SchoolID: "demo-lake"}
	data, _ := json.Marshal(meta)
	return f.upload("POST", "", token, bytes.NewReader(data), status, code)
}

func sample(t *testing.T, size int64) *os.File {
	t.Helper()
	path := t.TempDir() + "/sample.mp4"
	err := exec.Command("ffmpeg", "-v", "error", "-f", "lavfi", "-i", "color=blue:s=320x180:r=10:d=60", "-c:v", "libx264", "-threads", "1", path).Run()
	if err != nil {
		t.Fatal(err)
	}
	file, err := os.OpenFile(path, os.O_RDWR, 0600)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { file.Close() })
	// Use an MP4 free-space box to hit the exact boundary without buffering the payload.
	n, err := file.Seek(0, io.SeekEnd)
	if err != nil || n+8 > size {
		t.Fatal("invalid fixture length")
	}
	header := []byte("0000free")
	binary.BigEndian.PutUint32(header, uint32(size-n))
	if _, err = file.Write(header); err != nil {
		t.Fatal(err)
	}
	if err = file.Truncate(size); err != nil {
		t.Fatal(err)
	}
	return file
}

func digest(r io.Reader) string {
	h := sha256.New()
	_, _ = io.Copy(h, r)
	return fmt.Sprintf("%x", h.Sum(nil))
}

func (f *fixture) author(email, school string) string {
	token := f.login("code", email, f.send(email, "login", "")).Token
	if school != "" {
		f.request("PUT", "users/me/school", token, body{"school_id": school}, 200, "OK")
	}
	return token
}

type limitedUpload struct {
	io.Reader
	sent  int64
	start time.Time
}

func (r *limitedUpload) Read(p []byte) (int, error) {
	n, err := r.Reader.Read(p)
	r.sent += int64(n)
	time.Sleep(time.Until(r.start.Add(time.Duration(r.sent) * time.Second / 250000)))
	return n, err
}

func TestSlowUpload(t *testing.T) {
	if os.Getenv("TOUCHVIDEO_SLOW_UPLOAD") != "1" {
		t.Skip("opt-in 2 Mbit/s upload")
	}
	f := setup(t, nil)
	token := f.author("slow@example.org", "demo-lake")
	const size = 100 << 20
	file := sample(t, size)
	sum := digest(io.NewSectionReader(file, 0, size))
	u := f.task(token, "slow", size, sum, 200, "OK")
	r := &limitedUpload{Reader: io.NewSectionReader(file, 0, size), start: time.Now()}
	done := f.upload("PUT", "/"+u.ID+"/content", token, r, 200, "OK")
	t.Logf("elapsed=%s sent=%d", time.Since(r.start), r.sent)
	if done.Status != "completed" || done.VideoID == "" {
		t.Fatal("not committed")
	}
}

func TestVideoUpload(t *testing.T) {
	f := setup(t, nil)
	a := f.author("video-a@example.org", "demo-lake")
	b := f.author("video-b@example.org", "demo-lake")
	c := f.author("video-c@example.org", "")
	const size = 1 << 20
	file := sample(t, size)
	stream := func() io.Reader { return io.NewSectionReader(file, 0, size) }
	sum := digest(stream())
	f.task(c, "unselected", size, sum, 400, "SCHOOL_UNAVAILABLE")
	f.request("PUT", "users/me/school", c, body{"school_id": "demo-bay"}, 200, "OK")
	f.task(c, "other", size, sum, 400, "SCHOOL_UNAVAILABLE")
	f.task(a, "large", (100<<20)+1, sum, 413, "VIDEO_TOO_LARGE")
	u := f.task(a, "first", size, sum, 200, "OK")
	if u.Status != "pending" || !u.Retryable || f.task(a, "first", size, sum, 200, "OK").ID != u.ID {
		t.Fatal("create not idempotent")
	}
	f.task(a, "first", size+1, sum, 409, "UPLOAD_CONFLICT")
	path := "/" + u.ID
	for _, token := range []string{b, c} {
		f.upload("GET", path, token, nil, 404, "UPLOAD_NOT_FOUND")
		f.upload("PUT", path+"/content", token, bytes.NewReader([]byte("test")), 404, "UPLOAD_NOT_FOUND")
		f.upload("GET", path+"/content", token, nil, 405, "")
		if len(f.uploads(token, "")) != 0 {
			t.Fatal("cross-account list")
		}
	}
	f.upload("GET", path, "", nil, 401, "UNAUTHENTICATED")
	f.upload("PUT", path+"/content", a, io.LimitReader(stream(), size-1), 400, "UPLOAD_INTERRUPTED")
	f.upload("PUT", path+"/content", a, bytes.NewReader(make([]byte, size)), 422, "CONTENT_MISMATCH")
	if retry := f.upload("GET", path, a, nil, 200, "OK"); retry.Status != "failed" || !retry.Retryable {
		t.Fatal("should be retryable")
	}

	model := videomodel.NewUploadsModel(f.DB)
	var row videomodel.Uploads
	if err := f.DB.First(&row, "id = ?", u.ID).Error; err != nil {
		t.Fatal(err)
	}
	if ok, err := model.Claim(t.Context(), &row, "TEST"); !ok || err != nil {
		t.Fatal("claim")
	}
	if active := f.upload("PUT", path+"/content", a, nil, 200, "OK"); active.Status != "uploading" {
		t.Fatal("duplicate put")
	}
	spoof := []byte("not a video")
	bad := f.task(a, "bad", int64(len(spoof)), digest(bytes.NewReader(spoof)), 200, "OK")
	f.upload("PUT", "/"+bad.ID+"/content", a, bytes.NewReader(spoof), 429, "UPLOAD_BUSY")
	if err := model.Fail(t.Context(), &row, "UPLOAD_INTERRUPTED", true); err != nil {
		t.Fatal(err)
	}
	f.upload("PUT", "/"+bad.ID+"/content", a, bytes.NewReader(spoof), 422, "INVALID_VIDEO")
	if state := f.upload("GET", "/"+bad.ID, a, nil, 200, "OK"); state.Retryable || state.Status != "rejected" {
		t.Fatal("spoof accepted")
	}
	if err := model.Verify(t.Context(), &row); !errors.Is(err, videomodel.ErrStale) {
		t.Fatal("stale attempt changed state")
	}

	// Only this fixture's GORM connection fails. The live API remains available for recovery.
	renamed := false
	err := f.DB.Callback().Create().Before("gorm:create").Register("test:fail_video", func(tx *gorm.DB) {
		if v, ok := tx.Statement.Dest.(*videomodel.Videos); ok {
			_, err := os.Stat(filepath.Join(f.Config.UploadDir, v.StorageKey))
			renamed = err == nil
			tx.AddError(errors.New("simulated database outage"))
		}
	})
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequestWithContext(t.Context(), "PUT", "/uploads"+path+"/content", stream())
	req.Header.Set("Authorization", "Bearer "+a)
	f.Session(func(w http.ResponseWriter, r *http.Request) {
		_, err := videologic.NewUploadContentLogic(r.Context(), f.Video).UploadContent(&types.UploadRequest{ID: row.ID}, r.Body, a)
		if !renamed || err == nil {
			t.Fatal("expected failure after rename")
		}
	})(httptest.NewRecorder(), req)
	matches, err := filepath.Glob(filepath.Join(f.Config.UploadDir, u.ID+"-*"))
	if err != nil || len(matches) != 0 {
		t.Fatalf("orphan after rollback: %d", len(matches))
	}
	if retry := f.upload("GET", path, a, nil, 200, "OK"); retry.ErrorCode != "DEPENDENCY_UNAVAILABLE" || !retry.Retryable {
		t.Fatal("database failure misclassified as a client disconnect")
	}
	done := f.upload("PUT", path+"/content", a, stream(), 200, "OK")
	if done.Status != "completed" || done.VideoID == "" || done.Retryable {
		t.Fatal("missing committed video")
	}
	if f.upload("PUT", path+"/content", a, nil, 200, "OK").VideoID != done.VideoID ||
		f.task(a, "first", size, sum, 200, "OK").VideoID != done.VideoID {
		t.Fatal("retry created another video")
	}
	if last := f.uploads(a, bad.ID); len(last) != 1 || last[0].VideoID != done.VideoID {
		t.Fatal("bad pagination")
	}
	f.checkPreview(done, a, b, c)
	var videos []videomodel.Videos
	if err = f.DB.Where("upload_id = ?", u.ID).Find(&videos).Error; err != nil || len(videos) != 1 || videos[0].Status != videomodel.PendingReview || videos[0].DurationMS != 60000 {
		t.Fatal("unexpected stored video")
	}
	key := videos[0].StorageKey
	keep, err := model.Referenced(t.Context(), row.ID, strings.TrimSuffix(strings.TrimPrefix(key, u.ID+"-"), ".mp4"))
	if err != nil || !keep {
		t.Fatal("cleanup would delete a completed video")
	}
}

func (f *fixture) uploads(token, before string) []types.Upload {
	f.Helper()
	req, err := http.NewRequestWithContext(f.Context(), "GET", os.Getenv("TOUCHVIDEO_API_URL")+"/api/v1/uploads"+cursorQuery(before), nil)
	if err != nil {
		f.Fatal(err)
	}
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		f.Fatal(err)
	}
	defer resp.Body.Close()
	var data types.UploadListResponse
	if json.NewDecoder(resp.Body).Decode(&data) != nil || data.Code != "OK" || data.Data.Items == nil {
		f.Fatalf("invalid upload list %d %s", resp.StatusCode, data.Code)
	}
	return data.Data.Items
}

func cursorQuery(before string) string {
	if before == "" {
		return ""
	}
	return "?before=" + before
}

func TestUploadRechecksOwner(t *testing.T) {
	f := setup(t, nil)
	const email = "upload-check@example.org"
	token := f.author(email, "demo-lake")
	const size = 1 << 20
	file := sample(t, size)
	sum := digest(io.NewSectionReader(file, 0, size))
	// Run through the session middleware, then change the account before the final check.
	for _, logout := range []bool{false, true} {
		u := f.task(token, fmt.Sprintf("session-%t", logout), size, sum, 200, "OK")
		req := httptest.NewRequestWithContext(t.Context(), "PUT", "/", io.NewSectionReader(file, 0, size))
		req.Header.Set("Authorization", "Bearer "+token)
		f.Session(func(w http.ResponseWriter, r *http.Request) {
			want := accountmodel.ErrSchoolUnavailable
			if logout {
				f.request("POST", "auth/logout", token, nil, 200, "OK")
				want = accountmodel.ErrSession
			} else {
				if err := f.DB.Exec("UPDATE users SET school_id = 'demo-bay' WHERE email = ?", email).Error; err != nil {
					t.Fatal(err)
				}
			}
			id, _ := strconv.ParseUint(u.ID, 10, 64)
			_, err := videologic.NewUploadContentLogic(r.Context(), f.Video).UploadContent(&types.UploadRequest{ID: id}, r.Body, token)
			if !errors.Is(err, want) {
				t.Fatalf("account changed: %v", err)
			}
		})(httptest.NewRecorder(), req)
		if err := f.DB.Exec("UPDATE users SET school_id = 'demo-lake' WHERE email = ?", email).Error; err != nil {
			t.Fatal(err)
		}
		var count int64
		if err := f.DB.Model(&videomodel.Videos{}).Where("upload_id = ?", u.ID).Count(&count).Error; err != nil || count != 0 {
			t.Fatal("unexpected video")
		}
	}
}

func TestChunkedUploadLimit(t *testing.T) {
	f := setup(t, nil)
	token := f.author("upload-size@example.org", "demo-lake")
	const size = 100 << 20
	u := f.task(token, "large", size, strings.Repeat("a", 64), 200, "OK")
	file := sample(t, size+1)
	f.upload("PUT", "/"+u.ID+"/content", token, io.NewSectionReader(file, 0, size+1), 413, "VIDEO_TOO_LARGE")
	if info := f.upload("GET", "/"+u.ID, token, nil, 200, "OK"); info.Status != "rejected" || info.VideoID != "" {
		t.Fatal("oversize body accepted")
	}
}
