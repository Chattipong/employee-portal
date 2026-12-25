package usecase

import (
	"context"
	"errors"
	"log/slog"

	"github.com/employee-portal/user-service/internal/domain"
)

// ErrObjectNotFound is returned when there is no object under a key.
var ErrObjectNotFound = errors.New("object not found")

// ObjectStorage stores profile photos (local disk, S3, Azure Blob...).
type ObjectStorage interface {
	Put(ctx context.Context, key string, data []byte, contentType string) error
	Delete(ctx context.Context, key string) error
}

type UploadPhotoUseCase struct {
	users   domain.UserRepository
	storage ObjectStorage
	ids     IDGenerator
	now     Clock
}

func NewUploadPhotoUseCase(r domain.UserRepository, s ObjectStorage, ids IDGenerator, now Clock) *UploadPhotoUseCase {
	return &UploadPhotoUseCase{users: r, storage: s, ids: ids, now: now}
}

// Execute validates and stores the photo, then points the profile at it.
func (uc *UploadPhotoUseCase) Execute(ctx context.Context, caller Identity, data []byte) (*domain.User, error) {
	img, err := domain.DetectImage(data)
	if err != nil {
		return nil, err
	}
	key := domain.PhotoKey(caller.UserID, uc.ids.NewID(), img)
	if err := uc.storage.Put(ctx, key, data, img.ContentType); err != nil {
		return nil, err
	}

	var oldKey string
	u, err := uc.users.Update(ctx, caller.UserID, func(u *domain.User) (*domain.Event, error) {
		oldKey = u.PhotoURL
		change := u.ChangePhoto(key)
		if change == nil {
			return nil, nil
		}
		return newEvent(uc.ids, uc.now, domain.EventProfileUpdated, u, caller, *change), nil
	})
	if err != nil {
		cleanup(ctx, uc.storage, key) // do not leave orphan files behind
		return nil, err
	}
	if oldKey != "" && oldKey != key {
		cleanup(ctx, uc.storage, oldKey)
	}
	return u, nil
}

func cleanup(ctx context.Context, s ObjectStorage, key string) {
	if err := s.Delete(context.WithoutCancel(ctx), key); err != nil {
		slog.Warn("could not delete photo", "key", key, "err", err)
	}
}
