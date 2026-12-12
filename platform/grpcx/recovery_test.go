package grpcx

import (
	"context"
	"net"
	"strings"
	"testing"

	"github.com/prometheus/client_golang/prometheus/testutil"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"

	"github.com/radik-alt/auth_service/platform/requestid"
)

// panicServer паникует и в обычном вызове, и в стриме. Готовый health-сервис взят, чтобы не заводить свой proto.
type panicServer struct {
	healthpb.UnimplementedHealthServer
}

func (panicServer) Check(context.Context, *healthpb.HealthCheckRequest) (*healthpb.HealthCheckResponse, error) {
	panic("secret details")
}

func (panicServer) Watch(*healthpb.HealthCheckRequest, healthpb.Health_WatchServer) error {
	panic("secret details")
}

// Настоящий gRPC-сервер и клиент со всеми interceptors, только сеть в памяти.
func TestRecovery(t *testing.T) {
	buf := captureLogs(t)

	lis := bufconn.Listen(1 << 20)
	srv := grpc.NewServer(
		grpc.ChainUnaryInterceptor(UnaryServerRequestID, UnaryServerLogging, UnaryServerMetrics, UnaryServerRecovery),
		grpc.ChainStreamInterceptor(StreamServerRequestID, StreamServerLogging, StreamServerMetrics, StreamServerRecovery),
	)
	healthpb.RegisterHealthServer(srv, panicServer{})
	go func() { _ = srv.Serve(lis) }()
	t.Cleanup(srv.Stop)

	conn, err := grpc.NewClient("passthrough:///bufnet",
		grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) { return lis.DialContext(ctx) }),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithChainUnaryInterceptor(UnaryClientRequestID),
		grpc.WithChainStreamInterceptor(StreamClientRequestID),
	)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })

	client := healthpb.NewHealthClient(conn)
	ctx := requestid.NewContext(context.Background(), "abc")

	methods := map[string]string{
		"unary":  healthpb.Health_Check_FullMethodName,
		"stream": healthpb.Health_Watch_FullMethodName,
	}
	calls := map[string]func() error{
		"unary": func() error {
			_, err := client.Check(ctx, &healthpb.HealthCheckRequest{})
			return err
		},
		"stream": func() error {
			stream, err := client.Watch(ctx, &healthpb.HealthCheckRequest{})
			if err != nil {
				return err
			}
			_, err = stream.Recv()
			return err
		},
	}

	for name, call := range calls {
		t.Run(name, func(t *testing.T) {
			buf.Reset()
			counter := requestsTotal.WithLabelValues(methods[name], "Internal")
			before := testutil.ToFloat64(counter)

			err := call()
			if status.Code(err) != codes.Internal {
				t.Fatalf("got %v, want Internal", err)
			}
			if strings.Contains(err.Error(), "secret") {
				t.Errorf("panic text leaked to the client: %v", err)
			}

			if got := testutil.ToFloat64(counter) - before; got != 1 {
				t.Errorf("panic counted %v times, want 1", got)
			}
			assertContains(t, buf.String(),
				`"msg":"panic"`, `"panic":"secret details"`, `recovery_test.go`,
				`"msg":"grpc request"`, `"code":"Internal"`, `"request_id":"abc"`)
		})
	}
}
