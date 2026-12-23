#!/bin/bash

# Production deployment script

set -e

echo "🚀 Deploying Swiflet Backend to Production..."

# Check if .env.prod exists
if [ ! -f .env.prod ]; then
    echo "❌ .env.prod file not found. Please create it from .env.example"
    exit 1
fi

# Check if Docker is running
if ! docker info > /dev/null 2>&1; then
    echo "❌ Docker is not running. Please start Docker first."
    exit 1
fi

# Do not source .env as shell code or fabricate a broker password file.
test -s mosquitto_config/passwd && test -s mosquitto_config/acl || { printf '%s\n' 'Provision broker credentials and ACL first'; exit 1; }
docker compose --env-file .env.prod -f docker-compose.yml -f docker-compose.prod.yml pull

# Build and start production services
echo "🔨 Building and starting production services..."
docker compose --env-file .env.prod -f docker-compose.yml -f docker-compose.prod.yml up -d --build

# Wait for services to be healthy
echo "⏳ Waiting for services to be healthy..."
sleep 30

# Check service health
echo "🔍 Checking service health..."
docker compose --env-file .env.prod -f docker-compose.yml -f docker-compose.prod.yml ps

# Test backend health endpoint
if curl -f http://localhost:8080/health > /dev/null 2>&1; then
    echo "✅ Backend is healthy and running!"
else
    echo "❌ Backend health check failed"
    exit 1
fi

echo "🎉 Production deployment completed successfully!"
echo "🌐 Backend API: http://localhost:8080"
echo "MQTT is private on the project network"
echo ""
echo "📊 Monitor logs with:"
echo "docker compose --env-file .env.prod -f docker-compose.yml -f docker-compose.prod.yml logs -f"