// Package imaging validates uploaded images and produces small WebP
// thumbnails. Encoding uses github.com/gen2brain/webp, which borrows the system
// libwebp when present and otherwise falls back to a pure-Go WASM encoder, so
// the service keeps its CGO-free build.
package imaging

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/png"
	"math"

	"github.com/gen2brain/h265/heic"
	"github.com/gen2brain/webp"
	_ "golang.org/x/image/bmp"
	xdraw "golang.org/x/image/draw"
	_ "golang.org/x/image/tiff"
	_ "golang.org/x/image/webp"
)

const (
	// ThumbnailMaxEdge is the longest edge of a generated thumbnail.
	ThumbnailMaxEdge = 512
	// ThumbnailQuality is the WebP quality used for thumbnails.
	ThumbnailQuality = 80
	// ThumbnailMethod trades encode time for size (0=fastest, 6=smallest).
	ThumbnailMethod = 0
	// MaxSourcePixels bounds a single decode so a crafted header cannot make
	// the process allocate an enormous image. It accommodates 48 MP iPhone
	// photos while still rejecting unreasonable dimensions.
	MaxSourcePixels = 64_000_000
	// MaxSourceEdge bounds either source dimension.
	MaxSourceEdge = 12000
)

// ErrInvalidImage is returned for empty, corrupt, unsupported or oversized
// image data.
var ErrInvalidImage = errors.New("invalid image")

// Info describes a validated source image.
type Info struct {
	MimeType string
	Ext      string
	Format   string
	Width    int
	Height   int
}

// Result is an encoded thumbnail plus the source metadata used to create it.
type Result struct {
	Data     []byte
	MimeType string
	Width    int
	Height   int
	Source   Info
}

// Inspect validates the image header without decoding the pixels.
func Inspect(data []byte) (Info, error) {
	if len(data) == 0 {
		return Info{}, ErrInvalidImage
	}
	cfg, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return Info{}, ErrInvalidImage
	}
	mimeType, ext, ok := formatInfo(format)
	if !ok {
		return Info{}, ErrInvalidImage
	}
	if cfg.Width <= 0 || cfg.Height <= 0 ||
		cfg.Width > MaxSourceEdge || cfg.Height > MaxSourceEdge ||
		cfg.Width*cfg.Height > MaxSourcePixels {
		return Info{}, ErrInvalidImage
	}
	return Info{
		MimeType: mimeType,
		Ext:      ext,
		Format:   format,
		Width:    cfg.Width,
		Height:   cfg.Height,
	}, nil
}

// formatInfo maps the decoder format to the stored MIME type and extension.
func formatInfo(format string) (mimeType, ext string, ok bool) {
	switch format {
	case "jpeg":
		return "image/jpeg", "jpg", true
	case "heic":
		return "image/heic", "heic", true
	case "png":
		return "image/png", "png", true
	case "webp":
		return "image/webp", "webp", true
	case "gif":
		return "image/gif", "gif", true
	case "bmp":
		return "image/bmp", "bmp", true
	case "tiff":
		return "image/tiff", "tiff", true
	default:
		return "", "", false
	}
}

// Decode validates and fully decodes an image.
func Decode(data []byte) (image.Image, Info, error) {
	info, err := Inspect(data)
	if err != nil {
		return nil, Info{}, err
	}
	if info.Format == "heic" {
		src, err := heic.Decode(bytes.NewReader(data), heic.Options{
			AutoRotate:      true,
			FrameSizeLimit: MaxSourcePixels,
			Threads:         1,
		})
		if err != nil {
			return nil, Info{}, ErrInvalidImage
		}
		// HEIC stores orientation separately from its pixel dimensions.
		info.Width = src.Bounds().Dx()
		info.Height = src.Bounds().Dy()
		return src, info, nil
	}
	src, format, err := image.Decode(bytes.NewReader(data))
	if err != nil || format != info.Format {
		return nil, Info{}, ErrInvalidImage
	}
	return src, info, nil
}

// Thumbnail decodes data and returns a WebP thumbnail whose longest edge is at
// most maxEdge. Smaller images are not upscaled. Transparency is preserved by
// WebP instead of being flattened.
func Thumbnail(data []byte, maxEdge int) (*Result, error) {
	src, info, err := Decode(data)
	if err != nil {
		return nil, err
	}
	if maxEdge <= 0 {
		maxEdge = ThumbnailMaxEdge
	}
	bounds := src.Bounds()
	width, height := bounds.Dx(), bounds.Dy()
	scale := 1.0
	if width > maxEdge || height > maxEdge {
		scale = float64(maxEdge) / float64(maxInt(width, height))
	}
	thumbWidth := maxInt(1, int(math.Round(float64(width)*scale)))
	thumbHeight := maxInt(1, int(math.Round(float64(height)*scale)))

	canvas := image.NewNRGBA(image.Rect(0, 0, thumbWidth, thumbHeight))
	if thumbWidth == width && thumbHeight == height {
		xdraw.Draw(canvas, canvas.Bounds(), src, bounds.Min, xdraw.Src)
	} else {
		xdraw.CatmullRom.Scale(canvas, canvas.Bounds(), src, bounds, xdraw.Src, nil)
	}

	var buf bytes.Buffer
	if err := webp.Encode(&buf, canvas, webp.Options{Quality: ThumbnailQuality, Method: ThumbnailMethod}); err != nil {
		return nil, fmt.Errorf("encode thumbnail: %w", err)
	}
	return &Result{
		Data:     buf.Bytes(),
		MimeType: "image/webp",
		Width:    thumbWidth,
		Height:   thumbHeight,
		Source:   info,
	}, nil
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
