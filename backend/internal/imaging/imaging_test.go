package imaging

import (
	"bytes"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"testing"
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
	if result.MimeType != "image/jpeg" || result.Source.MimeType != "image/png" {
		t.Fatalf("mime types = %q / %q", result.MimeType, result.Source.MimeType)
	}
	decoded, err := jpeg.Decode(bytes.NewReader(result.Data))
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

func TestThumbnailCompositesTransparencyOnWhite(t *testing.T) {
	source := solidPNG(t, 200, 100, color.RGBA{}, true)
	result, err := Thumbnail(source, 100)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := jpeg.Decode(bytes.NewReader(result.Data))
	if err != nil {
		t.Fatal(err)
	}
	r, g, b, _ := decoded.At(10, 10).RGBA()
	if r < 0xf000 || g < 0xf000 || b < 0xf000 {
		t.Fatalf("transparent pixel became %04x/%04x/%04x, want near-white", r, g, b)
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
