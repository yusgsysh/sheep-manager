package sheep

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	_ "golang.org/x/image/webp"

	"github.com/yusgsysh/sheep-manager/backend/ent"
	"github.com/yusgsysh/sheep-manager/backend/ent/sheep"
	"github.com/yusgsysh/sheep-manager/backend/ent/sheepphoto"
	"github.com/yusgsysh/sheep-manager/backend/internal/api"
	"github.com/yusgsysh/sheep-manager/backend/internal/audit"
	"github.com/yusgsysh/sheep-manager/backend/internal/database"
	"github.com/yusgsysh/sheep-manager/backend/internal/storage"
)

const maxImageDimension = 12000

// ErrPhotoNotFound is returned when a photo does not exist for the sheep.
var ErrPhotoNotFound = errors.New("photo not found")

// ErrInvalidImage is returned for uploads that are not acceptable images.
var ErrInvalidImage = errors.New("invalid image upload")

// PhotoService handles uploads, the current-photo flip and file access.
type PhotoService struct {
	client   *ent.Client
	store    storage.Store
	maxBytes int64
	now      func() time.Time
}

// NewPhotoService builds the photo service.
func NewPhotoService(client *ent.Client, store storage.Store, maxBytes int64) *PhotoService {
	return &PhotoService{client: client, store: store, maxBytes: maxBytes, now: time.Now}
}

// List returns every photo for a sheep, newest first.
func (s *PhotoService) List(ctx context.Context, sheepID string) ([]api.Photo, error) {
	id, err := uuid.Parse(sheepID)
	if err != nil {
		return nil, ErrNotFound
	}
	rows, err := s.client.SheepPhoto.Query().
		Where(sheepphoto.HasSheepWith(sheep.ID(id))).
		Order(ent.Desc(sheepphoto.FieldUploadedAt)).
		All(ctx)
	if err != nil {
		return nil, fmt.Errorf("list photos: %w", err)
	}
	out := make([]api.Photo, 0, len(rows))
	for _, row := range rows {
		out = append(out, toPhoto(row))
	}
	return out, nil
}

// Upload stores a validated image and makes it the current photo in one
// database transaction. The file is removed again if the transaction fails.
func (s *PhotoService) Upload(ctx context.Context, actorID, sheepID, filename string, data []byte) (api.Photo, error) {
	id, err := uuid.Parse(sheepID)
	if err != nil {
		return api.Photo{}, ErrNotFound
	}
	if int64(len(data)) == 0 || int64(len(data)) > s.maxBytes {
		return api.Photo{}, ErrInvalidImage
	}
	mimeType, ext, err := inspectImage(data)
	if err != nil {
		return api.Photo{}, err
	}
	exists, err := s.client.Sheep.Query().Where(sheep.ID(id)).Exist(ctx)
	if err != nil {
		return api.Photo{}, fmt.Errorf("check sheep: %w", err)
	}
	if !exists {
		return api.Photo{}, ErrNotFound
	}

	key := fmt.Sprintf("sheep/%s/%s.%s", id, uuid.NewString(), ext)
	if err := s.store.Save(key, bytes.NewReader(data)); err != nil {
		return api.Photo{}, err
	}

	var created *ent.SheepPhoto
	err = database.WithTx(ctx, s.client, func(tx *ent.Tx) error {
		if _, err := tx.SheepPhoto.Update().
			Where(sheepphoto.HasSheepWith(sheep.ID(id)), sheepphoto.IsCurrent(true)).
			SetIsCurrent(false).
			Save(ctx); err != nil {
			return fmt.Errorf("clear current photo: %w", err)
		}
		builder := tx.SheepPhoto.Create().
			SetSheepID(id).
			SetStorageKey(key).
			SetMimeType(mimeType).
			SetFileSize(int64(len(data))).
			SetIsCurrent(true).
			SetUploadedAt(s.now().UTC())
		if name := strings.TrimSpace(filename); name != "" {
			if len(name) > 255 {
				name = name[:255]
			}
			builder = builder.SetOriginalName(name)
		}
		row, err := builder.Save(ctx)
		if err != nil {
			return fmt.Errorf("create photo: %w", err)
		}
		created = row
		return audit.Record(ctx, tx, actorID, "photo.upload", "sheep_photo", row.ID.String(), nil, map[string]any{
			"sheep_id":    id.String(),
			"storage_key": key,
			"mime_type":   mimeType,
			"file_size":   len(data),
		})
	})
	if err != nil {
		_ = s.store.Delete(key)
		return api.Photo{}, err
	}
	return toPhoto(created), nil
}

// SetCurrent promotes an existing photo to current.
func (s *PhotoService) SetCurrent(ctx context.Context, actorID, sheepID, photoID string) error {
	sheepUUID, err := uuid.Parse(sheepID)
	if err != nil {
		return ErrNotFound
	}
	photoUUID, err := uuid.Parse(photoID)
	if err != nil {
		return ErrPhotoNotFound
	}
	return database.WithTx(ctx, s.client, func(tx *ent.Tx) error {
		photo, err := tx.SheepPhoto.Get(ctx, photoUUID)
		if err != nil {
			if ent.IsNotFound(err) {
				return ErrPhotoNotFound
			}
			return err
		}
		if photo.SheepID != sheepUUID {
			return ErrPhotoNotFound
		}
		if _, err := tx.SheepPhoto.Update().
			Where(sheepphoto.HasSheepWith(sheep.ID(sheepUUID)), sheepphoto.IsCurrent(true)).
			SetIsCurrent(false).
			Save(ctx); err != nil {
			return fmt.Errorf("clear current photo: %w", err)
		}
		if _, err := tx.SheepPhoto.UpdateOneID(photoUUID).SetIsCurrent(true).Save(ctx); err != nil {
			return fmt.Errorf("set current photo: %w", err)
		}
		return audit.Record(ctx, tx, actorID, "photo.set_current", "sheep_photo", photoID, nil, map[string]any{
			"sheep_id": sheepID,
		})
	})
}

// Delete removes a photo row, promotes another photo if needed, and deletes
// the stored file after the transaction commits.
func (s *PhotoService) Delete(ctx context.Context, actorID, sheepID, photoID string) error {
	sheepUUID, err := uuid.Parse(sheepID)
	if err != nil {
		return ErrNotFound
	}
	photoUUID, err := uuid.Parse(photoID)
	if err != nil {
		return ErrPhotoNotFound
	}
	var storageKey string
	err = database.WithTx(ctx, s.client, func(tx *ent.Tx) error {
		photo, err := tx.SheepPhoto.Get(ctx, photoUUID)
		if err != nil {
			if ent.IsNotFound(err) {
				return ErrPhotoNotFound
			}
			return err
		}
		if photo.SheepID != sheepUUID {
			return ErrPhotoNotFound
		}
		storageKey = photo.StorageKey
		if err := tx.SheepPhoto.DeleteOneID(photoUUID).Exec(ctx); err != nil {
			return fmt.Errorf("delete photo: %w", err)
		}
		if photo.IsCurrent {
			remaining, err := tx.SheepPhoto.Query().
				Where(sheepphoto.HasSheepWith(sheep.ID(sheepUUID))).
				Order(ent.Desc(sheepphoto.FieldUploadedAt)).
				First(ctx)
			if err == nil {
				if _, err := tx.SheepPhoto.UpdateOneID(remaining.ID).SetIsCurrent(true).Save(ctx); err != nil {
					return fmt.Errorf("promote photo: %w", err)
				}
			} else if !ent.IsNotFound(err) {
				return fmt.Errorf("lookup replacement photo: %w", err)
			}
		}
		return audit.Record(ctx, tx, actorID, "photo.delete", "sheep_photo", photoID, map[string]any{
			"sheep_id":    sheepID,
			"storage_key": storageKey,
		}, nil)
	})
	if err != nil {
		return err
	}
	return s.store.Delete(storageKey)
}

// Open returns the stored file and its metadata for an authenticated request.
func (s *PhotoService) Open(ctx context.Context, photoID string) (io.ReadCloser, *ent.SheepPhoto, error) {
	id, err := uuid.Parse(photoID)
	if err != nil {
		return nil, nil, ErrPhotoNotFound
	}
	photo, err := s.client.SheepPhoto.Get(ctx, id)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, nil, ErrPhotoNotFound
		}
		return nil, nil, fmt.Errorf("load photo: %w", err)
	}
	file, err := s.store.Open(photo.StorageKey)
	if err != nil {
		return nil, nil, fmt.Errorf("open photo: %w", err)
	}
	return file, photo, nil
}

func inspectImage(data []byte) (mimeType, ext string, err error) {
	detected := http.DetectContentType(data)
	var format string
	switch detected {
	case "image/jpeg":
		ext, format = "jpg", "jpeg"
	case "image/png":
		ext, format = "png", "png"
	case "image/webp":
		ext, format = "webp", "webp"
	default:
		return "", "", ErrInvalidImage
	}
	cfg, decoded, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || decoded != format {
		return "", "", ErrInvalidImage
	}
	if cfg.Width <= 0 || cfg.Height <= 0 || cfg.Width > maxImageDimension || cfg.Height > maxImageDimension {
		return "", "", ErrInvalidImage
	}
	return detected, ext, nil
}
