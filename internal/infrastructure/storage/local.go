package storage

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"Post/internal/domain"
	"Post/internal/service/ports"
)

type localStorage struct {
	baseDir string
}

func NewLocalStorage(baseDir string) ports.FileStorage {
	_ = os.MkdirAll(baseDir, os.ModePerm)
	return &localStorage{baseDir: baseDir}
}

func (s *localStorage) Save(ctx context.Context, file domain.UploadFile, generatedName string) (string, error) {
	fullPath := filepath.Join(s.baseDir, generatedName)
	dir := filepath.Dir(fullPath)
	if err := os.MkdirAll(dir, os.ModePerm); err != nil {
		return "", fmt.Errorf("failed to create directory: %w", err)
	}

	out, err := os.Create(fullPath)
	if err != nil {
		return "", fmt.Errorf("failed to create file: %w", err)
	}
	defer out.Close()


	done := make(chan error, 1)
	go func() {
		_, err := io.Copy(out, file.Reader)
		done <- err
	}()

	select {
	case <-ctx.Done():
		return "", ctx.Err()
	case err := <-done:
		if err != nil {
			return "", fmt.Errorf("failed to save file: %w", err)
		}
	}

	urlPath := filepath.ToSlash(filepath.Join("/uploads", generatedName))
	return urlPath, nil
}
