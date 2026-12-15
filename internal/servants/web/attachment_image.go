package web

import (
	"context"
	"image"
	_ "image/gif"
	"io"

	"github.com/BZYA-Community/WebsiteCore/internal/model/web"
	_ "github.com/anthonynsimon/bild/imgio"
	_ "golang.org/x/image/webp"
)

const maxHostedImagePixels = 24_000_000

// Decoding a compressed image can allocate far more than its upload size.
var hostedImageDecoder = make(chan struct{}, 1)

// attachmentImageConfig reads dimensions from the start of an uploaded image.
// A zero config lets callers decide how to handle invalid image metadata.
func attachmentImageConfig(file io.ReadSeeker) (image.Config, error) {
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		return image.Config{}, err
	}
	config, _, err := image.DecodeConfig(file)
	if err != nil {
		return image.Config{}, nil
	}
	return config, nil
}

func validateHostedImage(ctx context.Context, file io.ReadSeeker, config image.Config) error {
	if config.Width <= 0 || config.Height <= 0 || config.Width > maxHostedImagePixels/config.Height {
		return web.ErrHostedImageInvalid
	}
	select {
	case hostedImageDecoder <- struct{}{}:
		defer func() { <-hostedImageDecoder }()
	case <-ctx.Done():
		return web.ErrFileUploadFailed
	}
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		return web.ErrFileUploadFailed
	}
	// Decode the raster (the first frame for GIF) and store the original file.
	if _, _, err := image.Decode(file); err != nil {
		return web.ErrHostedImageInvalid
	}
	return nil
}
