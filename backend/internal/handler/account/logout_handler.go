// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package account

import (
	"net/http"

	"github.com/ACMYuechen/TouchVideo/backend/internal/logic/account"
	"github.com/ACMYuechen/TouchVideo/backend/internal/middleware"
	"github.com/ACMYuechen/TouchVideo/backend/internal/svc"
	"github.com/zeromicro/go-zero/rest/httpx"
)

func LogoutHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		l := account.NewLogoutLogic(r.Context(), svcCtx.Account)
		resp, err := l.Logout(middleware.Bearer(r))
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
