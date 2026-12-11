// Package imaging validates uploaded images and produces small JPEG
// thumbnails. Thumbnails are encoded with the standard library so the service
// keeps its pure-Go, CGO-free build.
package imaging

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	_ "image/png"
	"math"
	"net/http"

	xdraw "golang.org/x/image/draw"
	_ "golang.org/x/image/webp"
)

const (
	// ThumbnailMaxEdge is the longest edge of a generated thumbnail.
	ThumbnailMaxEdge = 512
	// ThumbnailQuality is the JPEG quality used for thumbnails.
	ThumbnailQuality = 82
	// MaxSourcePixels bounds a single decode so a crafted header cannot make
	// the process allocate an enormous image.
	MaxSourcePixels = 40_000_000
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
	detected := http.DetectContentType(data)
	var ext, format string
	switch detected {
	case "image/jpeg":
		ext, format = "jpg", "jpeg"
	case "image/png":
		ext, format = "png", "png"
	case "image/webp":
		ext, format = "webp", "webp"
	default:
		return Info{}, ErrInvalidImage
	}
	cfg, decoded, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || decoded != format {
		return Info{}, ErrInvalidImage
	}
	if cfg.Width <= 0 || cfg.Height <= 0 ||
		cfg.Width > MaxSourceEdge || cfg.Height > MaxSourceEdge ||
		cfg.Width*cfg.Height > MaxSourcePixels {
		return Info{}, ErrInvalidImage
	}
	return Info{
		MimeType: detected,
		Ext:      ext,
		Format:   format,
		Width:    cfg.Width,
		Height:   cfg.Height,
	}, nil
}

// Decode validates and fully decodes an image. Callers should prefer
// Thumbnail, which validates before decoding.
func Decode(data []byte) (image.Image, Info, error) {
	info, err := Inspect(data)
	if err != nil {
		return nil, Info{}, err
	}
	src, format, err := image.Decode(bytes.NewReader(data))
	if err != nil || format != info.Format {
		return nil, Info{}, ErrInvalidImage
	}
	return src, info, nil
}

// Thumbnail decodes data and returns a JPEG thumbnail whose longest edge is at
// most maxEdge. Smaller images are not upscaled. Transparent pixels are
// composited onto white so JPEG encoding does not turn them black.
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

	canvas := image.NewRGBA(image.Rect(0, 0, thumbWidth, thumbHeight))
	background := image.NewUniform(color.White)
	xdraw.Draw(canvas, canvas.Bounds(), background, image.Point{}, xdraw.Src)
	if thumbWidth == width && thumbHeight == height {
		xdraw.Draw(canvas, canvas.Bounds(), src, bounds.Min, xdraw.Over)
	} else {
		xdraw.CatmullRom.Scale(canvas, canvas.Bounds(), src, bounds, xdraw.Over, nil)
	}

	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, canvas, &jpeg.Options{Quality: ThumbnailQuality}); err != nil {
		return nil, fmt.Errorf("encode thumbnail: %w", err)
	}
	return &Result{
		Data:     buf.Bytes(),
		MimeType: "image/jpeg",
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
