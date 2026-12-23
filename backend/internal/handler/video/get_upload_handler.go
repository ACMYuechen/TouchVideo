// Code scaffolded by goctl. Safe to edit.

package video

import (
	"net/http"

	"github.com/ACMYuechen/TouchVideo/backend/internal/logic/video"
	"github.com/ACMYuechen/TouchVideo/backend/internal/response"
	"github.com/ACMYuechen/TouchVideo/backend/internal/svc"
	"github.com/ACMYuechen/TouchVideo/backend/internal/types"

	"github.com/zeromicro/go-zero/rest/httpx"
)

func GetUploadHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		in := new(types.UploadRequest)
		if err := httpx.ParsePath(r, in); err != nil {
			httpx.ErrorCtx(ctx, w, &response.Error{
				Status: http.StatusBadRequest, Code: "INVALID_ARGUMENT", Message: "invalid request",
			})
			return
		}

		l := video.NewGetUploadLogic(ctx, svcCtx.Video)
		resp, err := l.GetUpload(in)
		if err != nil {
			httpx.ErrorCtx(ctx, w, err)
		} else {
			httpx.OkJsonCtx(ctx, w, resp)
		}
	}
}
