package storage

import (
	"bytes"
	"context"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/google/uuid"
)

type DiskStore struct {
	BaseDir string
}

func NewDiskStore(base string) *DiskStore { return &DiskStore{BaseDir: base} }

func (d *DiskStore) EnsureTourDir(tourID string) (string, error) {
	dir := filepath.Join(d.BaseDir, "tours", tourID)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", err
	}
	return dir, nil
}

func (d *DiskStore) SaveReader(ctx context.Context, tourID, filename string, r io.Reader) (string, error) {
	dir, err := d.EnsureTourDir(tourID)
	if err != nil {
		return "", err
	}
	ext := filepath.Ext(filename)
	name := uuid.New().String() + ext
	full := filepath.Join(dir, name)

	out, err := os.Create(full)
	if err != nil {
		return "", err
	}
	defer out.Close()

	if _, err := io.Copy(out, r); err != nil {
		return "", err
	}

	rel, err := filepath.Rel(d.BaseDir, full)
	if err != nil {
		return "", err
	}
	return filepath.ToSlash(rel), nil
}

func (d *DiskStore) SaveBytes(ctx context.Context, tourID, filename string, b []byte) (string, error) {
	return d.SaveReader(ctx, tourID, filename, bytes.NewReader(b))
}

func (d *DiskStore) ResolvePath(rel string) string {
	// remove leading slash
	p := strings.TrimPrefix(rel, "/")
	return filepath.Join(d.BaseDir, p)
}
