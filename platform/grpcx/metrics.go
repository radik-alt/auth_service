package grpcx

import (
	"context"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"google.golang.org/grpc"
	"google.golang.org/grpc/status"
)

var (
	requestsTotal = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "grpc_requests_total",
		Help: "Number of handled gRPC requests.",
	}, []string{"method", "code"})

	requestDuration = promauto.NewHistogramVec(prometheus.HistogramOpts{
		Name: "grpc_request_duration_seconds",
		Help: "Duration of gRPC requests.",
	}, []string{"method"})
)

func UnaryServerMetrics(
	ctx context.Context, req any,
	info *grpc.UnaryServerInfo, handler grpc.UnaryHandler,
) (any, error) {
	start := time.Now()

	resp, err := handler(ctx, req)

	observeCall(info.FullMethod, start, err)
	return resp, err
}

func StreamServerMetrics(
	srv any, ss grpc.ServerStream,
	info *grpc.StreamServerInfo, handler grpc.StreamHandler,
) error {
	start := time.Now()

	err := handler(srv, ss)

	observeCall(info.FullMethod, start, err)
	return err
}

func observeCall(method string, start time.Time, err error) {
	requestsTotal.WithLabelValues(method, status.Code(err).String()).Inc()
	requestDuration.WithLabelValues(method).Observe(time.Since(start).Seconds())
}
