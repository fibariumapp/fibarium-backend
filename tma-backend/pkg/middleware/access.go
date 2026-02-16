package middleware

import (
	"bytes"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"fibarium/go-kit/log"

	"github.com/prometheus/client_golang/prometheus"
	"go.uber.org/zap"
)

var (
	ResourceLabel = "resource"
	MethodLabel   = "method"
	CodeLabel     = "code"
)

var sensitiveHeaders = map[string]bool{
	"authorization": true,
	"cookie":        true,
	"token":         true,
	"session":       true,
}

func AccessLog(metrics *Metrics) func(next http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			metrics.ReqInFlight.Inc()
			defer metrics.ReqInFlight.Dec()

			rr := &responseRecorder{
				ResponseWriter: w,
				statusCode:     http.StatusOK,
				body:           new(bytes.Buffer),
			}

			defer func() {
				l := prometheus.Labels{
					ResourceLabel: r.URL.Path,
					MethodLabel:   r.Method,
					CodeLabel:     strconv.Itoa(rr.statusCode),
				}
				metrics.ReqTotal.With(l).Inc()
			}()

			l := prometheus.Labels{
				ResourceLabel: r.URL.Path,
				MethodLabel:   r.Method,
				CodeLabel:     strconv.FormatBool(rr.statusCode >= http.StatusInternalServerError),
			}
			timer := prometheus.NewTimer(
				prometheus.ObserverFunc(
					func(v float64) {
						metrics.ReqDuration.With(l).Observe(v)
					},
				),
			)
			defer timer.ObserveDuration()

			var body []byte
			if r.Body != nil {
				body, _ = io.ReadAll(r.Body)
				r.Body = io.NopCloser(bytes.NewBuffer(body))
			}

			headers := make(map[string]string)
			for k, v := range r.Header {
				if !sensitiveHeaders[strings.ToLower(k)] {
					headers[k] = strings.Join(v, ", ")
				}
			}

			timeStart := time.Now().UTC()
			next.ServeHTTP(rr, r)

			if rr.statusCode <= http.StatusMovedPermanently ||
				rr.statusCode == http.StatusTooManyRequests ||
				rr.statusCode == http.StatusUnauthorized {
				return
			}

			log.Ctx(r.Context()).Info(
				"request",
				zap.String("method", r.Method),
				zap.String("pathURL", r.RequestURI),
				zap.String("duration", time.Since(timeStart).String()),
				zap.ByteString("request-body", body),
				zap.String("response-body", rr.body.String()),
				zap.Any("headers", headers),
				zap.Int("status", rr.statusCode),
			)
		})
	}
}

type responseRecorder struct {
	http.ResponseWriter
	body       *bytes.Buffer
	statusCode int
}

func (rr *responseRecorder) WriteHeader(statusCode int) {
	rr.statusCode = statusCode
	rr.ResponseWriter.WriteHeader(statusCode)
}

func (rr *responseRecorder) Write(b []byte) (int, error) {
	rr.body.Write(b)
	return rr.ResponseWriter.Write(b)
}
