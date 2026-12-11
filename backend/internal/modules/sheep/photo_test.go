package sheep_test

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/color"
	"image/png"
	"io"
	"net/http"
	"testing"

	"github.com/gen2brain/h265/heic"
	"github.com/google/uuid"

	entSheep "github.com/yusgsysh/sheep-manager/backend/ent/sheep"
	"github.com/yusgsysh/sheep-manager/backend/internal/modules/sheep"
	"github.com/yusgsysh/sheep-manager/backend/internal/testutil"
)

func TestPhotoLifecycle(t *testing.T) {
	ctx := context.Background()
	client, _, photos := newService(t)
	row := testutil.Sheep(t, client, "SHEEP-010", "拍照羊", entSheep.SexFemale, entSheep.StatusActive)
	pngBytes := encodePNG(t)

	if _, err := photos.Upload(ctx, "", row.ID.String(), "bad.jpg", []byte("not an image")); !errors.Is(err, sheep.ErrInvalidImage) {
		t.Fatalf("invalid image upload = %v", err)
	}

	first, err := photos.Upload(ctx, "", row.ID.String(), "first.png", pngBytes)
	if err != nil {
		t.Fatalf("first upload: %v", err)
	}
	if !first.IsCurrent || first.MimeType != "image/png" {
		t.Fatalf("first photo = %+v", first)
	}
	if first.ThumbnailURL == "" || first.ThumbnailWidth != 4 || first.ThumbnailHeight != 4 {
		t.Fatalf("thumbnail metadata = %+v", first)
	}

	row1, err := client.SheepPhoto.Get(ctx, uuid.MustParse(first.ID))
	if err != nil {
		t.Fatal(err)
	}
	if row1.ThumbnailKey == "" || row1.ThumbnailMimeType != "image/webp" || row1.ThumbnailFileSize == 0 {
		t.Fatalf("stored thumbnail = key %q mime %q size %d", row1.ThumbnailKey, row1.ThumbnailMimeType, row1.ThumbnailFileSize)
	}
	thumbFile, thumbMime, thumbSize, err := photos.OpenThumbnail(ctx, first.ID)
	if err != nil {
		t.Fatalf("OpenThumbnail: %v", err)
	}
	thumbBytes, err := io.ReadAll(thumbFile)
	thumbFile.Close()
	if err != nil {
		t.Fatal(err)
	}
	if thumbMime != "image/webp" || http.DetectContentType(thumbBytes) != "image/webp" {
		t.Fatalf("thumbnail mime = %q / %q", thumbMime, http.DetectContentType(thumbBytes))
	}
	if thumbSize != int64(len(thumbBytes)) || len(thumbBytes) == 0 {
		t.Fatalf("thumbnail size = %d, bytes = %d", thumbSize, len(thumbBytes))
	}

	// Photos uploaded before thumbnails existed are backfilled lazily.
	if _, err := client.SheepPhoto.UpdateOneID(row1.ID).
		ClearThumbnailKey().
		ClearThumbnailMimeType().
		ClearThumbnailFileSize().
		ClearThumbnailWidth().
		ClearThumbnailHeight().
		Save(ctx); err != nil {
		t.Fatalf("clear thumbnail metadata: %v", err)
	}
	backfilled, backfillMime, _, err := photos.OpenThumbnail(ctx, first.ID)
	if err != nil {
		t.Fatalf("lazy OpenThumbnail: %v", err)
	}
	backfilledBytes, _ := io.ReadAll(backfilled)
	backfilled.Close()
	if backfillMime != "image/webp" || http.DetectContentType(backfilledBytes) != "image/webp" {
		t.Fatalf("backfilled thumbnail mime = %q", backfillMime)
	}
	row1, err = client.SheepPhoto.Get(ctx, uuid.MustParse(first.ID))
	if err != nil {
		t.Fatal(err)
	}
	if row1.ThumbnailKey == "" || row1.ThumbnailWidth != 4 {
		t.Fatalf("thumbnail metadata was not persisted: %+v", row1)
	}

	second, err := photos.Upload(ctx, "", row.ID.String(), "second.png", pngBytes)
	if err != nil {
		t.Fatalf("second upload: %v", err)
	}
	list, err := photos.List(ctx, row.ID.String())
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 2 {
		t.Fatalf("photos = %d, want 2", len(list))
	}
	current := 0
	for _, photo := range list {
		if photo.IsCurrent {
			current++
			if photo.ID != second.ID {
				t.Fatalf("current photo = %s, want newest %s", photo.ID, second.ID)
			}
		}
	}
	if current != 1 {
		t.Fatalf("current photos = %d, want exactly 1", current)
	}

	if err := photos.SetCurrent(ctx, "", row.ID.String(), first.ID); err != nil {
		t.Fatalf("SetCurrent: %v", err)
	}
	list, _ = photos.List(ctx, row.ID.String())
	for _, photo := range list {
		if photo.IsCurrent != (photo.ID == first.ID) {
			t.Fatalf("photo %s current=%v after SetCurrent", photo.ID, photo.IsCurrent)
		}
	}

	if err := photos.Delete(ctx, "", row.ID.String(), first.ID); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	list, _ = photos.List(ctx, row.ID.String())
	if len(list) != 1 || list[0].ID != second.ID || !list[0].IsCurrent {
		t.Fatalf("after deleting current photo, list = %+v", list)
	}

	// A photo id from another sheep must not be usable.
	other := testutil.Sheep(t, client, "SHEEP-011", "", entSheep.SexMale, entSheep.StatusActive)
	if err := photos.Delete(ctx, "", other.ID.String(), second.ID); !errors.Is(err, sheep.ErrPhotoNotFound) {
		t.Fatalf("cross-sheep delete = %v", err)
	}
}

func TestUploadHEICPhoto(t *testing.T) {
	ctx := context.Background()
	client, _, photos := newService(t)
	row := testutil.Sheep(t, client, "SHEEP-012", "苹果照片", entSheep.SexFemale, entSheep.StatusActive)

	img := image.NewRGBA(image.Rect(0, 0, 64, 32))
	for y := 0; y < 32; y++ {
		for x := 0; x < 64; x++ {
			img.Set(x, y, color.RGBA{R: uint8(x * 3), G: uint8(y * 5), B: 120, A: 255})
		}
	}
	var data bytes.Buffer
	if err := heic.Encode(&data, img, heic.EncodeOptions{Quality: 90}); err != nil {
		t.Fatalf("encode HEIC: %v", err)
	}
	photo, err := photos.Upload(ctx, "", row.ID.String(), "IMG_0001.HEIC", data.Bytes())
	if err != nil {
		t.Fatalf("upload HEIC: %v", err)
	}
	if photo.MimeType != "image/heic" || !photo.IsCurrent {
		t.Fatalf("photo = %+v", photo)
	}
	if photo.ThumbnailWidth != 32 || photo.ThumbnailHeight != 16 {
		t.Fatalf("thumbnail dimensions = %dx%d, want 32x16", photo.ThumbnailWidth, photo.ThumbnailHeight)
	}
	original, _, err := photos.Open(ctx, photo.ID)
	if err != nil {
		t.Fatalf("open original: %v", err)
	}
	stored, err := io.ReadAll(original)
	original.Close()
	if err != nil {
		t.Fatalf("read original: %v", err)
	}
	if !bytes.Equal(stored, data.Bytes()) {
		t.Fatal("stored HEIC original differs from uploaded bytes")
	}
}

func encodePNG(t *testing.T) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 4, 4))
	for y := 0; y < 4; y++ {
		for x := 0; x < 4; x++ {
			img.Set(x, y, color.RGBA{R: 30, G: 120, B: 60, A: 255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}
