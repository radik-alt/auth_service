package handler

import (
	userv1 "github.com/radik-alt/auth_service/user/pkg/user/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (handler *userHandler) UploadAvatar(
	stream grpc.ClientStreamingServer[userv1.UploadAvatarRequest, userv1.User],
) error {
	//id, err := callerID(stream.Context())
	//if err != nil {
	//}

	return status.Error(codes.Unimplemented, "not implemented yet")
}
