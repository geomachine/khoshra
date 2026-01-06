# Key-Value Store - Unified Application

A simple, unified web application with authentication and key-value storage. Single container, no CORS issues!

## ✨ Features
- 🔐 Login protection (username: `superadmin`, password: `123456`)
- 📊 Key-value store management with add/delete operations
- 💾 Data persistence using JSON file storage
- 📱 Responsive web interface
- 🐳 Single Docker container (frontend + backend)
- 🚫 No CORS issues - same origin serving

## 🚀 Quick Start

### Using Docker (Recommended)

1. **Build and run locally:**
   ```bash
   docker-compose up --build
   ```

2. **Access the application:**
   - URL: http://localhost:8080
   - Username: `superadmin`
   - Password: `123456`

### Production Deployment

1. **Build for ARM64 VPS:**
   ```bash
   ./build-and-deploy.sh
   ```

2. **Deploy on VPS:**
   ```bash
   # Copy files to VPS
   scp docker-compose.prod.yml deploy-unified.sh user@your-vps:/path/

   # Deploy
   ssh user@your-vps
   ./deploy-unified.sh
   ```

## 🏗️ Architecture

**Unified Go Server:**
- Serves static frontend files (embedded)
- Provides REST API endpoints
- Single port (8080)
- No cross-origin issues

**Frontend:**
- Vanilla JavaScript (no frameworks)
- Responsive CSS design
- Session-based authentication

**Data Storage:**
- JSON file persistence (`data/store.json`)
- Survives container restarts

## 📁 Project Structure

```
├── main.go                 # Go server with embedded frontend
├── static/                 # Frontend files (embedded in binary)
│   ├── index.html         # Main HTML page
│   ├── app.js             # JavaScript application
│   └── styles.css         # CSS styles
├── data/                  # Persistent data storage
├── go.mod                 # Go dependencies
├── Dockerfile             # Container build
├── docker-compose.yml     # Local development
├── docker-compose.prod.yml # Production deployment
└── README.md              # This file
```

## 🔌 API Endpoints

- `POST /api/login` - Authenticate user
- `GET /api/store` - Get all key-value pairs
- `POST /api/store` - Add/update key-value pair
- `DELETE /api/store/{key}` - Delete key-value pair

## 🛠️ Development

### Local Development
```bash
# Run with Go
go run main.go

# Or with Docker
docker-compose up --build
```

### Building for Production
```bash
# Build ARM64 image for VPS
docker buildx build --platform linux/arm64 -t your-username/keyvalue-unified:latest .

# Push to registry
docker push your-username/keyvalue-unified:latest
```

## 🔧 Configuration

- **Port:** Set `PORT` environment variable (default: 8080)
- **Data:** Stored in `/app/data/store.json` inside container
- **Credentials:** Hardcoded in `main.go` (superadmin/123456)

## 🎯 Benefits of Unified Architecture

- ✅ **No CORS issues** - Same origin for frontend and API
- ✅ **Single container** - Easier deployment and management
- ✅ **Embedded assets** - No separate web server needed
- ✅ **Smaller footprint** - One process, minimal resources
- ✅ **ARM64 compatible** - Works on modern VPS architectures