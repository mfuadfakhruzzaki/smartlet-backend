package main

import (
	"fmt"
	"log"
	"os"
	"swiflet-backend/internal/config"
	"swiflet-backend/internal/services"
)

func main() {
	if os.Getenv("CONFIRM_PUBLIC_READ") != "allow-public-bucket" {
		log.Fatal("refusing to publish bucket without explicit opt-in")
	}
	fmt.Println("Setting MinIO bucket policy for public read access...")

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

	if err := s3Service.SetBucketPolicyPublicRead(); err != nil {
		log.Fatal("policy update failed")
	}
	if _, err := s3Service.GetBucketPolicy(); err != nil {
		log.Fatal("policy readback failed")
	}
	fmt.Println("Bucket policy updated; verify access separately")
}
