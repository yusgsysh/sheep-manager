package imaging

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"testing"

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
