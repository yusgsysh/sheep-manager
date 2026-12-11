package imaging

import (
	"bytes"
	"image"
	"image/color"
	"image/gif"
	"image/png"
	"testing"

	"github.com/gen2brain/h265/heic"
	"golang.org/x/image/bmp"
	"golang.org/x/image/tiff"
	"golang.org/x/image/webp"
)

func TestThumbnailScalesDownAndPreservesAspect(t *testing.T) {
	source := solidPNG(t, 800, 600, color.RGBA{R: 30, G: 120, B: 60, A: 255}, false)
	result, err := Thumbnail(source, 512)
	if err != nil {
		t.Fatalf("Thumbnail: %v", err)
	}
	if result.Width != 512 || result.Height != 384 {
		t.Fatalf("thumbnail = %dx%d, want 512x384", result.Width, result.Height)
	}
	if result.MimeType != "image/webp" || result.Source.MimeType != "image/png" {
		t.Fatalf("mime types = %q / %q", result.MimeType, result.Source.MimeType)
	}
	decoded, err := webp.Decode(bytes.NewReader(result.Data))
	if err != nil {
		t.Fatalf("decode thumbnail: %v", err)
	}
	if decoded.Bounds().Dx() != 512 || decoded.Bounds().Dy() != 384 {
		t.Fatalf("decoded = %v", decoded.Bounds())
	}
}

func TestThumbnailDoesNotUpscale(t *testing.T) {
	source := solidPNG(t, 120, 80, color.RGBA{R: 200, G: 40, B: 40, A: 255}, false)
	result, err := Thumbnail(source, 512)
	if err != nil {
		t.Fatal(err)
	}
	if result.Width != 120 || result.Height != 80 {
		t.Fatalf("thumbnail = %dx%d, want original 120x80", result.Width, result.Height)
	}
}

func TestThumbnailPreservesTransparency(t *testing.T) {
	source := solidPNG(t, 200, 100, color.RGBA{}, true)
	result, err := Thumbnail(source, 100)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := webp.Decode(bytes.NewReader(result.Data))
	if err != nil {
		t.Fatal(err)
	}
	_, _, _, a := decoded.At(10, 10).RGBA()
	if a != 0 {
		t.Fatalf("transparent pixel alpha = %04x, want 0", a)
	}
}

func TestInspectRejectsInvalidImages(t *testing.T) {
	for _, data := range [][]byte{nil, []byte("not an image"), []byte("\x89PNG\r\n\x1a\n")} {
		if _, err := Inspect(data); err == nil {
			t.Errorf("Inspect(%q) accepted invalid data", data)
		}
	}
}

func solidPNG(t *testing.T, width, height int, c color.Color, transparent bool) []byte {
	t.Helper()
	var img image.Image
	if transparent {
		img = image.NewNRGBA(image.Rect(0, 0, width, height))
	} else {
		rgba := image.NewRGBA(image.Rect(0, 0, width, height))
		for y := 0; y < height; y++ {
			for x := 0; x < width; x++ {
				rgba.Set(x, y, c)
			}
		}
		img = rgba
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestInspectAndThumbnailSupportHEIC(t *testing.T) {
	src := image.NewNRGBA(image.Rect(0, 0, 64, 32))
	for y := 0; y < 32; y++ {
		for x := 0; x < 64; x++ {
			src.SetNRGBA(x, y, color.NRGBA{R: uint8(x * 3), G: uint8(y * 5), B: 120, A: 255})
		}
	}
	var buf bytes.Buffer
	if err := heic.Encode(&buf, src, heic.EncodeOptions{Quality: 90}); err != nil {
		t.Fatalf("encode HEIC: %v", err)
	}
	info, err := Inspect(buf.Bytes())
	if err != nil {
		t.Fatalf("Inspect HEIC: %v", err)
	}
	if info.Format != "heic" || info.MimeType != "image/heic" || info.Ext != "heic" {
		t.Fatalf("info = %+v, want heic/image/heic/heic", info)
	}
	if info.Width != 64 || info.Height != 32 {
		t.Fatalf("source dimensions = %dx%d, want 64x32", info.Width, info.Height)
	}
	result, err := Thumbnail(buf.Bytes(), 32)
	if err != nil {
		t.Fatalf("Thumbnail HEIC: %v", err)
	}
	if result.Source.MimeType != "image/heic" || result.MimeType != "image/webp" {
		t.Fatalf("thumbnail mime = %q / %q", result.Source.MimeType, result.MimeType)
	}
	if result.Width != 32 || result.Height != 16 {
		t.Fatalf("thumbnail size = %dx%d, want 32x16", result.Width, result.Height)
	}
}

func TestInspectAndThumbnailSupportMultipleFormats(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 64, 32))
	for y := 0; y < 32; y++ {
		for x := 0; x < 64; x++ {
			src.Set(x, y, color.RGBA{R: uint8(x * 3), G: uint8(y * 5), B: 120, A: 255})
		}
	}
	cases := []struct {
		name   string
		format string
		mime   string
		ext    string
		encode func(*bytes.Buffer) error
	}{
		{"gif", "gif", "image/gif", "gif", func(buf *bytes.Buffer) error {
			return gif.Encode(buf, src, nil)
		}},
		{"bmp", "bmp", "image/bmp", "bmp", func(buf *bytes.Buffer) error {
			return bmp.Encode(buf, src)
		}},
		{"tiff", "tiff", "image/tiff", "tiff", func(buf *bytes.Buffer) error {
			return tiff.Encode(buf, src, nil)
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var buf bytes.Buffer
			if err := tc.encode(&buf); err != nil {
				t.Fatalf("encode %s: %v", tc.name, err)
			}
			info, err := Inspect(buf.Bytes())
			if err != nil {
				t.Fatalf("Inspect %s: %v", tc.name, err)
			}
			if info.Format != tc.format || info.MimeType != tc.mime || info.Ext != tc.ext {
				t.Fatalf("info = %+v, want %s/%s/%s", info, tc.format, tc.mime, tc.ext)
			}
			result, err := Thumbnail(buf.Bytes(), 32)
			if err != nil {
				t.Fatalf("Thumbnail %s: %v", tc.name, err)
			}
			if result.Source.MimeType != tc.mime || result.MimeType != "image/webp" {
				t.Fatalf("thumbnail mime = %q / %q", result.MimeType, result.Source.MimeType)
			}
			if result.Width != 32 || result.Height != 16 {
				t.Fatalf("thumbnail size = %dx%d, want 32x16", result.Width, result.Height)
			}
		})
	}
}
