package storage

import (
	"context"
	"encoding/base64"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"github.com/employee-portal/user-service/internal/usecase"
)

// fakeBlobs answers the few Blob REST calls the adapter makes.
func fakeBlobs(t *testing.T) *BlobStorage {
	objects, types := map[string][]byte{}, map[string]string{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		key := r.URL.Path
		data, ok := objects[key]
		switch {
		case r.Method == http.MethodPut:
			objects[key], _ = io.ReadAll(r.Body)
			types[key] = r.Header.Get("x-ms-blob-content-type")
			w.WriteHeader(http.StatusCreated)
		case !ok:
			w.Header().Set("x-ms-error-code", "BlobNotFound")
			w.WriteHeader(http.StatusNotFound)
		case r.Method == http.MethodDelete:
			delete(objects, key)
			w.WriteHeader(http.StatusAccepted)
		default:
			w.Header().Set("Content-Type", types[key])
			w.Header().Set("Content-Length", strconv.Itoa(len(data)))
			_, _ = w.Write(data)
		}
	}))
	t.Cleanup(srv.Close)
	key := base64.StdEncoding.EncodeToString([]byte("not-a-real-key"))
	s, err := NewBlobStorage("DefaultEndpointsProtocol=http;AccountName=dev;AccountKey="+key+";BlobEndpoint="+srv.URL+"/dev;", "uploads")
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestBlobStorage(t *testing.T) {
	ctx, s := context.Background(), fakeBlobs(t)
	const key = "profile-photos/u1/a.png"
	if err := s.Put(ctx, key, []byte("image"), "image/png"); err != nil {
		t.Fatal(err)
	}
	data, contentType, err := s.Get(ctx, key)
	if err != nil || string(data) != "image" || contentType != "image/png" {
		t.Fatalf("%q %q %v", data, contentType, err)
	}
	if err := s.Delete(ctx, key); err != nil {
		t.Fatal(err)
	}
	if _, _, err := s.Get(ctx, key); !errors.Is(err, usecase.ErrObjectNotFound) {
		t.Fatalf("got %v", err)
	}
	if err := s.Delete(ctx, key); err != nil {
		t.Fatalf("deleting a missing object must succeed: %v", err)
	}
}
