package sheep

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"strings"
	"time"

	"github.com/google/uuid"
	"golang.org/x/sync/singleflight"

	"github.com/yusgsysh/sheep-manager/backend/ent"
	"github.com/yusgsysh/sheep-manager/backend/ent/sheep"
	"github.com/yusgsysh/sheep-manager/backend/ent/sheepphoto"
	"github.com/yusgsysh/sheep-manager/backend/internal/api"
	"github.com/yusgsysh/sheep-manager/backend/internal/audit"
	"github.com/yusgsysh/sheep-manager/backend/internal/database"
	"github.com/yusgsysh/sheep-manager/backend/internal/imaging"
	"github.com/yusgsysh/sheep-manager/backend/internal/storage"
)

const (
	// thumbnailWorkers bounds concurrent CPU-heavy thumbnail generation.
	thumbnailWorkers = 4
	// thumbnailFlowTimeout bounds one lazy generation flow, detached from the
	// request so a disconnecting client does not cancel work shared through
	// singleflight.
	thumbnailFlowTimeout = 60 * time.Second
)

// ErrPhotoNotFound is returned when a photo does not exist for the sheep.
var ErrPhotoNotFound = errors.New("photo not found")

// ErrInvalidImage is returned for uploads that are not acceptable images.
var ErrInvalidImage = errors.New("invalid image upload")

// PhotoService handles uploads, thumbnails, the current-photo flip and file
// access.
type PhotoService struct {
	client     *ent.Client
	store      storage.Store
	maxBytes   int64
	now        func() time.Time
	thumbGroup singleflight.Group
	thumbSlots chan struct{}
}

// NewPhotoService builds the photo service.
func NewPhotoService(client *ent.Client, store storage.Store, maxBytes int64) *PhotoService {
	return &PhotoService{
		client:     client,
		store:      store,
		maxBytes:   maxBytes,
		now:        time.Now,
		thumbSlots: make(chan struct{}, thumbnailWorkers),
	}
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

// Upload validates an image, stores the original plus a WebP thumbnail, and
// makes it the current photo in one database transaction. Files are removed
// again if the transaction fails.
func (s *PhotoService) Upload(ctx context.Context, actorID, sheepID, filename string, data []byte) (api.Photo, error) {
	id, err := uuid.Parse(sheepID)
	if err != nil {
		return api.Photo{}, ErrNotFound
	}
	if int64(len(data)) == 0 || int64(len(data)) > s.maxBytes {
		return api.Photo{}, ErrInvalidImage
	}
	thumb, err := imaging.Thumbnail(data, imaging.ThumbnailMaxEdge)
	if err != nil {
		return api.Photo{}, ErrInvalidImage
	}
	exists, err := s.client.Sheep.Query().Where(sheep.ID(id)).Exist(ctx)
	if err != nil {
		return api.Photo{}, fmt.Errorf("check sheep: %w", err)
	}
	if !exists {
		return api.Photo{}, ErrNotFound
	}

	photoID := uuid.New()
	key := fmt.Sprintf("sheep/%s/%s.%s", id, photoID, thumb.Source.Ext)
	thumbKey := thumbnailKeyFor(id, photoID)
	if err := s.store.Save(key, bytes.NewReader(data)); err != nil {
		return api.Photo{}, err
	}
	if err := s.store.Save(thumbKey, bytes.NewReader(thumb.Data)); err != nil {
		_ = s.store.Delete(key)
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
			SetID(photoID).
			SetSheepID(id).
			SetStorageKey(key).
			SetMimeType(thumb.Source.MimeType).
			SetFileSize(int64(len(data))).
			SetIsCurrent(true).
			SetUploadedAt(s.now().UTC()).
			SetThumbnailKey(thumbKey).
			SetThumbnailMimeType(thumb.MimeType).
			SetThumbnailFileSize(int64(len(thumb.Data))).
			SetThumbnailWidth(thumb.Width).
			SetThumbnailHeight(thumb.Height)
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
			"sheep_id":            id.String(),
			"storage_key":         key,
			"thumbnail_key":       thumbKey,
			"mime_type":           thumb.Source.MimeType,
			"file_size":           len(data),
			"thumbnail_file_size": len(thumb.Data),
			"thumbnail_width":     thumb.Width,
			"thumbnail_height":    thumb.Height,
		})
	})
	if err != nil {
		_ = s.store.Delete(key)
		_ = s.store.Delete(thumbKey)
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

// Delete removes a photo row and both stored files, promoting another photo if
// the deleted one was current.
func (s *PhotoService) Delete(ctx context.Context, actorID, sheepID, photoID string) error {
	sheepUUID, err := uuid.Parse(sheepID)
	if err != nil {
		return ErrNotFound
	}
	photoUUID, err := uuid.Parse(photoID)
	if err != nil {
		return ErrPhotoNotFound
	}
	var storageKey, thumbKey string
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
		thumbKey = photo.ThumbnailKey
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
			"sheep_id":      sheepID,
			"storage_key":   storageKey,
			"thumbnail_key": thumbKey,
		}, nil)
	})
	if err != nil {
		return err
	}
	if storageKey != "" {
		if err := s.store.Delete(storageKey); err != nil {
			return err
		}
	}
	if thumbKey != "" {
		if err := s.store.Delete(thumbKey); err != nil {
			return err
		}
	}
	return nil
}

// Open returns the original stored file and its metadata.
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
	return s.openOriginal(photo)
}

// OpenThumbnail returns the WebP thumbnail. Photos uploaded before thumbnails
// existed are generated lazily and written back to the row. If generation
// fails, the original is served instead so the UI keeps working.
func (s *PhotoService) OpenThumbnail(ctx context.Context, photoID string) (io.ReadCloser, string, int64, error) {
	id, err := uuid.Parse(photoID)
	if err != nil {
		return nil, "", 0, ErrPhotoNotFound
	}
	photo, err := s.client.SheepPhoto.Get(ctx, id)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, "", 0, ErrPhotoNotFound
		}
		return nil, "", 0, fmt.Errorf("load photo: %w", err)
	}
	if photo.ThumbnailKey != "" && photo.ThumbnailMimeType == "image/webp" {
		if file, err := s.store.Open(photo.ThumbnailKey); err == nil {
			return file, "image/webp", photo.ThumbnailFileSize, nil
		}
	}

	state, err := s.ensureThumbnail(ctx, photo)
	if err != nil {
		slog.Warn("thumbnail generation failed; serving original", "photo_id", photo.ID.String(), "error", err)
		file, _, openErr := s.openOriginal(photo)
		if openErr != nil {
			return nil, "", 0, openErr
		}
		return file, photo.MimeType, photo.FileSize, nil
	}
	file, err := s.store.Open(state.key)
	if err != nil {
		return nil, "", 0, fmt.Errorf("open thumbnail: %w", err)
	}
	return file, state.mime, state.size, nil
}

type thumbnailState struct {
	key  string
	mime string
	size int64
}

func (s *PhotoService) ensureThumbnail(ctx context.Context, photo *ent.SheepPhoto) (thumbnailState, error) {
	value, err, _ := s.thumbGroup.Do(photo.ID.String(), func() (any, error) {
		flowCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), thumbnailFlowTimeout)
		defer cancel()

		current, err := s.client.SheepPhoto.Get(flowCtx, photo.ID)
		if err != nil {
			return nil, err
		}
		oldKey := current.ThumbnailKey
		if oldKey != "" && current.ThumbnailMimeType == "image/webp" {
			if _, err := s.store.Open(oldKey); err == nil {
				return thumbnailState{
					key:  oldKey,
					mime: "image/webp",
					size: current.ThumbnailFileSize,
				}, nil
			}
		}

		select {
		case s.thumbSlots <- struct{}{}:
		case <-flowCtx.Done():
			return nil, flowCtx.Err()
		}
		defer func() { <-s.thumbSlots }()

		original, err := s.store.Open(current.StorageKey)
		if err != nil {
			return nil, fmt.Errorf("open original: %w", err)
		}
		defer original.Close()
		limit := s.maxBytes
		if limit <= 0 {
			limit = 8 << 20
		}
		data, err := io.ReadAll(io.LimitReader(original, limit+1))
		if err != nil {
			return nil, fmt.Errorf("read original: %w", err)
		}
		if int64(len(data)) > limit {
			return nil, fmt.Errorf("original exceeds the configured upload limit")
		}
		result, err := imaging.Thumbnail(data, imaging.ThumbnailMaxEdge)
		if err != nil {
			return nil, err
		}
		key := thumbnailKeyFor(current.SheepID, current.ID)
		if err := s.store.Save(key, bytes.NewReader(result.Data)); err != nil {
			return nil, err
		}
		if _, err := s.client.SheepPhoto.UpdateOneID(current.ID).
			SetThumbnailKey(key).
			SetThumbnailMimeType(result.MimeType).
			SetThumbnailFileSize(int64(len(result.Data))).
			SetThumbnailWidth(result.Width).
			SetThumbnailHeight(result.Height).
			Save(flowCtx); err != nil {
			_ = s.store.Delete(key)
			return nil, fmt.Errorf("save thumbnail metadata: %w", err)
		}
		// Replace the previous thumbnail format (e.g. the old JPEG thumbs).
		if oldKey != "" && oldKey != key {
			_ = s.store.Delete(oldKey)
		}
		return thumbnailState{key: key, mime: result.MimeType, size: int64(len(result.Data))}, nil
	})
	if err != nil {
		return thumbnailState{}, err
	}
	return value.(thumbnailState), nil
}

func (s *PhotoService) openOriginal(photo *ent.SheepPhoto) (io.ReadCloser, *ent.SheepPhoto, error) {
	file, err := s.store.Open(photo.StorageKey)
	if err != nil {
		return nil, nil, fmt.Errorf("open photo: %w", err)
	}
	return file, photo, nil
}

func thumbnailKeyFor(sheepID, photoID uuid.UUID) string {
	return fmt.Sprintf("sheep/%s/%s-thumb.webp", sheepID, photoID)
}
