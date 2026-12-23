package video

import (
	"net/http"
	"strings"
	"time"

	"github.com/ACMYuechen/TouchVideo/backend/internal/model/account"
	"github.com/ACMYuechen/TouchVideo/backend/internal/svc"
	"github.com/ACMYuechen/TouchVideo/backend/internal/types"

	"github.com/zeromicro/go-zero/rest/httpx"
)

func RetryProcessingHandler(s *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.VideoRequest
		if httpx.ParsePath(r, &req) != nil || req.ID == 0 {
			httpx.ErrorCtx(r.Context(), w, account.ErrInvalid)
			return
		}
		out, err := s.Video.RetryProcessing(r.Context(), req.ID)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		httpx.OkJsonCtx(r.Context(), w, out)
	}
}

func VideoCoverHandler(s *svc.ServiceContext) http.HandlerFunc    { return preview(s, true) }
func VideoPlaybackHandler(s *svc.ServiceContext) http.HandlerFunc { return preview(s, false) }

func preview(s *svc.ServiceContext, cover bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.VideoRequest
		if httpx.ParsePath(r, &req) != nil || req.ID == 0 {
			httpx.ErrorCtx(r.Context(), w, account.ErrInvalid)
			return
		}
		file, err := s.Video.OpenPreview(r.Context(), req.ID, cover)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		defer file.Close()
		w.Header().Set("Cache-Control", "private, no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		if cover {
			w.Header().Set("Content-Type", "image/jpeg")
		} else {
			w.Header().Set("Content-Type", "video/mp4")
		}
		// ServeContent streams a single range directly from the opened file.
		if len(r.Header.Values("Range")) > 1 || strings.Contains(r.Header.Get("Range"), ",") {
			http.Error(w, "only one range supported", http.StatusRequestedRangeNotSatisfiable)
			return
		}
		http.ServeContent(w, r, "", time.Time{}, file)
	}
}
