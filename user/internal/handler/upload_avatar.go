package handler

import (
	"github.com/radik-alt/auth_service/user/internal/handler/convertor"
	userv1 "github.com/radik-alt/auth_service/user/pkg/user/v1"
	"google.golang.org/grpc"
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
		return toStatusError(err)
	}

	return stream.SendAndClose(convertor.MapUserToProto(user))
}
