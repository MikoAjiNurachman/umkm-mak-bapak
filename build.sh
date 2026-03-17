#!/bin/bash

# Build script untuk UMKM ERP Single Executable
# Usage: ./build.sh [windows|mac|linux]

set -e

PLATFORM=${1:-windows}

echo "🚀 Building UMKM ERP for $PLATFORM..."

# Step 1: Build frontend
echo "📦 Building frontend..."
cd frontend
npm install
npm run build
cd ..

# Step 2: Copy static files to backend
echo "📁 Copying static files..."
mkdir -p backend/embed/static
cp -r frontend/dist/* backend/embed/static/

# Step 3: Build Go binary
echo "🔨 Building Go binary..."
cd backend

case $PLATFORM in
  windows)
    GOOS=windows GOARCH=amd64 go build -o umkm-erp.exe -ldflags="-s -w" main_embed.go seed.go
    echo "✅ Build complete: umkm-erp.exe"
    ;;
  mac)
    GOOS=darwin GOARCH=amd64 go build -o umkm-erp-mac -ldflags="-s -w" main_embed.go seed.go
    echo "✅ Build complete: umkm-erp-mac"
    ;;
  mac-arm)
    GOOS=darwin GOARCH=arm64 go build -o umkm-erp-mac-arm -ldflags="-s -w" main_embed.go seed.go
    echo "✅ Build complete: umkm-erp-mac-arm"
    ;;
  linux)
    GOOS=linux GOARCH=amd64 go build -o umkm-erp-linux -ldflags="-s -w" main_embed.go seed.go
    echo "✅ Build complete: umkm-erp-linux"
    ;;
  *)
    echo "❌ Unknown platform: $PLATFORM"
    echo "Usage: ./build.sh [windows|mac|mac-arm|linux]"
    exit 1
    ;;
esac

cd ..

echo ""
echo "🎉 Build successful!"
echo ""
echo "Files to distribute:"
echo "  - backend/umkm-erp* (executable)"
echo "  - .env (optional config)"
echo ""
echo "Note: Database file (umkm-erp.db) will be created automatically on first run."
