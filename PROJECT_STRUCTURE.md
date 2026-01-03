# Project Structure

```
whatsapp/
│
├── 📁 frontend/                    # Next.js Frontend Application
│   ├── 📁 app/                    # Next.js App Router
│   │   ├── layout.js              # Root layout component
│   │   ├── page.js                # Home page
│   │   ├── globals.css            # Global styles
│   │   └── favicon.ico            # Site favicon
│   │
│   ├── 📁 public/                 # Static assets
│   │   └── .gitkeep
│   │
│   ├── package.json               # Frontend dependencies
│   ├── jsconfig.json              # JavaScript path aliases
│   ├── next.config.js             # Next.js configuration
│   ├── .eslintrc.json             # ESLint configuration
│   ├── .gitignore                 # Frontend git ignore
│   ├── Dockerfile                 # Frontend Docker image
│   └── .env.local.example         # Environment variables template
│
├── 📁 backend/                     # Go Backend Application
│   ├── 📁 cmd/                    # Application entry points
│   │   └── 📁 server/
│   │       └── main.go
│   │
│   ├── 📁 internal/               # Private application code
│   │   ├── 📁 config/            # Configuration management
│   │   │   └── config.go         # Config loader
│   │   │
│   │   ├── 📁 database/          # Database connection
│   │   │   └── database.go       # DB initialization
│   │   │
│   │   ├── 📁 handlers/          # HTTP handlers (controllers)
│   │   │   └── .gitkeep          # [Your API handlers go here]
│   │   │
│   │   ├── 📁 middleware/        # HTTP middleware
│   │   │   └── .gitkeep          # [Auth, logging, etc.]
│   │   │
│   │   ├── 📁 models/            # Data models
│   │   │   └── .gitkeep          # [User, Message, etc.]
│   │   │
│   │   ├── 📁 repository/        # Database queries
│   │   │   └── .gitkeep          # [Data access layer]
│   │   │
│   │   └── 📁 services/          # Business logic
│   │       └── .gitkeep          # [Service layer]
│   │
│   ├── 📁 pkg/                    # Public libraries
│   │   └── 📁 utils/
│   │       └── .gitkeep          # [Utility functions]
│   │
│   ├── main.go                    # Application entry point
│   ├── go.mod                     # Go dependencies
│   ├── go.sum                     # Go dependency checksums
│   ├── .env.example               # Environment variables template
│   ├── .gitignore                 # Backend git ignore
│   └── Dockerfile                 # Backend Docker image
│
├── 📁 database/                    # Database files
│   └── init.sql                   # Database initialization script
│
├── docker-compose.yml             # Docker services orchestration
├── Makefile                       # Build automation commands
├── .gitignore                     # Root git ignore
├── README.md                      # Complete documentation
└── QUICKSTART.md                  # Quick setup guide

```

## 🗂️ Architecture Overview

### Frontend Structure (Next.js)
```
app/
├── layout.js          → Root layout wrapper
├── page.js            → Home page (/)
├── globals.css        → Global styles
│
└── [Future Structure]
    ├── components/    → Reusable UI components
    ├── lib/          → Utility functions & API calls
    ├── hooks/        → Custom React hooks
    └── context/      → React context providers
```

### Backend Structure (Go - Clean Architecture)
```
backend/
├── cmd/              → Entry points
├── internal/         → Private code
│   ├── handlers/     → HTTP layer (Controllers)
│   ├── services/     → Business logic
│   ├── repository/   → Data access
│   ├── models/       → Data structures
│   ├── middleware/   → HTTP middleware
│   ├── config/       → Configuration
│   └── database/     → DB connection
└── pkg/              → Reusable packages
```

## 📦 Key Files Explained

### Frontend
- **`package.json`** - Dependencies: React, Next.js
- **`jsconfig.json`** - Path aliases (`@/` → root)
- **`next.config.js`** - Next.js settings
- **`app/layout.js`** - HTML structure wrapper
- **`app/page.js`** - Landing page component

### Backend
- **`main.go`** - Server startup & routing
- **`go.mod`** - Dependencies: Gorilla Mux, CORS, PostgreSQL driver
- **`internal/config/config.go`** - Environment variable loader
- **`internal/database/database.go`** - PostgreSQL connection

### Infrastructure
- **`docker-compose.yml`** - Services: Postgres, Backend, Frontend
- **`Makefile`** - Common commands (install, dev, build)
- **`database/init.sql`** - Initial database schema

## 🎯 Design Patterns

### Backend - Layered Architecture
```
HTTP Request
     ↓
[Handlers] ← Routes & validation
     ↓
[Services] ← Business logic
     ↓
[Repository] ← Database queries
     ↓
[Database] ← PostgreSQL
```

### File Naming Conventions
- **Go**: `snake_case` for files, `PascalCase` for exports
- **JavaScript**: `kebab-case` for files, `PascalCase` for components
- **Folders**: `lowercase` with descriptive names

## 🔧 Configuration Files

| File | Purpose |
|------|---------|
| `.env.example` | Backend environment template |
| `.env.local.example` | Frontend environment template |
| `docker-compose.yml` | Container orchestration |
| `Dockerfile` (x2) | Container images |
| `.gitignore` (x3) | Ignored files |
| `Makefile` | Automation scripts |

## 📚 Next Steps

1. **Install dependencies** (see QUICKSTART.md)
2. **Start services** with Docker Compose
3. **Begin implementing** features:
   - User models
   - Authentication handlers
   - Message services
   - WebSocket connections

---

For setup instructions, see [QUICKSTART.md](QUICKSTART.md)  
For detailed docs, see [README.md](README.md)

