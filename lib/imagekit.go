// lib/imagekit.go
package lib

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"mime/multipart"
	"net/http"
	"warehouse-app/config"
)

type ImageKit struct {
	privateKey  string
	urlEndpoint string
}

type UploadResponse struct {
	FileID string `json:"fileId"`
	Name   string `json:"name"`
	URL    string `json:"url"`
	Size   int    `json:"size"`
}

func NewImageKit(cfg *config.Config) *ImageKit {
	if cfg.ImageKitPrivateKey == "" {
		log.Println("[ImageKit] WARNING: IMAGEKIT_PRIVATE_KEY is empty")
	}
	if cfg.ImageKitURLEndpoint == "" {
		log.Println("[ImageKit] WARNING: IMAGEKIT_URL_ENDPOINT is empty")
	}

	log.Printf("[ImageKit] initialized | urlEndpoint=%s", cfg.ImageKitURLEndpoint)

	return &ImageKit{
		privateKey:  cfg.ImageKitPrivateKey,
		urlEndpoint: cfg.ImageKitURLEndpoint,
	}
}

func (ik *ImageKit) Upload(file multipart.File, fileName string, folder string) (*UploadResponse, error) {
	log.Printf("[ImageKit] Upload start | fileName=%s folder=%s", fileName, folder)

	fileBytes, err := io.ReadAll(file)
	if err != nil {
		log.Printf("[ImageKit] failed to read file: %v", err)
		return nil, fmt.Errorf("failed to read file: %w", err)
	}
	log.Printf("[ImageKit] file read | size=%d bytes", len(fileBytes))

	encoded := base64.StdEncoding.EncodeToString(fileBytes)

	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	writer.WriteField("file", encoded)
	writer.WriteField("fileName", fileName)
	if folder != "" {
		writer.WriteField("folder", folder)
	}
	writer.Close()

	req, err := http.NewRequest("POST", "https://upload.imagekit.io/api/v1/files/upload", body)
	if err != nil {
		log.Printf("[ImageKit] failed to create request: %v", err)
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	auth := base64.StdEncoding.EncodeToString([]byte(ik.privateKey + ":"))
	req.Header.Set("Authorization", "Basic "+auth)
	req.Header.Set("Content-Type", writer.FormDataContentType())

	log.Println("[ImageKit] sending request to ImageKit API...")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		log.Printf("[ImageKit] upload request failed: %v", err)
		return nil, fmt.Errorf("upload request failed: %w", err)
	}
	defer resp.Body.Close()

	log.Printf("[ImageKit] response status: %d", resp.StatusCode)

	if resp.StatusCode != http.StatusOK {
		respBody, _ := io.ReadAll(resp.Body)
		log.Printf("[ImageKit] error response: %s", string(respBody))
		return nil, fmt.Errorf("imagekit error %d: %s", resp.StatusCode, string(respBody))
	}

	var result UploadResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		log.Printf("[ImageKit] failed to decode response: %v", err)
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	log.Printf("[ImageKit] upload success | fileId=%s url=%s", result.FileID, result.URL)
	return &result, nil
}
