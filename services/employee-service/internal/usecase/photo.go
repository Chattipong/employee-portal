package usecase

import (
	"context"
	"log/slog"

	"github.com/employee-portal/employee-service/internal/domain"
)

// ObjectStorage stores profile photos (local disk, S3, Azure Blob...).
type ObjectStorage interface {
	Put(ctx context.Context, key string, data []byte, contentType string) error
	Delete(ctx context.Context, key string) error
}

type UploadPhotoUseCase struct {
	employees domain.EmployeeRepository
	storage   ObjectStorage
	ids       IDGenerator
	now       Clock
}

func NewUploadPhotoUseCase(r domain.EmployeeRepository, s ObjectStorage, ids IDGenerator, now Clock) *UploadPhotoUseCase {
	return &UploadPhotoUseCase{employees: r, storage: s, ids: ids, now: now}
}

// Execute validates and stores the photo, then points the profile at it.
func (uc *UploadPhotoUseCase) Execute(ctx context.Context, caller Identity, data []byte) (*domain.Employee, error) {
	img, err := domain.DetectImage(data)
	if err != nil {
		return nil, err
	}
	key := domain.PhotoKey(caller.EmployeeID, uc.ids.NewID(), img)
	if err := uc.storage.Put(ctx, key, data, img.ContentType); err != nil {
		return nil, err
	}

	var oldKey string
	e, err := uc.employees.Update(ctx, caller.EmployeeID, func(e *domain.Employee) (*domain.Event, error) {
		oldKey = e.PhotoURL
		change := e.ChangePhoto(key)
		if change == nil {
			return nil, nil
		}
		return newEvent(uc.ids, uc.now, domain.EventProfileUpdated, e, caller, *change), nil
	})
	if err != nil {
		cleanup(ctx, uc.storage, key) // do not leave orphan files behind
		return nil, err
	}
	if oldKey != "" && oldKey != key {
		cleanup(ctx, uc.storage, oldKey)
	}
	return e, nil
}

func cleanup(ctx context.Context, s ObjectStorage, key string) {
	if err := s.Delete(context.WithoutCancel(ctx), key); err != nil {
		slog.Warn("could not delete photo", "key", key, "err", err)
	}
}
