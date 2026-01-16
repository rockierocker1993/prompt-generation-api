# Prompt Generation API - Docker Guide

## Docker Files

- `Dockerfile` - Standard build (PostgreSQL/MySQL)
- `docker-compose.yml` - PostgreSQL setup

## Quick Start

### Using PostgreSQL (Recommended)

```bash
# Build and run
docker-compose up -d

# View logs
docker-compose logs -f app

# Stop
docker-compose down

# Stop and remove volumes
docker-compose down -v
```

### Using MySQL

```bash
docker-compose -f docker-compose.mysql.yml up -d
docker-compose -f docker-compose.mysql.yml logs -f app
docker-compose -f docker-compose.mysql.yml down
```

### Using SQLite

```bash
docker-compose -f docker-compose.sqlite.yml up -d
docker-compose -f docker-compose.sqlite.yml logs -f app
docker-compose -f docker-compose.sqlite.yml down
```

## Access

- API: http://localhost:8080
- Health Check: http://localhost:8080/api/v1/health
- PostgreSQL: localhost:5432
- MySQL: localhost:3306

## Environment Variables

Edit docker-compose file or create `.env`:

```env
PORT=8080
GIN_MODE=release
DB_DRIVER=postgres
DB_HOST=postgres
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=postgres123
DB_NAME=prompt_api
DB_SSLMODE=disable
```

## Build Only

```bash
# Build image
docker build -t prompt-api .

# Run container
docker run -p 8080:8080 \
  -e DB_DRIVER=sqlite \
  -e DB_NAME=prompt_api \
  prompt-api
```

## Troubleshooting

```bash
# Check container status
docker ps

# View logs
docker logs prompt-api-app

# Enter container
docker exec -it prompt-api-app sh

# Restart service
docker-compose restart app

# Rebuild
docker-compose up -d --build
```

## Production Deployment

1. Update environment variables
2. Use secrets for passwords
3. Set `GIN_MODE=release`
4. Configure proper database
5. Set up reverse proxy (nginx)
6. Enable SSL/TLS
