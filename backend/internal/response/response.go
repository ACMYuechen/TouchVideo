package response

import (
	"context"
	"errors"
	"net/http"

	"github.com/ACMYuechen/TouchVideo/backend/internal/middleware"
	"github.com/ACMYuechen/TouchVideo/backend/internal/model/account"
	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/rest/httpx"
)

type Error struct {
	Status  int
	Code    string
	Message string
}

func (e *Error) Error() string { return e.Message }

type ErrorBody struct {
	Code      string `json:"code"`
	Message   string `json:"message"`
	Data      any    `json:"data"`
	RequestID string `json:"request_id"`
}

func ErrorHandler(ctx context.Context, err error) (int, any) {
	status, code, message := http.StatusInternalServerError, "INTERNAL_ERROR", "internal server error"
	var public *Error
	if errors.As(err, &public) {
		status, code, message = public.Status, public.Code, public.Message
	} else if mapped, ok := accountErrors[err]; ok {
		status, code, message = mapped.Status, mapped.Code, err.Error()
	} else {
		logx.WithContext(ctx).Error("unhandled request error")
	}
	return status, ErrorBody{Code: code, Message: message, RequestID: middleware.RequestIDFrom(ctx)}
}

var accountErrors = map[error]Error{
	account.ErrInvalid:           {Status: 400, Code: "INVALID_ARGUMENT"},
	account.ErrCode:              {Status: 400, Code: "CODE_INVALID"},
	account.ErrPasswordPolicy:    {Status: 400, Code: "PASSWORD_POLICY"},
	account.ErrAuth:              {Status: 401, Code: "AUTH_FAILED"},
	account.ErrSession:           {Status: 401, Code: "UNAUTHENTICATED"},
	account.ErrDisabled:          {Status: 403, Code: "ACCOUNT_DISABLED"},
	account.ErrChanged:           {Status: 409, Code: "AUTH_STATE_CHANGED"},
	account.ErrRate:              {Status: 429, Code: "RATE_LIMITED"},
	account.ErrDependency:        {Status: 503, Code: "DEPENDENCY_UNAVAILABLE"},
	account.ErrMail:              {Status: 503, Code: "EMAIL_SEND_FAILED"},
	account.ErrSchoolUnavailable: {Status: 400, Code: "SCHOOL_UNAVAILABLE"},
	account.ErrSchoolLocked:      {Status: 409, Code: "SCHOOL_LOCKED"},
}

func NotFound(w http.ResponseWriter, r *http.Request) {
	status, body := ErrorHandler(r.Context(), &Error{
		Status: http.StatusNotFound, Code: "NOT_FOUND", Message: "route not found",
	})
	httpx.WriteJsonCtx(r.Context(), w, status, body)
}
