// Code scaffolded by goctl. Safe to edit.

package video

import (
	"net/http"

	"github.com/ACMYuechen/TouchVideo/backend/internal/logic/video"
	"github.com/ACMYuechen/TouchVideo/backend/internal/middleware"
	"github.com/ACMYuechen/TouchVideo/backend/internal/response"
	"github.com/ACMYuechen/TouchVideo/backend/internal/svc"
	"github.com/ACMYuechen/TouchVideo/backend/internal/types"

	"github.com/zeromicro/go-zero/rest/httpx"
)

func CreateUploadHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		in := new(types.CreateUploadRequest)
		if err := middleware.ParseJSON(r, in); err != nil {
			httpx.ErrorCtx(ctx, w, &response.Error{
				Status: http.StatusBadRequest, Code: "INVALID_ARGUMENT", Message: "invalid request",
			})
			return
		}

		l := video.NewCreateUploadLogic(ctx, svcCtx.Video)
		resp, err := l.CreateUpload(in)
		if err != nil {
			httpx.ErrorCtx(ctx, w, err)
		} else {
			httpx.OkJsonCtx(ctx, w, resp)
		}
	}
}
