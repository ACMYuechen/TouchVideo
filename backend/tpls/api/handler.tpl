// Code scaffolded by goctl. Not to edit.

package {{.PkgName}}

import (
	"net/http"

	{{if .HasRequest}}"{{.projectPkg}}/internal/response"
	{{end}}{{.ImportPackages}}
	"github.com/zeromicro/go-zero/rest/httpx"
)

{{if .HasDoc}}{{.Doc}}{{end}}
func {{.HandlerName}}(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		{{if .HasRequest}}in := new(types.{{.RequestType}})
		if err := httpx.Parse(r, in); err != nil {
			httpx.ErrorCtx(ctx, w, &response.Error{
				Status: http.StatusBadRequest, Code: "INVALID_ARGUMENT", Message: "invalid request",
			})
			return
		}

		{{end}}l := {{.LogicName}}.New{{.LogicType}}(ctx, svcCtx)
		{{if .HasResp}}resp, {{end}}err := l.{{.Call}}({{if .HasRequest}}in{{end}})
		if err != nil {
			httpx.ErrorCtx(ctx, w, err)
		} else {
			{{if .HasResp}}httpx.OkJsonCtx(ctx, w, resp){{else}}httpx.Ok(w){{end}}
		}
	}
}
