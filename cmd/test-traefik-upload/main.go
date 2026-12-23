package main

import (
	"bytes"
	"fmt"
	"log"
	"mime/multipart"
	"os"
	"swiflet-backend/internal/config"
	"swiflet-backend/internal/services"
	"time"
)

// TestFile implements multipart.File interface
type TestFile struct {
	*bytes.Reader
}

func (tf *TestFile) Close() error {
	return nil
}

func main() {
	if os.Getenv("ALLOW_STORAGE_WRITE") != "disposable" {
		log.Fatal("requires an explicitly disposable bucket")
	}
	fmt.Println("Testing MinIO Upload with Traefik endpoint...")

	// Load config
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Initialize S3 service
	s3Service, err := services.NewS3Service(cfg)
	if err != nil {
		log.Fatalf("Failed to create S3 service: %v", err)
	}

	// Create a test file in memory
	timestamp := time.Now().Format("20060102_150405")
	testContent := fmt.Sprintf("Test file uploaded at %s via Traefik endpoint", timestamp)
	testFile := &TestFile{bytes.NewReader([]byte(testContent))}

	// Create multipart file header - gunakan .jpg yang diizinkan
	fileHeader := &multipart.FileHeader{
		Filename: fmt.Sprintf("traefik-test-%s.jpg", timestamp),
		Size:     int64(len(testContent)),
	}

	fmt.Printf("Uploading test file: %s (%d bytes)\n", fileHeader.Filename, fileHeader.Size)
	fmt.Printf("Content: %s\n", testContent)

	// Test upload
	result, err := s3Service.UploadFile(testFile, fileHeader, "traefik-test")
	if err != nil {
		log.Fatalf("❌ Upload failed: %v", err)
	}

	fmt.Printf("\n✅ Upload successful!\n")
	if err := s3Service.DeleteFile(result.Key); err != nil {
		log.Fatal("temporary object cleanup failed")
	}
	fmt.Println("Temporary object removed")
}
