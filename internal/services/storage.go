package services

import (
	"context"
	"fmt"
	"io"
	"time"

	"cloud.google.com/go/storage"
	"google.golang.org/api/option"
)

type StorageService struct {
	client            *storage.Client
	baseImagesBucket  string
	editionsBucket    string
}

func NewStorageService(ctx context.Context, projectID, baseImagesBucket, editionsBucket string) (*StorageService, error) {
	client, err := storage.NewClient(ctx, option.WithoutAuthentication())
	if err != nil {
		return nil, fmt.Errorf("create storage client: %w", err)
	}

	return &StorageService{
		client:           client,
		baseImagesBucket: baseImagesBucket,
		editionsBucket:   editionsBucket,
	}, nil
}

func (s *StorageService) UploadBaseImage(ctx context.Context, sceneID string, data io.Reader, contentType string) (string, error) {
	filename := fmt.Sprintf("scenes/%s/base-%d.jpg", sceneID, time.Now().Unix())
	return s.upload(ctx, s.baseImagesBucket, filename, data, contentType)
}

func (s *StorageService) UploadEditionImage(ctx context.Context, sceneID string, serial int, data io.Reader, contentType string) (string, error) {
	filename := fmt.Sprintf("scenes/%s/editions/%d-%d.jpg", sceneID, serial, time.Now().Unix())
	return s.upload(ctx, s.editionsBucket, filename, data, contentType)
}

func (s *StorageService) upload(ctx context.Context, bucket, filename string, data io.Reader, contentType string) (string, error) {
	obj := s.client.Bucket(bucket).Object(filename)
	writer := obj.NewWriter(ctx)
	writer.ContentType = contentType
	writer.CacheControl = "public, max-age=31536000" // 1 year

	if _, err := io.Copy(writer, data); err != nil {
		writer.Close()
		return "", fmt.Errorf("copy to storage: %w", err)
	}

	if err := writer.Close(); err != nil {
		return "", fmt.Errorf("close writer: %w", err)
	}

	// Make object publicly readable
	if err := obj.ACL().Set(ctx, storage.AllUsers, storage.RoleReader); err != nil {
		return "", fmt.Errorf("set ACL: %w", err)
	}

	// Return public URL
	url := fmt.Sprintf("https://storage.googleapis.com/%s/%s", bucket, filename)
	return url, nil
}

func (s *StorageService) Close() error {
	return s.client.Close()
}
