package localupload

import (
	"bytes"
	"errors"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"net/http"
	"os"
	"strings"

	"github.com/google/uuid"
)

// The client generates exactly two canonical UUID components per upload.
func OwnsKey(owner, key string) bool {
	prefix, name, ok := strings.Cut(key, "/")
	if !ok || prefix != owner {
		return false
	}
	for _, part := range []string{prefix, name} {
		id, err := uuid.Parse(part)
		if err != nil || id == uuid.Nil || id.String() != part {
			return false
		}
	}
	return true
}

// StoreImage accepts a bounded, decodable image and never replaces an existing file.
func StoreImage(dir, owner, key string, body io.Reader) int {
	if !OwnsKey(owner, key) {
		return http.StatusForbidden
	}
	const limit = 5 << 20
	data, err := io.ReadAll(io.LimitReader(body, limit+1))
	if err != nil {
		return http.StatusBadRequest
	}
	if len(data) > limit {
		return http.StatusRequestEntityTooLarge
	}
	cfg, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || (format != "png" && format != "jpeg") || int64(cfg.Width)*int64(cfg.Height) > 16000000 {
		return http.StatusUnsupportedMediaType
	}
	if _, _, err = image.Decode(bytes.NewReader(data)); err != nil {
		return http.StatusUnsupportedMediaType
	}
	if os.MkdirAll(dir, 0700) != nil {
		return http.StatusInternalServerError
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return http.StatusInternalServerError
	}
	defer root.Close()
	if err = root.Mkdir(owner, 0700); err != nil && !errors.Is(err, os.ErrExist) {
		return http.StatusInternalServerError
	}
	f, err := root.OpenFile(key, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if errors.Is(err, os.ErrExist) {
		return http.StatusConflict
	}
	if err != nil {
		return http.StatusInternalServerError
	}
	_, writeErr := f.Write(data)
	closeErr := f.Close()
	if writeErr != nil || closeErr != nil {
		root.Remove(key)
		return http.StatusInternalServerError
	}
	return http.StatusOK
}
