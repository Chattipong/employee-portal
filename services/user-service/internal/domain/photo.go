package domain

import (
	"bytes"
	"fmt"
)

const MaxPhotoBytes = 5 << 20

// Image describes a validated profile photo type.
type Image struct{ Ext, ContentType string }

// DetectImage identifies JPEG, PNG and WebP by their magic bytes. The client
// supplied filename or Content-Type is never trusted.
func DetectImage(data []byte) (Image, error) {
	switch {
	case len(data) == 0:
		return Image{}, &ValidationError{"photo", "file is empty"}
	case len(data) > MaxPhotoBytes:
		return Image{}, &ValidationError{"photo", fmt.Sprintf("file must be at most %d MB", MaxPhotoBytes>>20)}
	case bytes.HasPrefix(data, []byte{0xFF, 0xD8, 0xFF}):
		return Image{"jpg", "image/jpeg"}, nil
	case bytes.HasPrefix(data, []byte("\x89PNG\r\n\x1a\n")):
		return Image{"png", "image/png"}, nil
	case len(data) >= 12 && bytes.Equal(data[:4], []byte("RIFF")) && bytes.Equal(data[8:12], []byte("WEBP")):
		return Image{"webp", "image/webp"}, nil
	}
	return Image{}, &ValidationError{"photo", "must be a JPG, PNG or WebP image"}
}

// ChangePhoto stores the new object key and returns the change (nil if same).
func (u *User) ChangePhoto(key string) *FieldChange {
	if key == u.PhotoURL {
		return nil
	}
	c := &FieldChange{Field: "photo_url", OldValue: u.PhotoURL, NewValue: key}
	u.PhotoURL = key
	return c
}

// PhotoKey builds the object key: profile-photos/{user_id}/{uuid}.{ext}
func PhotoKey(userID, id string, img Image) string {
	return fmt.Sprintf("profile-photos/%s/%s.%s", userID, id, img.Ext)
}
