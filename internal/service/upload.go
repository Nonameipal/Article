package service

import (
	"context"
	"crypto/rand"
	"fmt"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"Post/internal/configs"
	"Post/internal/domain"
	"Post/internal/errs"
	"Post/internal/service/ports"

	"golang.org/x/sync/errgroup"
)

type uploadService struct {
	storage ports.FileStorage
}

func NewUploadService(storage ports.FileStorage) ports.UploadService {
	return &uploadService{storage: storage}
}

func (s *uploadService) UploadFiles(ctx context.Context, files []domain.UploadFile) ([]domain.Media, error) {
	if len(files) == 0 {
		return nil, nil
	}

	var maxImageSize = configs.AppSettings.UploadParams.MaxImageSizeMB * 1024 * 1024
	var maxVideoSize = configs.AppSettings.UploadParams.MaxVideoSizeMB * 1024 * 1024

	// validate first
	for _, file := range files {
		mediaType := getMediaType(file.Filename)
		if mediaType == "unknown" {
			return nil, fmt.Errorf("%w: unsupported file type %s", errs.ErrInvalidFieldValue, file.Filename)
		}
		if mediaType == "image" && file.Size > maxImageSize {
			return nil, fmt.Errorf("%w: image %s exceeds %d MB", errs.ErrInvalidFieldValue, file.Filename, configs.AppSettings.UploadParams.MaxImageSizeMB)
		}
		if mediaType == "video" && file.Size > maxVideoSize {
			return nil, fmt.Errorf("%w: video %s exceeds %d MB", errs.ErrInvalidFieldValue, file.Filename, configs.AppSettings.UploadParams.MaxVideoSizeMB)
		}
	}

	uploadCtx, cancel := context.WithTimeout(ctx, time.Duration(configs.AppSettings.UploadParams.UploadTimeout)*time.Second)
	defer cancel()

	g, gCtx := errgroup.WithContext(uploadCtx)
	results := make([]domain.Media, len(files))
	var mu sync.Mutex

	now := time.Now()
	datePath := fmt.Sprintf("%04d/%02d/%02d", now.Year(), now.Month(), now.Day())

	for i, file := range files {
		i, file := i, file // capture loop variables
		g.Go(func() error {
			mediaType := getMediaType(file.Filename)
			ext := filepath.Ext(file.Filename)
			uuid := generateUUID()
			
			// e.g. images/2026/08/20/uuid.jpg
			generatedName := fmt.Sprintf("%ss/%s/%s%s", mediaType, datePath, uuid, ext)

			url, err := s.storage.Save(gCtx, file, generatedName)
			if err != nil {
				return err
			}

			mu.Lock()
			results[i] = domain.Media{
				Type: mediaType,
				URL:  url,
			}
			mu.Unlock()

			return nil
		})
	}

	if err := g.Wait(); err != nil {
		return nil, err
	}

	return results, nil
}

func getMediaType(filename string) string {
	ext := strings.ToLower(filepath.Ext(filename))
	switch ext {
	case ".jpg", ".jpeg", ".png", ".gif", ".webp":
		return "image"
	case ".mp4", ".mov", ".avi", ".webm", ".mpg", ".mpeg":
		return "video"
	default:
		return "unknown"
	}
}

func generateUUID() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:])
}
