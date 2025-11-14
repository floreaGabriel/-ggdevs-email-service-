# GGDevs Email Service

Production-ready SMTP email service in Go for Kubernetes.Implemented an email smtp service

## Quick Start

### 1. Setup Configuration

```bash
cp .env.example .env
# Edit .env with your SMTP credentials
```

### 2. Run Locally

```bash
# Download dependencies
make deps

# Run the server
make run
```

### 3. Test the API

```bash
# Health check
curl http://localhost:8080/healthz

# Send an email
curl -X POST http://localhost:8080/api/v1/email/send \
  -H "Content-Type: application/json" \
  -d '{
    "to": ["recipient@example.com"],
    "subject": "Test Email",
    "body": "This is a test email from GGDevs Email Service"
  }'
```

## API Endpoints

- `GET /healthz` - Liveness probe (Kubernetes)
- `GET /readyz` - Readiness probe (Kubernetes)
- `POST /api/v1/email/send` - Send email

### Send Email Request

```json
{
  "to": ["user@example.com"],
  "subject": "Email Subject",
  "body": "Email body content",
  "cc": ["optional@example.com"],
  "bcc": ["optional2@example.com"]
}
```

## Project Structure

```
.
├── cmd/
│   └── server/          # Main application entry point
├── internal/
│   ├── api/             # HTTP handlers and routing
│   ├── config/          # Configuration management
│   └── email/           # Email service logic
├── .env.example         # Example environment variables
├── Makefile             # Build and run commands
└── go.mod               # Go module definition
```

## Configuration

All configuration via environment variables (see `.env.example`):

- `PORT` - Server port (default: 8080)
- `SMTP_HOST` - SMTP server hostname
- `SMTP_PORT` - SMTP server port (587 for STARTTLS, 465 for SSL)
- `SMTP_USERNAME` - SMTP username
- `SMTP_PASSWORD` - SMTP password
- `SMTP_FROM` - Default sender email
- `RATE_LIMIT_PER_MINUTE` - Rate limit per minute (default: 60)

## Development

```bash
# Build binary
make build

# Run tests
make test

# Clean artifacts
make clean
```

## Next Steps

This is the **Phase 1** implementation. Future phases:

- **Phase 2:** Queue system for async processing
- **Phase 3:** Retry logic with exponential backoff
- **Phase 4:** Multiple providers with fallback
- **Phase 5:** Prometheus metrics + tracing
- **Phase 6:** Kubernetes deployment manifests
