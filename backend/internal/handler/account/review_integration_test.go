//go:build integration

package account_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	accountmodel "github.com/ACMYuechen/TouchVideo/backend/internal/model/account"
	model "github.com/ACMYuechen/TouchVideo/backend/internal/model/video"
	"github.com/ACMYuechen/TouchVideo/backend/internal/types"
)

func TestVideoModeration(t *testing.T) {
	f := setup(t, nil)
	// Only the isolated Compose project authorizes this account.
	admin := accountmodel.Users{ID: 900000001, Email: "ops@example.org", EmailVerifiedAt: time.Now()}
	if err := f.DB.Create(&admin).Error; err != nil {
		t.Fatal(err)
	}
	moderator := f.author(admin.Email, "")
	author := f.author("review-owner@example.org", "demo-lake")
	same := f.author("review-peer@example.org", "demo-lake")
	other := f.author("review-other@example.org", "demo-bay")
	none := f.author("review-none@example.org", "")
	const queue = "admin/videos?status=pending_review"
	f.request("GET", queue, "", nil, 401, "UNAUTHENTICATED")
	f.request("GET", queue, author, nil, 403, "ADMIN_REQUIRED")
	f.request("GET", "admin/videos?status=private", moderator, nil, 400, "INVALID_ARGUMENT")
	list := func(path string) []types.ReviewItem {
		raw := f.request("GET", path, moderator, nil, 200, "OK")
		var page types.ReviewList
		if json.Unmarshal(raw, &page) != nil || page.Items == nil {
			t.Fatal("invalid review list")
		}
		return page.Items
	}
	const size = 1 << 20
	file := sample(t, size)
	sum := digest(io.NewSectionReader(file, 0, size))
	upload := func(key string) types.Upload {
		u := f.task(author, key, size, sum, 200, "OK")
		f.upload("PUT", "/"+u.ID+"/content", author, io.NewSectionReader(file, 0, size), 200, "OK")
		return f.waitPrivate(author, u.ID)
	}
	first := upload("review-publish")
	id := first.VideoID
	action := "admin/videos/" + id + "/review"
	approve := body{"action": "approve"}
	f.request("POST", action, same, approve, 403, "ADMIN_REQUIRED")
	f.request("POST", action, moderator, approve, 404, "VIDEO_NOT_FOUND")
	f.resource("GET", id+"/cover", moderator, "", 404)
	f.resource("POST", id+"/submit", same, "", 404)
	if len(list(queue)) != 0 {
		t.Fatal("private video listed")
	}
	// An upload alone is insufficient for submission.
	if err := f.DB.Model(&model.Videos{}).Where("id = ?", id).Update("status", model.ProcessingFailed).Error; err != nil {
		t.Fatal(err)
	}
	f.request("POST", "videos/"+id+"/submit", author, nil, 409, "VIDEO_STATE_CHANGED")
	// Simulate an old schema row and a repeat upgrade after submission.
	if err := f.DB.Model(&model.Videos{}).Where("id = ?", id).Update("status", model.PendingReview).Error; err != nil {
		t.Fatal(err)
	}
	reviews := model.NewReviewsModel(f.DB)
	if err := reviews.CreateTable(); err != nil {
		t.Fatal(err)
	}
	if got := f.upload("GET", "/"+first.ID, author, nil, 200, "OK"); got.VideoStatus != model.Private {
		t.Fatal("legacy video exposed")
	}
	school := func(key string) {
		if err := f.DB.Model(&model.Videos{}).Where("id = ?", id).Update("school_id", key).Error; err != nil {
			t.Fatal(err)
		}
	}
	school("demo-bay")
	f.request("POST", "videos/"+id+"/submit", author, nil, 400, "SCHOOL_UNAVAILABLE")
	school("retired")
	f.request("POST", "videos/"+id+"/submit", author, nil, 400, "SCHOOL_UNAVAILABLE")
	school("demo-lake")
	for range 2 {
		f.resource("POST", id+"/submit", author, "", 200)
	}
	school("retired")
	f.request("POST", action, moderator, approve, 400, "SCHOOL_UNAVAILABLE")
	school("demo-lake")
	if err := reviews.CreateTable(); err != nil {
		t.Fatal(err)
	}
	if rows := list(queue); len(rows) != 1 || rows[0].ID != id || rows[0].SchoolName == "" || rows[0].SubmittedAt == 0 {
		t.Fatal("submission missing")
	}
	if len(list(queue+"&before="+id)) != 0 {
		t.Fatal("cursor includes previous item")
	}
	f.resource("GET", id+"/playback", moderator, "bytes=1-10", 206)
	f.resource("GET", id+"/playback", same, "", 404)
	f.request("POST", action, moderator, body{"action": "reject", "reason": " "}, 400, "INVALID_ARGUMENT")
	f.request("POST", action, moderator, approve, 200, "OK")
	// Simulate school reassignment. Publication stays with the original school.
	reassign := func(email, key string) {
		t.Helper()
		res := f.DB.Model(&accountmodel.Users{}).Where("email = ?", email).Update("school_id", key)
		if res.Error != nil || res.RowsAffected != 1 {
			t.Fatal("could not change fixture school")
		}
	}
	reassign("review-owner@example.org", "demo-bay")
	f.resource("GET", id+"/cover", author, "", 200)
	f.resource("GET", id+"/cover", same, "", 200)
	f.resource("GET", id+"/playback", same, "bytes=10-19", 206)
	f.resource("HEAD", id+"/playback", same, "", 200)
	for _, user := range []string{other, none} {
		f.resource("GET", id+"/cover", user, "", 404)
		f.resource("GET", id+"/playback", user, "bytes=10-19", 404)
	}
	reassign("review-owner@example.org", "demo-lake")
	// An old school ID shared by the viewer and the video must still be enabled.
	reassign("review-peer@example.org", "retired")
	school("retired")
	f.resource("GET", id+"/playback", same, "bytes=10-19", 404)
	reassign("review-peer@example.org", "demo-lake")
	school("demo-lake")
	f.resource("GET", id+"/playback", "", "", 401)
	f.request("POST", action, moderator, body{"action": "take_down", "reason": strings.Repeat("字", 201)}, 400, "INVALID_ARGUMENT")
	f.request("POST", action, moderator, body{"action": "take_down", "reason": "已撤回"}, 200, "OK")
	f.request("POST", action, moderator, approve, 409, "VIDEO_STATE_CHANGED")
	f.resource("POST", id+"/submit", author, "", 200)
	for _, user := range []string{author, moderator, same} {
		f.resource("GET", id+"/cover", user, "", 404)
		f.resource("GET", id+"/playback", user, "bytes=10-19", 404)
		f.resource("HEAD", id+"/playback", user, "", 404)
	}
	if got := f.upload("GET", "/"+first.ID, author, nil, 200, "OK"); got.VideoStatus != model.TakenDown || got.ReviewReason != "已撤回" || got.Status != model.Completed {
		t.Fatal("lost takedown result")
	}
	var history []model.VideoReview
	if err := f.DB.Where("video_id = ?", id).Order("id").Find(&history).Error; err != nil || len(history) != 3 || history[0].ActorID == admin.ID || history[1].ActorID != admin.ID || history[2].Reason != "已撤回" {
		t.Fatal("audit trail incorrect")
	}

	second := upload("review-reject")
	f.resource("POST", second.VideoID+"/submit", author, "", 200)
	// A failed audit insert rolls back the status change.
	secondID, _ := strconv.ParseUint(second.VideoID, 10, 64)
	duplicate := model.VideoReview{VideoID: secondID, FromStatus: model.PendingReview, ToStatus: model.ReviewRejected, ActorID: admin.ID}
	if err := f.DB.Create(&duplicate).Error; err != nil {
		t.Fatal(err)
	}
	f.request("POST", "admin/videos/"+second.VideoID+"/review", moderator, body{"action": "reject", "reason": "退回"}, 503, "DEPENDENCY_UNAVAILABLE")
	if got := f.upload("GET", "/"+second.ID, author, nil, 200, "OK"); got.VideoStatus != model.PendingReview || got.ReviewReason != "" {
		t.Fatal("incomplete rollback")
	}
	if err := f.DB.Delete(&duplicate).Error; err != nil {
		t.Fatal(err)
	}
	f.request("POST", "admin/videos/"+second.VideoID+"/review", moderator, body{"action": "reject", "reason": "描述不符"}, 200, "OK")
	f.resource("GET", second.VideoID+"/cover", author, "", 200)
	f.resource("GET", second.VideoID+"/playback", moderator, "", 404)
	if got := f.upload("GET", "/"+second.ID, author, nil, 200, "OK"); got.VideoStatus != model.ReviewRejected || got.ReviewReason != "描述不符" || got.ProcessingRetryable {
		t.Fatal("rejection is not a processing failure")
	}

	third := upload("review-race")
	f.resource("POST", third.VideoID+"/submit", author, "", 200)
	raceReview(t, moderator, third.VideoID)
	var count int64
	if err := f.DB.Model(&model.VideoReview{}).Where("video_id = ?", third.VideoID).Count(&count).Error; err != nil || count != 2 {
		t.Fatal("duplicate review")
	}

	// A late worker cannot restore the video after takedown.
	m := model.NewVideosModel(f.DB)
	vid, _ := strconv.ParseUint(id, 10, 64)
	v, err := m.FindOne(t.Context(), vid)
	if err != nil || v == nil {
		t.Fatal("missing video")
	}
	if err = m.Finish(t.Context(), v, ""); !errors.Is(err, model.ErrStale) {
		t.Fatal("late worker restored video")
	}
}

func raceReview(t *testing.T, token, id string) {
	t.Helper()
	start := make(chan struct{})
	statuses := make(chan int, 2)
	for _, payload := range []body{{"action": "approve"}, {"action": "reject", "reason": "画面模糊"}} {
		data, _ := json.Marshal(payload)
		req, err := http.NewRequestWithContext(t.Context(), "POST", os.Getenv("TOUCHVIDEO_API_URL")+"/api/v1/admin/videos/"+id+"/review", bytes.NewReader(data))
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("Content-Type", "application/json")
		go func() {
			<-start
			res, err := http.DefaultClient.Do(req)
			if err != nil {
				statuses <- 0
				return
			}
			res.Body.Close()
			statuses <- res.StatusCode
		}()
	}
	close(start)
	x, y := <-statuses, <-statuses
	if !((x == 200 && y == 409) || (y == 200 && x == 409)) {
		t.Fatalf("concurrent decisions: %d and %d", x, y)
	}
}
