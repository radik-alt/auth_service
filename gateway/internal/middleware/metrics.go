package middleware

import (
	"context"
	"net/http"
	"strconv"
	"time"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

// unknownRoute ставится, если запрос не дошёл до ручки: 404 или отказ в Auth.
const unknownRoute = "unknown"

var (
	httpRequestsTotal = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "http_requests_total",
		Help: "Number of handled HTTP requests.",
	}, []string{"method", "route", "status"})

	httpRequestDuration = promauto.NewHistogramVec(prometheus.HistogramOpts{
		Name: "http_request_duration_seconds",
		Help: "Duration of HTTP requests.",
	}, []string{"method", "route"})
)

type routeKey struct{}

// Metrics считает запросы. В label идёт шаблон маршрута, а не адрес:
// иначе каждый id пользователя в пути завёл бы в Prometheus новый ряд.
func Metrics(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		sw := &statusWriter{ResponseWriter: w, status: http.StatusOK}
		route := unknownRoute

		next.ServeHTTP(sw, r.WithContext(context.WithValue(r.Context(), routeKey{}, &route)))

		method := knownMethod(r.Method)
		httpRequestsTotal.WithLabelValues(method, route, strconv.Itoa(sw.status)).Inc()
		httpRequestDuration.WithLabelValues(method, route).Observe(time.Since(start).Seconds())
	})
}

// RecordRoute сообщает Metrics шаблон маршрута. Он известен только внутри mux,
// поэтому передаётся наружу через указатель в контексте.
func RecordRoute(next runtime.HandlerFunc) runtime.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request, params map[string]string) {
		if route, ok := r.Context().Value(routeKey{}).(*string); ok {
			if pattern, ok := runtime.HTTPPattern(r.Context()); ok {
				*route = pattern.String()
			}
		}
		next(w, r, params)
	}
}

// knownMethod не даёт клиенту плодить ряды выдуманными методами.
func knownMethod(method string) string {
	switch method {
	case http.MethodGet, http.MethodHead, http.MethodPost, http.MethodPut,
		http.MethodPatch, http.MethodDelete, http.MethodOptions:
		return method
	}
	return "other"
}
