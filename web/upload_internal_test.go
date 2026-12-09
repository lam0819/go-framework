package web

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"go.laravel.com/storage"
)

func TestUploadBytesWithLimit(t *testing.T) {
	path := filepath.Join(t.TempDir(), "upload.bin")
	contents := []byte("0123456789")
	if err := os.WriteFile(path, contents, 0o600); err != nil {
		t.Fatalf("writing the upload: %v", err)
	}

	upload := &Upload{Name: "upload.bin", Size: int64(len(contents)), path: path}

	got, err := upload.BytesWithLimit(int64(len(contents)))
	if err != nil {
		t.Fatalf("BytesWithLimit = %v, want the file's contents", err)
	}
	if string(got) != string(contents) {
		t.Fatalf("BytesWithLimit = %q, want %q", got, contents)
	}

	// The recorded size alone refuses an upload over the limit.
	if _, err := upload.BytesWithLimit(int64(len(contents)) - 1); !errors.Is(err, storage.ErrTooLarge) {
		t.Fatalf("BytesWithLimit under the size = %v, want ErrTooLarge", err)
	}

	// A file that grew past its recorded size is still refused.
	if err := os.WriteFile(path, append(contents, 'A'), 0o600); err != nil {
		t.Fatalf("growing the upload: %v", err)
	}
	if _, err := upload.BytesWithLimit(int64(len(contents))); !errors.Is(err, storage.ErrTooLarge) {
		t.Fatalf("BytesWithLimit of a grown file = %v, want ErrTooLarge", err)
	}
}
