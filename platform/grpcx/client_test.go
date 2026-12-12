package grpcx

import (
	"context"
	"slices"
	"testing"

	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"

	"github.com/radik-alt/auth_service/platform/requestid"
)

// sentIDs возвращает id, которые ушли бы по сети.
func sentIDs(ctx context.Context) []string {
	md, _ := metadata.FromOutgoingContext(ctx)
	return md.Get(requestIDKey)
}

func TestClientRequestID(t *testing.T) {
	tests := map[string]struct {
		ctx  context.Context
		want []string
	}{
		"id в контексте": {requestid.NewContext(context.Background(), "abc"), []string{"abc"}},
		"id нет":         {context.Background(), nil},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			var unary, stream []string

			err := UnaryClientRequestID(tt.ctx, "/test", nil, nil, nil,
				func(ctx context.Context, _ string, _, _ any, _ *grpc.ClientConn, _ ...grpc.CallOption) error {
					unary = sentIDs(ctx)
					return nil
				})
			if err != nil {
				t.Fatal(err)
			}

			_, err = StreamClientRequestID(tt.ctx, nil, nil, "/test",
				func(ctx context.Context, _ *grpc.StreamDesc, _ *grpc.ClientConn, _ string, _ ...grpc.CallOption) (grpc.ClientStream, error) {
					stream = sentIDs(ctx)
					return nil, nil
				})
			if err != nil {
				t.Fatal(err)
			}

			if !slices.Equal(unary, tt.want) {
				t.Errorf("unary: got %v, want %v", unary, tt.want)
			}
			if !slices.Equal(stream, tt.want) {
				t.Errorf("stream: got %v, want %v", stream, tt.want)
			}
		})
	}
}
