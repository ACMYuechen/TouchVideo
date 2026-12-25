package video

import (
	"net/http"

	"github.com/ACMYuechen/TouchVideo/backend/internal/middleware"
	"github.com/ACMYuechen/TouchVideo/backend/internal/model/account"
	"github.com/ACMYuechen/TouchVideo/backend/internal/svc"
	"github.com/ACMYuechen/TouchVideo/backend/internal/types"
	"github.com/zeromicro/go-zero/rest/httpx"
)

func SubmitVideoHandler(s *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.VideoRequest
		if httpx.ParsePath(r, &req) != nil || req.ID == 0 {
			httpx.ErrorCtx(r.Context(), w, account.ErrInvalid)
			return
		}
		out, err := s.Video.SubmitVideo(r.Context(), req.ID)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		httpx.OkJsonCtx(r.Context(), w, out)
	}
}

func ListReviewsHandler(s *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.ReviewListRequest
		if httpx.Parse(r, &req) != nil {
			httpx.ErrorCtx(r.Context(), w, account.ErrInvalid)
			return
		}
		out, err := s.Video.ListReviews(r.Context(), &req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		httpx.OkJsonCtx(r.Context(), w, out)
	}
}

func ReviewVideoHandler(s *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var path types.VideoRequest
		var req types.ReviewRequest
		if httpx.ParsePath(r, &path) != nil || path.ID == 0 || middleware.ParseJSON(r, &req) != nil {
			httpx.ErrorCtx(r.Context(), w, account.ErrInvalid)
			return
		}
		req.ID = path.ID
		out, err := s.Video.ReviewVideo(r.Context(), &req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		httpx.OkJsonCtx(r.Context(), w, out)
	}
}
