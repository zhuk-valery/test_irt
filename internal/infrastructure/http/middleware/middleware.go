package middleware

import (
	"fmt"
	"log/slog"
	"net/http"
	"runtime/debug"
	"time"

	"github.com/getsentry/sentry-go"
	"github.com/google/uuid"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/trace"

	"test_irt/pkg/logger"
)

func Logging(log *slog.Logger) func(http.Handler) http.Handler {
	return func(handler http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			reqID := uuid.NewString()
			ctx := logger.WithRequestID(r.Context(), reqID)
			handler.ServeHTTP(w, r.WithContext(ctx))
			log.Info("request processed", "method", r.Method, "path", r.URL.Path, "duration", time.Since(start).String(), "request_id", reqID)
		})
	}
}

func Tracing() func(http.Handler) http.Handler {
	tracer := otel.Tracer("http-server")
	return func(handler http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx, span := tracer.Start(r.Context(), fmt.Sprintf("%s %s", r.Method, r.URL.Path), trace.WithSpanKind(trace.SpanKindServer))
			defer span.End()
			handler.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func SentryRecovery() func(http.Handler) http.Handler {
	return func(handler http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				if rec := recover(); rec != nil {
					sentry.CurrentHub().Recover(rec)
					sentry.CurrentHub().CaptureMessage(string(debug.Stack()))
					http.Error(w, "internal server error", http.StatusInternalServerError)
				}
			}()
			handler.ServeHTTP(w, r)
		})
	}
}
