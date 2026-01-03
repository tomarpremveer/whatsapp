# WhatsApp Mini - Learning Project

A mini version of WhatsApp built to learn backend development and enhance frontend skills.

## Tech Stack

### Frontend
- **Next.js 14** (App Router)
- **JavaScript** (No TypeScript)
- **CSS** (No Tailwind)

### Backend
- **Go (Golang)**
- **Gorilla Mux** (Routing)
- **PostgreSQL** (Database)

### DevOps
- **Docker & Docker Compose**

## Project Structure

```
whatsapp/
├── frontend/               # Next.js frontend application
│   ├── app/               # Next.js app directory
│   │   ├── layout.js      # Root layout
│   │   ├── page.js        # Home page
│   │   └── globals.css    # Global styles
│   ├── public/            # Static files
│   ├── package.json       # Frontend dependencies
│   └── .env.local.example # Environment variables example
│
├── backend/               # Go backend application
│   ├── cmd/              # Application entry points
│   ├── internal/         # Private application code
│   │   ├── config/       # Configuration management
│   │   ├── database/     # Database connection
│   │   ├── handlers/     # HTTP request handlers
│   │   ├── middleware/   # HTTP middleware
│   │   ├── models/       # Data models
│   │   ├── repository/   # Database queries
│   │   └── services/     # Business logic
│   ├── pkg/              # Public libraries
│   ├── main.go           # Application entry point
│   ├── go.mod            # Go dependencies
│   └── .env.example      # Environment variables example
│
├── database/             # Database related files
│   └── init.sql         # Database initialization script
│
├── docker-compose.yml   # Docker services configuration
└── README.md           # This file
```

## Getting Started

### Prerequisites
- **Node.js** (v18 or higher)
- **Go** (v1.21 or higher)
- **Docker & Docker Compose**
- **PostgreSQL** (if running locally without Docker)

### Installation

1. **Clone the repository** (or you're already here!)

2. **Setup Frontend**
   ```bash
   cd frontend
   npm install
   cp .env.local.example .env.local
   ```

3. **Setup Backend**
   ```bash
   cd backend
   go mod download
   cp .env.example .env
   ```

4. **Setup Database** (using Docker)
   ```bash
   # From the root directory
   docker-compose up -d postgres
   ```

### Running the Application

#### Option 1: Using Docker Compose (Recommended)
```bash
# Start all services
docker-compose up

# Start in detached mode
docker-compose up -d

# Stop all services
docker-compose down
```

#### Option 2: Running Locally

**Terminal 1 - Database:**
```bash
docker-compose up postgres
```

**Terminal 2 - Backend:**
```bash
cd backend
go run main.go
```

**Terminal 3 - Frontend:**
```bash
cd frontend
npm run dev
```

### Access the Application

- **Frontend**: http://localhost:3000
- **Backend API**: http://localhost:8080
- **Backend Health Check**: http://localhost:8080/health
- **PostgreSQL**: localhost:5432

## Environment Variables

### Frontend (.env.local)
```env
NEXT_PUBLIC_API_URL=http://localhost:8080
```

### Backend (.env)
```env
PORT=8080
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=whatsapp_mini
DB_SSLMODE=disable
JWT_SECRET=your-secret-key
JWT_EXPIRY=24h
```

## Development Guidelines

### Backend Structure
- `cmd/` - Application entry points
- `internal/config/` - Configuration loading and management
- `internal/database/` - Database connection setup
- `internal/handlers/` - HTTP request handlers (controllers)
- `internal/middleware/` - HTTP middleware (auth, logging, etc.)
- `internal/models/` - Data structures and models
- `internal/repository/` - Database access layer
- `internal/services/` - Business logic layer
- `pkg/` - Reusable packages

### Frontend Structure
- `app/` - Next.js app directory with pages and layouts
- `public/` - Static assets (images, fonts, etc.)
- Create components in `app/components/`
- Create API calls in `app/lib/` or `app/api/`

## Useful Commands

### Docker
```bash
# View logs
docker-compose logs -f

# View specific service logs
docker-compose logs -f backend

# Rebuild containers
docker-compose up --build

# Remove volumes (caution: deletes data)
docker-compose down -v
```

### Backend
```bash
# Run the server
go run main.go

# Build the binary
go build -o server main.go

# Run tests
go test ./...

# Format code
go fmt ./...
```

### Frontend
```bash
# Development server
npm run dev

# Production build
npm run build

# Start production server
npm start

# Linting
npm run lint
```

## Next Steps

Now that the backbone is set up, you can start implementing features:

1. **User Authentication**
   - User registration
   - Login/Logout
   - JWT tokens

2. **User Management**
   - User profiles
   - User search

3. **Messaging**
   - One-on-one messaging
   - Real-time updates (WebSocket)
   - Message history

4. **Group Chats**
   - Create groups
   - Add/remove members
   - Group messaging

5. **Additional Features**
   - File uploads
   - Media messages
   - Read receipts
   - Typing indicators
   - Online status

## Learning Resources

- [Next.js Documentation](https://nextjs.org/docs)
- [Go Documentation](https://go.dev/doc/)
- [PostgreSQL Documentation](https://www.postgresql.org/docs/)
- [Docker Documentation](https://docs.docker.com/)

## License

This is a learning project. Feel free to use it however you like!

## Contributing

This is a personal learning project, but suggestions and feedback are welcome!

