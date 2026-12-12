package handler

import (
	"google.golang.org/grpc"

	userv1 "github.com/radik-alt/auth_service/user/pkg/user/v1"
)

func (handler *userHandler) UploadAvatar(
	stream grpc.ClientStreamingServer[userv1.UploadAvatarRequest, userv1.User],
) error {
	ctx := stream.Context()

	userID, err := callerID(ctx)
	if err != nil {
		return err
	}

	user, err := handler.avatarService.UploadImage(ctx, userID, &avatarStreamReader{stream: stream})
	if err != nil {
		return toStatusError(ctx, err)
	}

	return stream.SendAndClose(mapUserToProto(user))
}

type avatarStreamReader struct {
	stream userv1.UserService_UploadAvatarServer
	buf    []byte
}

func (r *avatarStreamReader) Read(p []byte) (int, error) {
	for len(r.buf) == 0 {
		msg, err := r.stream.Recv()
		if err != nil {
			return 0, err
		}
		r.buf = msg.GetChunk()
	}

	n := copy(p, r.buf)
	r.buf = r.buf[n:]
	return n, nil
}
