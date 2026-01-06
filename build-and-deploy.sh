#!/bin/bash

# Build and deploy unified key-value store application

DOCKERHUB_USERNAME="jsiqbal"
IMAGE_NAME="keyvalue-unified"

echo "🏗️ Building unified Key-Value Store application..."

# Build for ARM64 (your VPS architecture)
docker buildx build \
    --platform linux/arm64 \
    --push \
    -t $DOCKERHUB_USERNAME/$IMAGE_NAME:latest \
    .

echo "✅ Build completed!"
echo ""
echo "📋 Single container application:"
echo "- Frontend and Backend in one Go server"
echo "- No CORS issues"
echo "- Single port (8080)"
echo "- Embedded static files"
echo ""
echo "🚀 Deploy on VPS:"
echo "1. Copy docker-compose.prod.yml to VPS"
echo "2. Run: docker-compose -f docker-compose.prod.yml up -d"