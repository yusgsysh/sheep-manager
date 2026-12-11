// Package imaging validates uploaded images and produces small WebP
// thumbnails. Encoding uses github.com/gen2brain/webp, which borrows the system
// libwebp when present and otherwise falls back to a pure-Go WASM encoder, so
// the service keeps its CGO-free build.
package imaging

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"image"
	"image/color"
	_ "image/gif"
	_ "image/jpeg"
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
	width, height := cfg.Width, cfg.Height
	if format == "jpeg" {
		switch jpegOrientation(data) {
		case 5, 6, 7, 8:
			width, height = height, width
		}
	}
	return Info{
		MimeType: mimeType,
		Ext:      ext,
		Format:   format,
		Width:    width,
		Height:   height,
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
			AutoRotate:     true,
			FrameSizeLimit: MaxSourcePixels,
			Threads:        1,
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
	if format == "jpeg" {
		src = applyJPEGOrientation(src, jpegOrientation(data))
	}
	return src, info, nil
}

// jpegOrientation reads the first IFD0 EXIF orientation tag. It deliberately
// parses only the small metadata structure needed for rotation; malformed or
// absent EXIF is treated as the normal orientation.
func jpegOrientation(data []byte) int {
	if len(data) < 4 || data[0] != 0xff || data[1] != 0xd8 {
		return 1
	}
	for offset := 2; offset+1 < len(data); {
		if data[offset] != 0xff {
			return 1
		}
		for offset < len(data) && data[offset] == 0xff {
			offset++
		}
		if offset >= len(data) {
			return 1
		}
		marker := data[offset]
		offset++
		if marker == 0xd9 || marker == 0xda {
			return 1
		}
		// Standalone markers have no length field.
		if marker == 0x01 || (marker >= 0xd0 && marker <= 0xd8) {
			continue
		}
		if offset+2 > len(data) {
			return 1
		}
		segmentLen := int(binary.BigEndian.Uint16(data[offset : offset+2]))
		if segmentLen < 2 || offset+segmentLen > len(data) {
			return 1
		}
		if marker == 0xe1 && segmentLen >= 8 && string(data[offset+2:offset+8]) == "Exif\x00\x00" {
			return tiffOrientation(data[offset+8 : offset+segmentLen])
		}
		offset += segmentLen
	}
	return 1
}

func tiffOrientation(data []byte) int {
	if len(data) < 8 {
		return 1
	}
	var order binary.ByteOrder
	switch string(data[:2]) {
	case "II":
		order = binary.LittleEndian
	case "MM":
		order = binary.BigEndian
	default:
		return 1
	}
	if order.Uint16(data[2:4]) != 42 {
		return 1
	}
	ifd := int(order.Uint32(data[4:8]))
	if ifd < 8 || ifd+2 > len(data) {
		return 1
	}
	entries := int(order.Uint16(data[ifd : ifd+2]))
	for i := 0; i < entries; i++ {
		entry := ifd + 2 + i*12
		if entry+12 > len(data) {
			return 1
		}
		if order.Uint16(data[entry:entry+2]) != 0x0112 {
			continue
		}
		if order.Uint16(data[entry+2:entry+4]) != 3 || order.Uint32(data[entry+4:entry+8]) < 1 {
			return 1
		}
		orientation := int(order.Uint16(data[entry+8 : entry+10]))
		if orientation >= 1 && orientation <= 8 {
			return orientation
		}
		return 1
	}
	return 1
}

// orientedJPEG exposes EXIF orientation as a lazy image view. Thumbnail scaling
// reads only the output pixels, avoiding a second full-size allocation for
// high-resolution phone photos.
type orientedJPEG struct {
	src         image.Image
	orientation int
	bounds      image.Rectangle
}

func applyJPEGOrientation(src image.Image, orientation int) image.Image {
	if orientation < 2 || orientation > 8 {
		return src
	}
	bounds := src.Bounds()
	width, height := bounds.Dx(), bounds.Dy()
	if orientation >= 5 {
		width, height = height, width
	}
	return orientedJPEG{src: src, orientation: orientation, bounds: image.Rect(0, 0, width, height)}
}

func (o orientedJPEG) ColorModel() color.Model { return o.src.ColorModel() }
func (o orientedJPEG) Bounds() image.Rectangle { return o.bounds }
func (o orientedJPEG) At(x, y int) color.Color {
	sx, sy := orientedSourcePixel(x, y, o.src.Bounds().Dx(), o.src.Bounds().Dy(), o.orientation)
	return o.src.At(o.src.Bounds().Min.X+sx, o.src.Bounds().Min.Y+sy)
}

func orientedSourcePixel(x, y, width, height, orientation int) (int, int) {
	switch orientation {
	case 2:
		return width - 1 - x, y
	case 3:
		return width - 1 - x, height - 1 - y
	case 4:
		return x, height - 1 - y
	case 5:
		return y, x
	case 6:
		return y, height - 1 - x
	case 7:
		return width - 1 - y, height - 1 - x
	case 8:
		return width - 1 - y, x
	default:
		return x, y
	}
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
