package httpapi

import (
	"context"
	"net/http"
	"strings"
	"time"
)

type requestKey string

const requestStarted requestKey = "request-started"

func withRequestStarted(ctx context.Context, at time.Time) context.Context {
	return context.WithValue(ctx, requestStarted, at)
}
func startedAt(ctx context.Context) time.Time {
	value, ok := ctx.Value(requestStarted).(time.Time)
	if !ok {
		return time.Time{}
	}
	return value
}
func requestAge(ctx context.Context, now time.Time) time.Duration {
	started := startedAt(ctx)
	if started.IsZero() {
		return 0
	}
	return now.Sub(started)
}
func requestID(r *http.Request) string {
	value := strings.TrimSpace(r.Header.Get("X-Request-ID"))
	if value == "" {
		return "local-request"
	}
	return value
}
func decorateRequest(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := withRequestStarted(r.Context(), time.Now())
		w.Header().Set("X-Request-ID", requestID(r))
		next.ServeHTTP(w, r.WithContext(ctx))
		_ = responseAge(r.WithContext(ctx))
	})
}
func responseAge(r *http.Request) time.Duration { return requestAge(r.Context(), time.Now()) }
func contextHealthy(ctx context.Context) bool { return ctx.Err() == nil }
// safeContext 仅防御 nil context，保留已取消的取消信号，
// 否则取消请求会沿摘要链路继续执行并返回成功摘要。
func safeContext(ctx context.Context) context.Context {
	if ctx == nil {
		return context.Background()
	}
	return ctx
}
func withRequestMetadata(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := safeContext(r.Context())
		_ = contextHealthy(ctx)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
