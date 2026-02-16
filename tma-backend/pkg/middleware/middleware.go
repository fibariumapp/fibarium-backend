package middleware

import (
	"context"
	"net/http"
	"time"

	v1 "tma-backend/internal/pkg/rest/v1"
	"tma-backend/internal/transport/rest/validation"

	"fibarium/go-kit/log"

	jsoniter "github.com/json-iterator/go"
	"github.com/ogen-go/ogen/ogenerrors"
	ogenvalidate "github.com/ogen-go/ogen/validate"
	"github.com/pkg/errors"
	"go.uber.org/zap"
)

var json = jsoniter.ConfigCompatibleWithStandardLibrary

const (
	panicMsg = "panic recovered"
)

func Recovery(next http.Handler) http.Handler { //nolint:ireturn
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			err := recover()
			if err != nil {
				log.Ctx(r.Context()).Info(panicMsg, zap.Any("err", err))
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusInternalServerError)
			}
		}()
		next.ServeHTTP(w, r)
	})
}

func NoCache(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Expires", "0")
		w.Header().Set("Cache-Control", "no-cache, no-store, must-revalidate")
		w.Header().Set("Pragma", "no-cache")
		w.Header().Set("X-XSS-Protection", "1; mode=block")
		w.Header().Set("X-Frame-Options", "SAMEORIGIN")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Strict-Transport-Security", "max-age=15552000; includeSubDomains")
		next.ServeHTTP(w, r)
	})
}

func HTTPServerMiddlewareTimeout(timeout time.Duration, response string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			http.TimeoutHandler(next, timeout, response).ServeHTTP(w, r)
		})
	}
}

func ErrorHandler(lg *log.Logger) ogenerrors.ErrorHandler {
	return func(_ context.Context, w http.ResponseWriter, r *http.Request, err error) {
		var (
			status          int
			body            any
			paramErr        *ogenerrors.DecodeParamsError
			ogenValidateErr *ogenvalidate.Error
			bodyErr         *ogenerrors.DecodeBodyError
			requestErr      *ogenerrors.DecodeRequestError
			validationErr   validation.Error
		)

		switch {
		case errors.As(err, &paramErr):
			status = http.StatusBadRequest
			body = v1.APIErrorResponse{
				ErrorMsg: paramErr.Err.Error(),
			}

		case errors.As(err, &ogenValidateErr):
			status = http.StatusBadRequest
			res := v1.APIErrorResponse{}
			if len(ogenValidateErr.Fields) > 0 {
				res.ErrorMsg = ogenValidateErr.Fields[0].Error.Error()
			}
			body = res

		case errors.As(err, &bodyErr):
			status = http.StatusBadRequest
			body = v1.APIErrorResponse{
				Error:    v1.OptString{Value: "VALIDATION", Set: true},
				ErrorMsg: bodyErr.Err.Error(),
			}

		case errors.As(err, &requestErr):
			status = http.StatusBadRequest
			body = v1.APIErrorResponse{
				ErrorMsg: requestErr.Err.Error(),
			}

		case errors.As(err, &validationErr):
			status = http.StatusBadRequest
			res := v1.APIErrorResponse{}
			if len(validationErr.ParamErrors) > 0 {
				res.ErrorMsg = validationErr.ParamErrors[0].Message
			}
			body = res

		default:
			status = http.StatusInternalServerError
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)

		lg.Warn(
			"api response error",
			zap.Error(err),
			zap.String("method", r.Method),
			zap.String("path", r.URL.Path),
			zap.Int("code", status),
		)

		if body != nil {
			enc := json.NewEncoder(w)
			_ = enc.Encode(body)
		}
	}
}

func NotFoundErrorHandler(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusNotFound)
}
