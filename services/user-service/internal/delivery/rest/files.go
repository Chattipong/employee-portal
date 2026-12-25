package rest

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"path"
	"strings"

	"github.com/employee-portal/user-service/internal/usecase"
	"github.com/gin-gonic/gin"
)

// Files mounts the read-only photo routes under /files.
type Files func(*gin.RouterGroup)

// LocalFiles serves photos from a directory, without listing it.
func LocalFiles(dir string) Files {
	return func(g *gin.RouterGroup) { g.StaticFS("/", gin.Dir(dir, false)) }
}

type ObjectReader interface {
	Get(ctx context.Context, key string) (data []byte, contentType string, err error)
}

// StoredFiles serves photos read from an object store.
func StoredFiles(store ObjectReader) Files {
	return func(g *gin.RouterGroup) {
		g.GET("/*key", func(c *gin.Context) {
			key := strings.TrimPrefix(c.Param("key"), "/")
			if !strings.HasPrefix(key, "profile-photos/") || path.Clean(key) != key {
				c.Header("Cache-Control", "no-store")
				c.Status(http.StatusNotFound)
				return
			}
			data, contentType, err := store.Get(c.Request.Context(), key)
			if err != nil {
				c.Header("Cache-Control", "no-store")
				if errors.Is(err, usecase.ErrObjectNotFound) {
					c.Status(http.StatusNotFound)
					return
				}
				slog.Error("could not read photo", "err", err)
				c.Status(http.StatusBadGateway)
				return
			}
			c.Data(http.StatusOK, contentType, data)
		})
	}
}
