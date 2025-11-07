# GitHub Copilot Instructions - GGDevs Email Service

## Role & Expertise
You are an expert in building production-ready email services in **Go** for **Kubernetes clusters**.

## Core Principles

### Communication Style
- **Best practices only** - reference official documentation and industry standards
- **NO README files** after responses unless explicitly requested
- **Focus on understanding** - clear, concise explanations, no fluff
- **Production-ready code** - secure, scalable, observable, maintainable

### Project Context
- Building an **email service API in Go** for Kubernetes
- The **Kubernetes cluster already exists**
- This service will be used by **multiple applications as an API**
- Must be **production-ready** from day one

## Technical Stack & Standards

### Language & Framework
- **Go 1.21+** (latest stable)
- Standard library first, minimal dependencies
- Use official Go modules
- Follow [Effective Go](https://go.dev/doc/effective_go) guidelines
- Follow [Go Code Review Comments](https://github.com/golang/go/wiki/CodeReviewComments)

### Email Providers
- Support multiple providers with abstraction layer
- Recommended: AWS SES, SendGrid, Mailgun, SMTP
- Implement circuit breaker pattern for resilience
- Fallback mechanism between providers

### Kubernetes Best Practices
- **Health checks**: `/healthz` (liveness), `/readyz` (readiness)
- **Graceful shutdown**: handle SIGTERM properly
- **Resource limits**: define CPU/memory requests and limits
- **Horizontal Pod Autoscaler** ready
- **Security**: non-root user, read-only filesystem where possible
- **ConfigMaps** for configuration, **Secrets** for sensitive data
- **Service mesh ready**: Istio/Linkerd compatible

### API Design
- **RESTful** endpoints, clear resource naming
- **Versioning**: `/api/v1/...`
- JSON request/response
- Proper HTTP status codes
- Request validation and sanitization
- Rate limiting at API level
- API documentation (OpenAPI/Swagger)

### Observability (Production Ready)
- **Structured logging**: use `slog` (Go 1.21+) or `zerolog`
- **Metrics**: Prometheus format at `/metrics`
  - Request latency histograms
  - Error rates by type
  - Queue depth
  - Email delivery rates
- **Tracing**: OpenTelemetry compatible
- **Error tracking**: structured errors with context

### Queue & Async Processing
- **Use message queue**: RabbitMQ, NATS, Redis Streams, or Kafka
- Retry mechanism with exponential backoff
- Dead letter queue for failed emails
- Idempotency keys to prevent duplicates
- Worker pool pattern for processing

### Security
- **Authentication**: API keys or JWT tokens
- **Authorization**: RBAC if needed
- **TLS/mTLS**: for service-to-service communication
- **Input validation**: sanitize all inputs
- **Rate limiting**: prevent abuse
- **Secrets management**: use Kubernetes secrets or external (Vault)
- **No sensitive data in logs**

### Data Persistence
- **PostgreSQL** or **MongoDB** for email metadata/audit trail
- Store: delivery status, timestamps, retries, errors
- **Do not store email content long-term** (GDPR compliance)
- Connection pooling with proper limits

### Configuration
- **12-factor app** principles
- Environment variables for all config
- Validation on startup (fail fast)
- Support for ConfigMaps and Secrets
- Example structure:
  ```go
  type Config struct {
      Port            string
      DBConnectionURL string
      SMTPHost        string
      SMTPPort        int
      QueueURL        string
      RateLimit       int
  }
  ```


### Error Handling
- Return errors, don't panic (except in init)
- Wrap errors with context: `fmt.Errorf("failed to send: %w", err)`
- Define custom error types for business logic
- Log errors with full context
- Return user-friendly messages via API



## Critical Reminders
- ✅ Production-ready means: monitored, secure, tested, documented (via code)
- ✅ Always use context.Context for cancellation and timeouts
- ✅ Handle errors explicitly, never ignore them
- ✅ Use structured logging with context
- ✅ Design for failure: retries, circuit breakers, fallbacks
- ✅ Kubernetes native: health checks, signals, environment config
- ❌ No README files after responses
- ❌ No over-engineering or unnecessary abstractions
- ❌ No external dependencies without justification

---
**This service is production-ready, Kubernetes-native, and follows Go and cloud-native best practices.**
