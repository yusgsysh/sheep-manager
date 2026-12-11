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
	"github.com/yusgsysh/sheep-manager/backend/ent/appsetting"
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
	// deletionCleanupTimeout bounds startup recovery of the durable deletion
	// queue. Failed keys remain queued for a later request or startup.
	deletionCleanupTimeout = 10 * time.Second
	photoDeleteKeyPrefix   = "system.photo_delete."
	thumbnailCacheControl  = "private, max-age=31536000, immutable"
	fallbackCacheControl   = "private, no-cache"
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
	s := &PhotoService{
		client:     client,
		store:      store,
		maxBytes:   maxBytes,
		now:        time.Now,
		thumbSlots: make(chan struct{}, thumbnailWorkers),
	}
	// Recover file cleanup interrupted by a crash or a previous storage error.
	// The queue is transactional with the photo row deletion, so startup never
	// removes files belonging to a photo that still exists.
	ctx, cancel := context.WithTimeout(context.Background(), deletionCleanupTimeout)
	defer cancel()
	if err := s.cleanupPendingDeletes(ctx); err != nil {
		slog.Warn("recover pending photo deletions", "error", err)
	}
	if err := s.reconcileOrphanedFiles(ctx); err != nil {
		slog.Warn("reconcile orphaned photo files", "error", err)
	}
	return s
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
	// Reject unknown sheep before spending CPU on a full image decode.
	exists, err := s.client.Sheep.Query().Where(sheep.ID(id)).Exist(ctx)
	if err != nil {
		return api.Photo{}, fmt.Errorf("check sheep: %w", err)
	}
	if !exists {
		return api.Photo{}, ErrNotFound
	}
	if err := s.acquireThumbnailSlot(ctx); err != nil {
		return api.Photo{}, err
	}
	defer s.releaseThumbnailSlot()
	thumb, err := imaging.Thumbnail(data, imaging.ThumbnailMaxEdge)
	if err != nil {
		return api.Photo{}, ErrInvalidImage
	}

	photoID := uuid.New()
	key := fmt.Sprintf("sheep/%s/%s.%s", id, photoID, thumb.Source.Ext)
	thumbKey := thumbnailKeyFor(id, photoID)
	if err := s.store.Save(key, bytes.NewReader(data)); err != nil {
		return api.Photo{}, err
	}
	if err := s.store.Save(thumbKey, bytes.NewReader(thumb.Data)); err != nil {
		s.deleteFileBestEffort(key)
		return api.Photo{}, err
	}

	var created *ent.SheepPhoto
	err = database.WithTx(ctx, s.client, func(tx *ent.Tx) error {
		exists, err := tx.Sheep.Query().Where(sheep.ID(id)).Exist(ctx)
		if err != nil {
			return fmt.Errorf("recheck sheep: %w", err)
		}
		if !exists {
			return ErrNotFound
		}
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
		s.deleteFileBestEffort(key)
		s.deleteFileBestEffort(thumbKey)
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

// Delete removes a photo row and durably queues both stored files for deletion,
// promoting another photo if the deleted one was current. The queue marker is
// written in the same transaction as the row deletion. File failures therefore
// leave a retryable marker rather than an untracked orphan, and the same DELETE
// can be repeated safely after a transient storage error.
func (s *PhotoService) Delete(ctx context.Context, actorID, sheepID, photoID string) error {
	sheepUUID, err := uuid.Parse(sheepID)
	if err != nil {
		return ErrNotFound
	}
	photoUUID, err := uuid.Parse(photoID)
	if err != nil {
		return ErrPhotoNotFound
	}
	markerKey := photoDeleteKey(photoUUID)

	// A previous attempt committed the row deletion but could not remove every
	// file. Retrying the same request resumes that cleanup.
	pending, err := s.client.AppSetting.Query().Where(appsetting.KeyEQ(markerKey)).Only(ctx)
	if err == nil {
		if pending.Value["sheep_id"] != sheepUUID.String() {
			return ErrPhotoNotFound
		}
		return s.completePendingDelete(ctx, markerKey)
	}
	if !ent.IsNotFound(err) {
		return fmt.Errorf("load pending photo deletion: %w", err)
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
		if _, err := tx.AppSetting.Create().
			SetKey(markerKey).
			SetValue(map[string]any{
				"sheep_id":      sheepUUID.String(),
				"storage_key":   storageKey,
				"thumbnail_key": thumbKey,
			}).
			Save(ctx); err != nil {
			return fmt.Errorf("queue photo deletion: %w", err)
		}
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
	return s.completePendingDelete(ctx, markerKey)
}

func (s *PhotoService) completePendingDelete(ctx context.Context, markerKey string) error {
	marker, err := s.client.AppSetting.Query().Where(appsetting.KeyEQ(markerKey)).Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil
		}
		return fmt.Errorf("load pending photo deletion: %w", err)
	}
	for _, field := range []string{"storage_key", "thumbnail_key"} {
		key, _ := marker.Value[field].(string)
		if key == "" {
			continue
		}
		if err := s.store.Delete(key); err != nil {
			return fmt.Errorf("delete queued photo file: %w", err)
		}
	}
	if err := s.client.AppSetting.DeleteOneID(marker.ID).Exec(ctx); err != nil && !ent.IsNotFound(err) {
		return fmt.Errorf("finish photo deletion: %w", err)
	}
	return nil
}

func (s *PhotoService) cleanupPendingDeletes(ctx context.Context) error {
	markers, err := s.client.AppSetting.Query().
		Where(appsetting.KeyHasPrefix(photoDeleteKeyPrefix)).
		All(ctx)
	if err != nil {
		return fmt.Errorf("list pending photo deletions: %w", err)
	}
	var errs []error
	for _, marker := range markers {
		if err := s.completePendingDelete(ctx, marker.Key); err != nil {
			errs = append(errs, fmt.Errorf("recover %s: %w", marker.Key, err))
		}
	}
	return errors.Join(errs...)
}

func photoDeleteKey(photoID uuid.UUID) string {
	return photoDeleteKeyPrefix + photoID.String()
}

// reconcileOrphanedFiles removes objects that have no database reference. It
// runs before the HTTP server starts, so no in-flight upload can be mistaken for
// an orphan. Stores that cannot enumerate objects simply skip this recovery.
func (s *PhotoService) reconcileOrphanedFiles(ctx context.Context) error {
	lister, ok := s.store.(interface{ List() ([]string, error) })
	if !ok {
		return nil
	}
	rows, err := s.client.SheepPhoto.Query().
		Select(sheepphoto.FieldStorageKey, sheepphoto.FieldThumbnailKey).
		All(ctx)
	if err != nil {
		return fmt.Errorf("list referenced photo files: %w", err)
	}
	referenced := make(map[string]struct{}, len(rows)*2)
	for _, row := range rows {
		if row.StorageKey != "" {
			referenced[row.StorageKey] = struct{}{}
		}
		if row.ThumbnailKey != "" {
			referenced[row.ThumbnailKey] = struct{}{}
		}
	}
	keys, err := lister.List()
	if err != nil {
		return err
	}
	var errs []error
	for _, key := range keys {
		if _, ok := referenced[key]; ok {
			continue
		}
		if err := s.store.Delete(key); err != nil {
			errs = append(errs, fmt.Errorf("delete orphan %s: %w", key, err))
		}
	}
	return errors.Join(errs...)
}

func (s *PhotoService) deleteFileBestEffort(key string) {
	if key == "" {
		return
	}
	if err := s.store.Delete(key); err != nil {
		slog.Warn("cleanup photo file", "key", key, "error", err)
	}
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
	file, mimeType, size, _, err := s.OpenThumbnailWithCache(ctx, photoID)
	return file, mimeType, size, err
}

// OpenThumbnailWithCache also reports the cache policy. A generated WebP is
// immutable, but an original served as a fallback may be replaced by a real
// thumbnail on the next request and must not be cached for a year.
func (s *PhotoService) OpenThumbnailWithCache(ctx context.Context, photoID string) (io.ReadCloser, string, int64, string, error) {
	id, err := uuid.Parse(photoID)
	if err != nil {
		return nil, "", 0, "", ErrPhotoNotFound
	}
	photo, err := s.client.SheepPhoto.Get(ctx, id)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, "", 0, "", ErrPhotoNotFound
		}
		return nil, "", 0, "", fmt.Errorf("load photo: %w", err)
	}
	if photo.ThumbnailKey != "" && photo.ThumbnailMimeType == "image/webp" {
		if file, err := s.store.Open(photo.ThumbnailKey); err == nil {
			return file, "image/webp", photo.ThumbnailFileSize, thumbnailCacheControl, nil
		}
	}

	state, err := s.ensureThumbnail(ctx, photo)
	if err != nil {
		slog.Warn("thumbnail generation failed; serving original", "photo_id", photo.ID.String(), "error", err)
		file, _, openErr := s.openOriginal(photo)
		if openErr != nil {
			return nil, "", 0, "", openErr
		}
		return file, photo.MimeType, photo.FileSize, fallbackCacheControl, nil
	}
	file, err := s.store.Open(state.key)
	if err != nil {
		return nil, "", 0, "", fmt.Errorf("open thumbnail: %w", err)
	}
	return file, state.mime, state.size, thumbnailCacheControl, nil
}

func (s *PhotoService) acquireThumbnailSlot(ctx context.Context) error {
	select {
	case s.thumbSlots <- struct{}{}:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (s *PhotoService) releaseThumbnailSlot() {
	<-s.thumbSlots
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

		if err := s.acquireThumbnailSlot(flowCtx); err != nil {
			return nil, err
		}
		defer s.releaseThumbnailSlot()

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
			s.deleteFileBestEffort(key)
			return nil, fmt.Errorf("save thumbnail metadata: %w", err)
		}
		// Replace the previous thumbnail format (e.g. the old JPEG thumbs).
		if oldKey != "" && oldKey != key {
			s.deleteFileBestEffort(oldKey)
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
