// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package account

import (
	"net/http"

	"github.com/ACMYuechen/TouchVideo/backend/internal/logic/account"
	"github.com/ACMYuechen/TouchVideo/backend/internal/svc"
	"github.com/ACMYuechen/TouchVideo/backend/internal/types"
	"github.com/zeromicro/go-zero/rest/httpx"
)

func LoginByPasswordHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.PasswordLoginRequest
		if err := parseRequest(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		l := account.NewLoginByPasswordLogic(r.Context(), svcCtx.Account)
		resp, err := l.LoginByPassword(&req, peerIP(r))
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
