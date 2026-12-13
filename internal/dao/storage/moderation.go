package storage

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"

	"github.com/BZYA-Community/WebsiteCore/internal/moderation"
	"github.com/aliyun/aliyun-oss-go-sdk/oss"
)

func moderationImageKey(key string) bool {
	return (strings.HasPrefix(key, "public/image/") || strings.HasPrefix(key, "public/avatar/")) &&
		!strings.ContainsAny(key, `\?#:%`) && !strings.Contains("/"+key+"/", "/../")
}

func (s *localossServant) ReadModerationImage(ctx context.Context, key string, limit int64) ([]byte, error) {
	if !moderationImageKey(key) {
		return nil, moderation.ErrImageFormat
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	file, err := OpenLocalObject(s.savePath, key)
	if errors.Is(err, os.ErrNotExist) {
		return nil, moderation.ErrImageFormat
	}
	if err != nil {
		return nil, fmt.Errorf("moderation image storage unavailable")
	}
	defer file.Close()
	return readModerationImage(file, limit)
}

func (s *aliossServant) ReadModerationImage(ctx context.Context, key string, limit int64) ([]byte, error) {
	if !moderationImageKey(key) {
		return nil, moderation.ErrImageFormat
	}
	meta, err := s.bucket.GetObjectDetailedMeta(key, oss.WithContext(ctx))
	if err != nil {
		return nil, moderationOSSError(err)
	}
	etag := meta.Get("ETag")
	if etag == "" || meta.Get("X-Oss-Object-Type") == "Symlink" {
		return nil, moderation.ErrImageFormat
	}
	file, err := s.bucket.GetObject(key, oss.WithContext(ctx), oss.IfMatch(etag))
	if err != nil {
		return nil, moderationOSSError(err)
	}
	defer file.Close()
	return readModerationImage(file, limit)
}

func moderationOSSError(err error) error {
	var serviceErr oss.ServiceError
	if errors.As(err, &serviceErr) && serviceErr.StatusCode == http.StatusNotFound {
		return moderation.ErrImageFormat
	}
	return fmt.Errorf("moderation image storage unavailable")
}

func readModerationImage(reader io.Reader, limit int64) ([]byte, error) {
	data, err := io.ReadAll(io.LimitReader(reader, limit+1))
	if err != nil {
		return nil, fmt.Errorf("moderation image could not be read")
	}
	if int64(len(data)) > limit {
		return nil, moderation.ErrImageFormat
	}
	return data, nil
}
