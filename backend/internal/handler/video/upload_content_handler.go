// Code scaffolded by goctl. Safe to edit.

package video

import (
	"errors"
	"mime"
	"net/http"

	"github.com/ACMYuechen/TouchVideo/backend/internal/logic/video"
	"github.com/ACMYuechen/TouchVideo/backend/internal/middleware"
	"github.com/ACMYuechen/TouchVideo/backend/internal/response"
	"github.com/ACMYuechen/TouchVideo/backend/internal/svc"
	"github.com/ACMYuechen/TouchVideo/backend/internal/types"

	"github.com/zeromicro/go-zero/rest/httpx"
)

func UploadContentHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		in := new(types.UploadRequest)
		if err := httpx.ParsePath(r, in); err != nil {
			httpx.ErrorCtx(ctx, w, &response.Error{
				Status: http.StatusBadRequest, Code: "INVALID_ARGUMENT", Message: "invalid request",
			})
			return
		}

		media, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
		if err != nil || media != "video/mp4" || len(r.Header.Values("Content-Encoding")) != 0 {
			httpx.ErrorCtx(ctx, w, &response.Error{Status: 415, Code: "INVALID_VIDEO", Message: "expected raw video/mp4"})
			return
		}
		l := video.NewUploadContentLogic(ctx, svcCtx.Video)
		resp, err := l.UploadContent(in, http.MaxBytesReader(w, r.Body, video.MaxBytes), middleware.Bearer(r))
		var public *response.Error
		if errors.As(err, &public) && public.Status == 429 {
			w.Header().Set("Retry-After", "5")
		}
		if err != nil {
			httpx.ErrorCtx(ctx, w, err)
		} else {
			httpx.OkJsonCtx(ctx, w, resp)
		}
	}
}
