package storage

import (
	"context"
	"fmt"
	"io"

	"github.com/Azure/azure-sdk-for-go/sdk/storage/azblob"
	"github.com/Azure/azure-sdk-for-go/sdk/storage/azblob/blob"
	"github.com/Azure/azure-sdk-for-go/sdk/storage/azblob/bloberror"

	"github.com/employee-portal/user-service/internal/usecase"
)

// BlobStorage keeps photos in an Azure Blob container, which stays private: the
// service reads them back and serves them itself.
type BlobStorage struct {
	client    *azblob.Client
	container string
}

var _ usecase.ObjectStorage = (*BlobStorage)(nil)

// NewBlobStorage connects to an existing container; it does not create one.
func NewBlobStorage(connection, container string) (*BlobStorage, error) {
	client, err := azblob.NewClientFromConnectionString(connection, nil)
	if err != nil {
		// the SDK error can quote the connection string, which holds the key
		return nil, fmt.Errorf("invalid AZURE_STORAGE_CONNECTION_STRING")
	}
	return &BlobStorage{client: client, container: container}, nil
}

func (s *BlobStorage) Put(ctx context.Context, key string, data []byte, contentType string) error {
	_, err := s.client.UploadBuffer(ctx, s.container, key, data, &azblob.UploadBufferOptions{
		HTTPHeaders: &blob.HTTPHeaders{BlobContentType: &contentType},
	})
	return err
}

func (s *BlobStorage) Delete(ctx context.Context, key string) error {
	_, err := s.client.DeleteBlob(ctx, s.container, key, nil)
	if bloberror.HasCode(err, bloberror.BlobNotFound) {
		return nil
	}
	return err
}

// Get returns an object and its content type.
func (s *BlobStorage) Get(ctx context.Context, key string) ([]byte, string, error) {
	res, err := s.client.DownloadStream(ctx, s.container, key, nil)
	if bloberror.HasCode(err, bloberror.BlobNotFound) {
		return nil, "", usecase.ErrObjectNotFound
	}
	if err != nil {
		return nil, "", err
	}
	defer res.Body.Close()
	data, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, "", err
	}
	contentType := "application/octet-stream"
	if res.ContentType != nil {
		contentType = *res.ContentType
	}
	return data, contentType, nil
}
