package web

import (
	"context"
	"io"

	"github.com/BZYA-Community/WebsiteCore/internal/conf"
	"github.com/BZYA-Community/WebsiteCore/internal/model/web"
	"github.com/BZYA-Community/WebsiteCore/internal/moderation"
	"github.com/BZYA-Community/WebsiteCore/pkg/xerror"
)

func reviewHostedImage(ctx context.Context, file io.ReadSeeker) error {
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		return web.ErrFileUploadFailed
	}
	data, err := io.ReadAll(io.LimitReader(file, moderation.MaxImageBytes+1))
	if err != nil {
		return web.ErrFileUploadFailed
	}
	reviewer := moderation.NewReviewer(conf.AIModerationSetting)
	verdict, err := reviewer.Review(ctx, moderation.Input{Kind: "image_host", Images: []string{"upload"}},
		func(context.Context, string, int64) ([]byte, error) { return data, nil })
	if err != nil {
		return xerror.NewError(10206, "图片审核暂不可用，请稍后重新上传。")
	}
	if verdict.Action != "approve" {
		return xerror.NewError(10205, verdict.Reason)
	}
	return nil
}
