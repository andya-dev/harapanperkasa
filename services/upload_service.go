package services

import (
	"fmt"
	"log"
	"mime/multipart"
	"path/filepath"
	"strings"
	"time"
	"warehouse-app/lib"
)

type UploadService struct {
	imageKit *lib.ImageKit
}

func NewUploadService(imageKit *lib.ImageKit) *UploadService {
	if imageKit == nil {
		log.Println("[UploadService] WARNING: imageKit is nil!")
	} else {
		log.Println("[UploadService] initialized")
	}
	return &UploadService{imageKit: imageKit}
}

func (s *UploadService) UploadImage(file multipart.File, header *multipart.FileHeader, folder string) (string, error) {
	log.Printf("[UploadService] UploadImage called | filename=%s size=%d folder=%s",
		header.Filename, header.Size, folder)

	ext := strings.ToLower(filepath.Ext(header.Filename))
	allowed := map[string]bool{".jpg": true, ".jpeg": true, ".png": true, ".webp": true}
	if !allowed[ext] {
		log.Printf("[UploadService] rejected file type: %s", ext)
		return "", fmt.Errorf("file type %s not allowed", ext)
	}

	fileName := fmt.Sprintf("%d_%s", time.Now().UnixMilli(), header.Filename)
	log.Printf("[UploadService] generated fileName: %s", fileName)

	result, err := s.imageKit.Upload(file, fileName, folder)
	if err != nil {
		log.Printf("[UploadService] imageKit.Upload error: %v", err)
		return "", err
	}

	log.Printf("[UploadService] upload done | url=%s", result.URL)
	return result.URL, nil
}
