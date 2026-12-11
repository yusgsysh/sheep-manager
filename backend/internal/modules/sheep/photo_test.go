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
	"os"
	"strings"
	"testing"
	"time"

	"github.com/gen2brain/h265/heic"
	"github.com/google/uuid"

	entSheep "github.com/yusgsysh/sheep-manager/backend/ent/sheep"
	"github.com/yusgsysh/sheep-manager/backend/internal/modules/sheep"
	"github.com/yusgsysh/sheep-manager/backend/internal/storage"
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
	cachedFile, _, _, cacheControl, err := photos.OpenThumbnailWithCache(ctx, first.ID)
	if err != nil {
		t.Fatal(err)
	}
	cachedFile.Close()
	if cacheControl != "private, max-age=31536000, immutable" {
		t.Fatalf("thumbnail Cache-Control = %q", cacheControl)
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
	for y := range 32 {
		for x := range 64 {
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
	if photo.ThumbnailWidth != 64 || photo.ThumbnailHeight != 32 {
		t.Fatalf("thumbnail dimensions = %dx%d, want 64x32", photo.ThumbnailWidth, photo.ThumbnailHeight)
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

func TestUploadChecksSheepBeforeDecoding(t *testing.T) {
	ctx := context.Background()
	_, _, photos := newService(t)
	_, err := photos.Upload(ctx, "", uuid.NewString(), "missing.jpg", []byte("not an image"))
	if !errors.Is(err, sheep.ErrNotFound) {
		t.Fatalf("Upload unknown sheep = %v, want ErrNotFound before decode", err)
	}
}

func TestDeleteRetriesPendingFileCleanup(t *testing.T) {
	ctx := context.Background()
	client, _ := testutil.Client(t)
	local, err := storage.NewLocal(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	store := &flakyDeleteStore{Store: local}
	photos := sheep.NewPhotoService(client, store, 2<<20)
	row := testutil.Sheep(t, client, "SHEEP-020", "删除羊", entSheep.SexFemale, entSheep.StatusActive)
	photo, err := photos.Upload(ctx, "", row.ID.String(), "photo.png", encodePNG(t))
	if err != nil {
		t.Fatal(err)
	}
	stored, err := client.SheepPhoto.Get(ctx, uuid.MustParse(photo.ID))
	if err != nil {
		t.Fatal(err)
	}
	store.failKey = stored.StorageKey

	if err := photos.Delete(ctx, "", row.ID.String(), photo.ID); err == nil {
		t.Fatal("Delete with failing storage succeeded, want retryable error")
	}
	if _, err := client.SheepPhoto.Get(ctx, stored.ID); err == nil {
		t.Fatal("photo row still exists after committed delete")
	}
	if file, err := local.Open(stored.StorageKey); err != nil {
		t.Fatalf("original file should remain queued after failure: %v", err)
	} else {
		file.Close()
	}

	if err := photos.Delete(ctx, "", row.ID.String(), photo.ID); err != nil {
		t.Fatalf("retry Delete: %v", err)
	}
	if _, err := local.Open(stored.StorageKey); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("original file after retry = %v, want not exist", err)
	}
	if _, err := local.Open(stored.ThumbnailKey); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("thumbnail after retry = %v, want not exist", err)
	}
}

func TestPhotoServiceRecoversPendingDeletesOnStartup(t *testing.T) {
	ctx := context.Background()
	client, _ := testutil.Client(t)
	local, err := storage.NewLocal(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	store := &flakyDeleteStore{Store: local}
	photos := sheep.NewPhotoService(client, store, 2<<20)
	row := testutil.Sheep(t, client, "SHEEP-021", "启动清理羊", entSheep.SexFemale, entSheep.StatusActive)
	photo, err := photos.Upload(ctx, "", row.ID.String(), "photo.png", encodePNG(t))
	if err != nil {
		t.Fatal(err)
	}
	stored, err := client.SheepPhoto.Get(ctx, uuid.MustParse(photo.ID))
	if err != nil {
		t.Fatal(err)
	}
	store.failKey = stored.ThumbnailKey
	if err := photos.Delete(ctx, "", row.ID.String(), photo.ID); err == nil {
		t.Fatal("Delete with failing thumbnail storage succeeded")
	}

	// A new service represents a process restart and must drain the durable
	// queue before serving requests.
	_ = sheep.NewPhotoService(client, local, 2<<20)
	if _, err := local.Open(stored.StorageKey); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("original after startup cleanup = %v, want not exist", err)
	}
	if _, err := local.Open(stored.ThumbnailKey); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("thumbnail after startup cleanup = %v, want not exist", err)
	}
}

func TestStartupReconcilesOrphanedUploadFiles(t *testing.T) {
	ctx := context.Background()
	client, _ := testutil.Client(t)
	local, err := storage.NewLocal(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	photos := sheep.NewPhotoService(client, local, 2<<20)
	row := testutil.Sheep(t, client, "SHEEP-023", "孤儿文件羊", entSheep.SexFemale, entSheep.StatusActive)
	photo, err := photos.Upload(ctx, "", row.ID.String(), "photo.png", encodePNG(t))
	if err != nil {
		t.Fatal(err)
	}
	stored, err := client.SheepPhoto.Get(ctx, uuid.MustParse(photo.ID))
	if err != nil {
		t.Fatal(err)
	}
	if err := local.Save("sheep/interrupted-upload.tmp", strings.NewReader("partial")); err != nil {
		t.Fatal(err)
	}

	_ = sheep.NewPhotoService(client, local, 2<<20)
	if _, err := local.Open("sheep/interrupted-upload.tmp"); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("orphaned upload after startup = %v, want not exist", err)
	}
	file, err := local.Open(stored.StorageKey)
	if err != nil {
		t.Fatalf("referenced original was removed: %v", err)
	}
	file.Close()
}

func TestThumbnailCachePolicyDistinguishesOriginalFallback(t *testing.T) {
	ctx := context.Background()
	client, _ := testutil.Client(t)
	local, err := storage.NewLocal(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	photos := sheep.NewPhotoService(client, local, 2<<20)
	row := testutil.Sheep(t, client, "SHEEP-022", "回退羊", entSheep.SexFemale, entSheep.StatusActive)
	key := "sheep/" + row.ID.String() + "/invalid.jpg"
	if err := local.Save(key, strings.NewReader("not a jpeg")); err != nil {
		t.Fatal(err)
	}
	photo, err := client.SheepPhoto.Create().
		SetSheepID(row.ID).
		SetStorageKey(key).
		SetMimeType("image/jpeg").
		SetFileSize(int64(len("not a jpeg"))).
		SetUploadedAt(time.Now().UTC()).
		Save(ctx)
	if err != nil {
		t.Fatal(err)
	}
	file, mimeType, size, cacheControl, err := photos.OpenThumbnailWithCache(ctx, photo.ID.String())
	if err != nil {
		t.Fatal(err)
	}
	data, err := io.ReadAll(file)
	file.Close()
	if err != nil {
		t.Fatal(err)
	}
	if mimeType != "image/jpeg" || size != int64(len(data)) || string(data) != "not a jpeg" {
		t.Fatalf("fallback = %q %d %q", mimeType, size, data)
	}
	if cacheControl != "private, no-cache" {
		t.Fatalf("fallback Cache-Control = %q, want private, no-cache", cacheControl)
	}
}

type flakyDeleteStore struct {
	storage.Store
	failKey string
}

func (s *flakyDeleteStore) Delete(key string) error {
	if key != "" && key == s.failKey {
		s.failKey = ""
		return errors.New("injected delete failure")
	}
	return s.Store.Delete(key)
}

func encodePNG(t *testing.T) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 4, 4))
	for y := range 4 {
		for x := range 4 {
			img.Set(x, y, color.RGBA{R: 30, G: 120, B: 60, A: 255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}
