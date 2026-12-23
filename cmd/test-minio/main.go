package main

import (
	"fmt"
	"log"

	"swiflet-backend/internal/config"
	"swiflet-backend/internal/services"
)

func main() {
	fmt.Println("Testing MinIO Connection...")

	// Load config
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	svc, err := services.NewS3Service(cfg)
	if err != nil {
		log.Fatal(err)
	}
	if err := svc.CheckBucket(); err != nil {
		log.Fatal("bucket unavailable")
	}
	fmt.Println("Bucket HEAD succeeded")
}
