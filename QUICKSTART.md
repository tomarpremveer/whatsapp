# Quick Start Guide

## 🚀 Get Started in 3 Steps

### Step 1: Install Dependencies

```bash
# Install frontend dependencies
cd frontend
npm install
cd ..

# Install backend dependencies
cd backend
go mod download
cd ..
```

### Step 2: Start with Docker (Easiest)

```bash
# Start all services (PostgreSQL, Backend, Frontend)
docker-compose up
```

That's it! Your app is running:
- Frontend: http://localhost:3000
- Backend: http://localhost:8080/health

### Step 3: Start without Docker (Manual)

**Terminal 1 - Start Database:**
```bash
docker-compose up postgres
```

**Terminal 2 - Start Backend:**
```bash
cd backend
cp .env.example .env
go run main.go
```

**Terminal 3 - Start Frontend:**
```bash
cd frontend
cp .env.local.example .env.local
npm run dev
```

## 🧪 Test Your Setup

1. Open http://localhost:3000 - You should see "WhatsApp Mini"
2. Open http://localhost:8080/health - You should see `{"status":"ok"}`

## 📝 Useful Commands

```bash
# Stop all Docker services
docker-compose down

# View logs
docker-compose logs -f

# Rebuild containers
docker-compose up --build

# Clean everything
docker-compose down -v
```

## 🛠️ Using Makefile (Optional)

```bash
# Install dependencies
make install

# Start with Docker
make docker-up

# View logs
make docker-logs

# Stop Docker
make docker-down

# See all commands
make help
```

## ❓ Troubleshooting

**Port already in use?**
```bash
# Check what's using port 3000 or 8080
lsof -i :3000
lsof -i :8080

# Kill the process
kill -9 <PID>
```

**Database connection error?**
Make sure PostgreSQL is running:
```bash
docker-compose ps postgres
```

**Module not found in Go?**
```bash
cd backend
go mod tidy
```

## 🎯 Next Steps

Check the main [README.md](README.md) for:
- Complete project structure
- Architecture details
- Feature roadmap
- Learning resources

Happy coding! 🚀

