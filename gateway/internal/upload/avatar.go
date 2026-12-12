package upload

import (
	"context"
	"errors"
	"io"
	"net/http"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"

	"github.com/radik-alt/auth_service/gateway/internal/middleware"
	userv1 "github.com/radik-alt/auth_service/user/pkg/user/v1"
)

const (
	maxBodySize = 6 << 20
	chunkSize   = 64 << 10
)

// Avatar принимает multipart/form-data с полем "file" и стримит его в user.UploadAvatar.
func Avatar(mux *runtime.ServeMux, users userv1.UserServiceClient) runtime.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request, params map[string]string) {
		_, marshaler := runtime.MarshalerForRequest(mux, r)

		user, err := uploadAvatar(w, r, params["user_id"], users)
		if err != nil {
			runtime.HTTPError(r.Context(), mux, marshaler, w, r, err)
			return
		}
		runtime.ForwardResponseMessage(r.Context(), mux, marshaler, w, r, user)
	}
}

func uploadAvatar(
	w http.ResponseWriter,
	r *http.Request,
	pathUserID string,
	users userv1.UserServiceClient,
) (*userv1.User, error) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		return nil, status.Error(codes.Unauthenticated, "unauthenticated")
	}
	if pathUserID != userID {
		return nil, status.Error(codes.PermissionDenied, "cannot modify another user")
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxBodySize)
	file, err := filePart(r)
	if err != nil {
		return nil, err
	}

	// cancel обрывает стрим при любом выходе с ошибкой: недокачанный файл user не сохранит
	ctx, cancel := context.WithCancel(r.Context())
	defer cancel()
	ctx = metadata.AppendToOutgoingContext(ctx, middleware.UserIDMetadataKey, userID)

	stream, err := users.UploadAvatar(ctx)
	if err != nil {
		return nil, err
	}
	if err := sendFile(stream, file); err != nil {
		return nil, err
	}
	return stream.CloseAndRecv()
}

// filePart находит в форме поле "file", не загружая форму в память.
func filePart(r *http.Request) (io.Reader, error) {
	form, err := r.MultipartReader()
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "expected multipart/form-data")
	}
	for {
		part, err := form.NextPart()
		if errors.Is(err, io.EOF) {
			return nil, status.Error(codes.InvalidArgument, "file is required")
		}
		if err != nil {
			return nil, readError(err)
		}
		if part.FormName() == "file" {
			return part, nil
		}
	}
}

func sendFile(stream userv1.UserService_UploadAvatarClient, file io.Reader) error {
	for {
		chunk := make([]byte, chunkSize)
		n, readErr := file.Read(chunk)
		if n > 0 {
			err := stream.Send(&userv1.UploadAvatarRequest{Chunk: chunk[:n]})
			if errors.Is(err, io.EOF) {
				return nil
			}
			if err != nil {
				return err
			}
		}
		if errors.Is(readErr, io.EOF) {
			return nil
		}
		if readErr != nil {
			return readError(readErr)
		}
	}
}

func readError(err error) error {
	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		return status.Error(codes.InvalidArgument, "file is too large")
	}
	return status.Error(codes.InvalidArgument, "cannot read file")
}
