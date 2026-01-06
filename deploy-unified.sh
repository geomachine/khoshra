#!/bin/bash

# Deploy unified application on VPS

echo "🚀 Deploying unified Key-Value Store..."

# Stop any existing containers
echo "🛑 Stopping existing containers..."
docker-compose -f docker-compose.prod.yml down 2>/dev/null || true

# Remove old image
echo "🗑️ Removing old image..."
docker rmi jsiqbal/keyvalue-unified:latest 2>/dev/null || true

# Create data directory
mkdir -p data

# Pull and start new container
echo "📥 Pulling and starting unified application..."
docker-compose -f docker-compose.prod.yml up -d

# Wait for startup
sleep 3

# Check status
echo "📊 Application status:"
docker-compose -f docker-compose.prod.yml ps

echo ""
echo "📋 Application logs:"
docker-compose -f docker-compose.prod.yml logs --tail=10

echo ""
echo "✅ Deployment completed!"
echo ""
echo "🌐 Access your application at:"
echo "   http://$(curl -s ifconfig.me 2>/dev/null || echo 'YOUR_VPS_IP'):5000"
echo ""
echo "📋 Login credentials:"
echo "   Username: superadmin"
echo "   Password: 123456"
echo ""
echo "🔧 Single container serves both frontend and API"
echo "🚫 No more CORS issues!"