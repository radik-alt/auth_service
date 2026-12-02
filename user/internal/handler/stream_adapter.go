package handler

import userv1 "github.com/radik-alt/auth_service/user/pkg/user/v1"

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
