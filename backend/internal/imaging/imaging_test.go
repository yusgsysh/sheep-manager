package imaging

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/gif"
	"image/jpeg"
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

func TestJPEGEXIFOrientation(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 8, 8))
	colors := []color.RGBA{
		{R: 240, A: 255}, {G: 240, A: 255}, {B: 240, A: 255}, {R: 240, G: 240, A: 255},
	}
	for y := range 8 {
		for x := range 8 {
			src.Set(x, y, colors[(y/4)*2+x/4])
		}
	}
	var encoded bytes.Buffer
	if err := jpeg.Encode(&encoded, src, &jpeg.Options{Quality: 100}); err != nil {
		t.Fatal(err)
	}

	for orientation := 1; orientation <= 8; orientation++ {
		t.Run(string(rune('0'+orientation)), func(t *testing.T) {
			data := jpegWithEXIFOrientation(encoded.Bytes(), orientation)
			info, err := Inspect(data)
			if err != nil {
				t.Fatalf("Inspect JPEG: %v", err)
			}
			wantWidth, wantHeight := 8, 8
			if orientation >= 5 {
				wantWidth, wantHeight = 8, 8
			}
			if info.Width != wantWidth || info.Height != wantHeight {
				t.Fatalf("source = %dx%d, want %dx%d", info.Width, info.Height, wantWidth, wantHeight)
			}
			result, err := Thumbnail(data, 8)
			if err != nil {
				t.Fatalf("Thumbnail JPEG: %v", err)
			}
			if result.Width != 8 || result.Height != 8 {
				t.Fatalf("thumbnail = %dx%d, want 8x8", result.Width, result.Height)
			}
			decoded, err := webp.Decode(bytes.NewReader(result.Data))
			if err != nil {
				t.Fatal(err)
			}
			for _, point := range []struct{ x, y int }{{1, 1}, {6, 1}, {1, 6}, {6, 6}} {
				sx, sy := orientedSourcePixel(point.x, point.y, 8, 8, orientation)
				want := color.NRGBAModel.Convert(colors[(sy/4)*2+sx/4]).(color.NRGBA)
				got := color.NRGBAModel.Convert(decoded.At(point.x, point.y)).(color.NRGBA)
				if colorDistance(got, want) > 70 {
					t.Fatalf("pixel (%d,%d) = %+v, want source (%d,%d) color %+v", point.x, point.y, got, sx, sy, want)
				}
			}
		})
	}
}

func TestJPEGEXIFOrientationSwapsNonSquareDimensions(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 12, 5))
	var encoded bytes.Buffer
	if err := jpeg.Encode(&encoded, src, nil); err != nil {
		t.Fatal(err)
	}
	data := jpegWithEXIFOrientation(encoded.Bytes(), 6)
	info, err := Inspect(data)
	if err != nil {
		t.Fatal(err)
	}
	if info.Width != 5 || info.Height != 12 {
		t.Fatalf("source = %dx%d, want 5x12", info.Width, info.Height)
	}
	result, err := Thumbnail(data, 5)
	if err != nil {
		t.Fatal(err)
	}
	if result.Width != 2 || result.Height != 5 || result.Source.Width != 5 || result.Source.Height != 12 {
		t.Fatalf("oriented dimensions = %dx%d (source %dx%d)", result.Width, result.Height, result.Source.Width, result.Source.Height)
	}
}

func TestMalformedJPEGEXIFDefaultsToNormalOrientation(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 3, 2))
	var encoded bytes.Buffer
	if err := jpeg.Encode(&encoded, src, nil); err != nil {
		t.Fatal(err)
	}
	data := jpegWithEXIFOrientation(encoded.Bytes(), 99)
	if got := jpegOrientation(data); got != 1 {
		t.Fatalf("orientation = %d, want 1", got)
	}
	if _, err := Thumbnail(data, 3); err != nil {
		t.Fatalf("Thumbnail with invalid EXIF orientation: %v", err)
	}
}

func jpegWithEXIFOrientation(data []byte, orientation int) []byte {
	tiff := make([]byte, 26)
	binary.LittleEndian.PutUint16(tiff[0:2], 0x4949)
	binary.LittleEndian.PutUint16(tiff[2:4], 42)
	binary.LittleEndian.PutUint32(tiff[4:8], 8)
	binary.LittleEndian.PutUint16(tiff[8:10], 1)
	binary.LittleEndian.PutUint16(tiff[10:12], 0x0112)
	binary.LittleEndian.PutUint16(tiff[12:14], 3)
	binary.LittleEndian.PutUint32(tiff[14:18], 1)
	binary.LittleEndian.PutUint16(tiff[18:20], uint16(orientation))

	payload := append([]byte("Exif\x00\x00"), tiff...)
	out := make([]byte, 0, len(data)+len(payload)+4)
	out = append(out, data[:2]...)
	out = append(out, 0xff, 0xe1, byte((len(payload)+2)>>8), byte(len(payload)+2))
	out = append(out, payload...)
	out = append(out, data[2:]...)
	return out
}

func colorDistance(a, b color.NRGBA) int {
	delta := func(x, y uint8) int {
		if x > y {
			return int(x - y)
		}
		return int(y - x)
	}
	return delta(a.R, b.R) + delta(a.G, b.G) + delta(a.B, b.B)
}

func solidPNG(t *testing.T, width, height int, c color.Color, transparent bool) []byte {
	t.Helper()
	var img image.Image
	if transparent {
		img = image.NewNRGBA(image.Rect(0, 0, width, height))
	} else {
		rgba := image.NewRGBA(image.Rect(0, 0, width, height))
		for y := range height {
			for x := range width {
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
	for y := range 32 {
		for x := range 64 {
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
	for y := range 32 {
		for x := range 64 {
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
		{"jpeg", "jpeg", "image/jpeg", "jpg", func(buf *bytes.Buffer) error {
			return jpeg.Encode(buf, src, &jpeg.Options{Quality: 95})
		}},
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
