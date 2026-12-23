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

func ListUploadsHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		in := new(types.ListUploadsRequest)
		if err := httpx.Parse(r, in); err != nil {
			httpx.ErrorCtx(ctx, w, &response.Error{
				Status: http.StatusBadRequest, Code: "INVALID_ARGUMENT", Message: "invalid request",
			})
			return
		}

		l := video.NewListUploadsLogic(ctx, svcCtx.Video)
		resp, err := l.ListUploads(in)
		if err != nil {
			httpx.ErrorCtx(ctx, w, err)
		} else {
			httpx.OkJsonCtx(ctx, w, resp)
		}
	}
}
