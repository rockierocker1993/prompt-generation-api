# Prompt Generation API

REST API untuk sistem manajemen prompt generation dengan support untuk multiple AI models (SDXL, DALLE, etc).

## Features

✅ Complete CRUD API untuk 8 models
✅ Repository Pattern dengan GORM
✅ Standardized Response Format (bilingual)
✅ Docker & Docker Compose support
✅ PostgreSQL / MySQL / SQLite support
✅ Database Migration system
✅ Postman Collection included

## Tech Stack

- **Framework**: Gin (Go Web Framework)
- **ORM**: GORM v1.31.1
- **Database**: PostgreSQL / MySQL / SQLite
- **Go Version**: 1.21+

## Struktur Project

```
prompt-generation-api/
├── cmd/
│   ├── api/
│   │   └── main.go              # Entry point aplikasi
│   └── migrate/
│       └── main.go              # Migration tool
├── internal/
│   ├── database/
│   │   ├── database.go          # Database connection
│   │   └── migrations/
│   │       └── migrate.go       # Migration definitions
│   ├── handlers/
│   │   ├── prompt_handler.go    # Prompt CRUD handlers
│   │   ├── prompt_version_handler.go
│   │   ├── prompt_block_handler.go
│   │   ├── crud_handler.go      # Generic CRUD handlers
│   │   └── old_handlers.go      # Legacy handlers
│   ├── models/                   # All database models
│   │   ├── prompt.go
│   │   ├── PromptVersion.go
│   │   ├── PromptBlock.go
│   │   ├── PromptTag.go
│   │   ├── PromptConstraint.go
│   │   ├── GeneralSetting.go
│   │   ├── PromptOutput.go
│   │   ├── PromptEvaluation.go
│   │   └── models.go            # Request/Response models
│   ├── repository/               # Repository pattern
│   │   ├── base_repository.go
│   │   ├── factory.go
│   │   └── *_repository.go      # Individual repositories
│   ├── routes/
│   │   └── routes.go            # Route definitions
│   └── services/                 # Business logic
│       └── *_service.go
├── pkg/
│   ├── constants/
│   │   └── response.go          # Response constants
│   ├── response/
│   │   ├── base.go              # Response structs
│   │   └── response.go          # Response helpers
│   └── utils/
│       └── utils.go             # Utility functions
├── config/
│   └── config.go                # Configuration management
├── docs/                         # Documentation
│   ├── API.md
│   ├── DOCKER.md
│   ├── REPOSITORY.md
│   └── RESPONSE_FORMAT.md
├── .env.example                  # Environment variables template
├── .dockerignore
├── Dockerfile                    # Docker build file
├── Dockerfile.sqlite             # SQLite-specific build
├── docker-compose.yml            # PostgreSQL setup
├── docker-compose.mysql.yml      # MySQL setup
├── docker-compose.sqlite.yml     # SQLite setup
├── postman_collection.json       # Postman API collection
├── Makefile                      # Build automation
├── go.mod                        # Go module file
└── README.md                     # This file
```

## Requirements

- Go 1.21 atau lebih tinggi
- Gin Web Framework v1.11.0
- GORM v1.31.1
- PostgreSQL / MySQL / SQLite (pilih salah satu)

## Installation

1. Clone repository ini
2. Copy `.env.example` ke `.env` dan sesuaikan konfigurasi database
3. Install dependencies:
```bash
go mod tidy
```
4. Setup database:
   - Untuk PostgreSQL: Buat database dengan nama sesuai `DB_NAME` di `.env`
   - Untuk MySQL: Buat database dengan nama sesuai `DB_NAME` di `.env`
   - Untuk SQLite: Database akan dibuat otomatis

## Running the Application

```bash
go run cmd/api/main.go
```

Server akan berjalan di `http://localhost:8080`

Migration akan berjalan otomatis saat aplikasi start.

## Database Migrations

### Manual Migration Commands

Jalankan migration secara manual:
```bash
# Run migrations
go run cmd/migrate/main.go -action=migrate

# Drop all tables
go run cmd/migrate/main.go -action=drop

# Seed database
go run cmd/migrate/main.go -action=seed

# Fresh migration (drop + migrate + seed)
go run cmd/migrate/main.go -action=fresh
```

## API Endpoints

### Core Routes
- `GET /api/v1/health` - Health check
- `GET /api/v1/` - API info
- `POST /api/v1/generate-prompt` - Generate prompt (legacy)

### CRUD Endpoints
- `/api/v1/prompts` - Prompt management
- `/api/v1/versions` - Version management
- `/api/v1/blocks` - Block management
- `/api/v1/tags` - Tag management
- `/api/v1/constraints` - Constraint management
- `/api/v1/settings` - Settings management
- `/api/v1/outputs` - Output management
- `/api/v1/evaluations` - Evaluation management

**Total**: 60+ endpoints

See `docs/API.md` for complete documentation.

## Configuration

Environment variables (create `.env` file):

```env
# Database Configuration
DB_TYPE=postgres        # postgres, mysql, or sqlite
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=prompt_db
DB_SSLMODE=disable

# SQLite Configuration (if DB_TYPE=sqlite)
DB_PATH=./data/prompt.db

# Server Configuration
SERVER_HOST=localhost
SERVER_PORT=8080
```

Copy `.env.example` to `.env` and adjust values.

## Docker

### Build Docker Image
```bash
# For PostgreSQL/MySQL
docker build -t prompt-api .

# For SQLite
docker build -f Dockerfile.sqlite -t prompt-api:sqlite .
```

### Run with Docker Compose

**PostgreSQL:**
```bash
docker-compose up -d
```

**MySQL:**
```bash
docker-compose -f docker-compose.mysql.yml up -d
```

**SQLite:**
```bash
docker-compose -f docker-compose.sqlite.yml up -d
```

See `docs/DOCKER.md` for complete Docker documentation.

## Makefile Commands

```bash
make help           # Show all available commands
make build          # Build the application
make run            # Run the application
make test           # Run tests
make docker-build   # Build Docker image
make docker-up      # Start Docker Compose
make docker-down    # Stop Docker Compose
make migrate        # Run migrations
make migrate-fresh  # Fresh migration (drop + migrate)
```

## Postman Collection

Import `postman_collection.json` into Postman to test all API endpoints.
Set the `base_url` variable to `http://localhost:8080/api/v1`.

## Documentation

- `docs/API.md` - Complete API documentation
- `docs/DOCKER.md` - Docker usage guide
- `docs/REPOSITORY.md` - Repository pattern guide
- `docs/RESPONSE_FORMAT.md` - Response format specification

## Build

```bash
go build -o prompt-api.exe cmd/api/main.go
```

## Testing

```bash
go test ./...
```

## License

MIT
