package response

import (
	"context"
	"errors"
	"net/http"

	"github.com/ACMYuechen/TouchVideo/backend/internal/middleware"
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
	} else {
		logx.WithContext(ctx).Error("unhandled request error")
	}
	return status, ErrorBody{Code: code, Message: message, RequestID: middleware.RequestIDFrom(ctx)}
}

func NotFound(w http.ResponseWriter, r *http.Request) {
	status, body := ErrorHandler(r.Context(), &Error{
		Status: http.StatusNotFound, Code: "NOT_FOUND", Message: "route not found",
	})
	httpx.WriteJsonCtx(r.Context(), w, status, body)
}
