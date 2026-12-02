package middleware

import (
	"context"
	"net/http"

	"google.golang.org/grpc/metadata"
)

const UserIDMetadataKey = "x-user-id"

func UserIDMetadata(_ context.Context, r *http.Request) metadata.MD {
	userID, ok := UserIDFromContext(r.Context())
	if !ok {
		return nil
	}
	return metadata.Pairs(UserIDMetadataKey, userID)
}

func BlockIncomingHeaders(string) (string, bool) {
	return "", false
}
