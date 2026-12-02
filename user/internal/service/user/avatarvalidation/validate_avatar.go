package avatarvalidation

import (
	"bytes"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"net/http"

	_ "golang.org/x/image/webp"

	"github.com/radik-alt/auth_service/user/internal/service"
)

const (
	maxAvatarSize = 5 << 20 // 5 МБ — бизнес-правило, живёт здесь
	maxAvatarSide = 4096    // пикселей по каждой стороне — защита от «бомбы распаковки»
)

var allowedAvatarTypes = map[string]struct{}{
	"image/jpeg": {},
	"image/png":  {},
	"image/webp": {},
}

func ReadFileAndValidateSize(r io.Reader) ([]byte, error) {
	data, err := io.ReadAll(io.LimitReader(r, maxAvatarSize+1))
	if err != nil {
		return nil, fmt.Errorf("read avatar: %w", err)
	}
	if len(data) == 0 {
		return nil, service.ErrAvatarEmpty
	}
	if len(data) > maxAvatarSize {
		return nil, service.ErrTooLargeAvatar
	}
	return data, nil
}

func ValidateFile(data []byte) (string, error) {
	contentType := http.DetectContentType(data)
	if _, ok := allowedAvatarTypes[contentType]; !ok {
		return "", service.ErrAvatarInvalidType
	}

	cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return "", service.ErrAvatarInvalidType
	}

	if cfg.Width <= 0 || cfg.Height <= 0 || cfg.Width > maxAvatarSide || cfg.Height > maxAvatarSide {
		return "", service.ErrAvatarLargeSize
	}

	return contentType, nil
}
