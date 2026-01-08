# Logger Implementation Guide

This document outlines the best practices for implementing and using zap logger in the challenge-mother-service project.

## Table of Contents

- [Overview](#overview)
- [Standard Fields for Grafana](#standard-fields-for-grafana)
- [Project Structure](#project-structure)
- [Initialization](#initialization)
- [Dependency Injection](#dependency-injection)
- [Context-Based Logging](#context-based-logging)
- [Structured Logging](#structured-logging)
- [Error Logging](#error-logging)
- [Performance Considerations](#performance-considerations)
- [Integration Points](#integration-points)
- [Configuration](#configuration)
- [Testing](#testing)
- [Middleware/Interceptors](#middlewareinterceptors)
- [Field Naming Standards](#field-naming-standards)
- [Security & Sensitive Data](#security--sensitive-data)
- [Graceful Shutdown](#graceful-shutdown)
- [Integration with Observability](#integration-with-observability)

## Overview

We use [uber-go/zap](https://github.com/uber-go/zap) for structured logging. Zap provides high-performance, structured, leveled logging that integrates well with observability tools like Grafana/Loki.

## Standard Fields for Grafana

### Essential Fields

These fields should be included in every log entry:

- **`timestamp`** - Log timestamp (ISO 8601 format or Unix epoch)
- **`level`** - Log level (debug, info, warn, error, fatal)
- **`message`** - Human-readable log message
- **`service`** - Service name identifier (e.g., "challenge-mother-service")
- **`trace_id`** / **`span_id`** - Distributed tracing identifiers (if using OpenTelemetry/Jaeger)

### Common Contextual Fields

Use these fields to provide context for operations:

- **`request_id`** / **`correlation_id`** - Unique identifier for tracking requests across services
- **`user_id`** - User identifier (when applicable)
- **`method`** - HTTP method (GET, POST, PUT, DELETE, etc.)
- **`path`** / **`endpoint`** - Request path or API endpoint
- **`status_code`** - HTTP status code
- **`duration`** / **`latency`** - Request duration in milliseconds
- **`ip`** / **`client_ip`** - Client IP address
- **`error`** - Error message (for error logs)
- **`stack_trace`** - Stack trace (for errors, when needed)

### Environment/Operational Fields

Include these for operational visibility:

- **`environment`** - Environment name (dev, staging, prod)
- **`version`** - Application version/build number
- **`host`** / **`hostname`** - Server hostname
- **`pod_name`** / **`container_id`** - Kubernetes pod/container identifier (if applicable)

## Project Structure

### Recommended Directory Structure

```
pkg/
  logger/
    logger.go          # Logger initialization
    context.go         # Context helpers
```

## Initialization

### Early Initialization

Initialize the logger early in your application lifecycle, preferably in `main.go` or your application bootstrap function.

### Environment Variables

Make logger configuration environment-driven:

- `LOG_LEVEL` - Log level (debug, info, warn, error, fatal)
- `LOG_FORMAT` - Output format (json, console)
- `LOG_OUTPUT` - Output destination (stdout, file path, or both)

## Using Global Logger (`zap.L()`)

### Best Practice: Use Global Logger

We use `zap.L()` (global logger) instead of dependency injection for simplicity and convenience. The logger is initialized early in the application lifecycle and set as the global logger using `zap.ReplaceGlobals()`.

**DO:**
- Initialize logger early in `main.go` or bootstrap function
- Use `zap.ReplaceGlobals()` to set the global logger
- Use `zap.L()` throughout your codebase
- Access logger from anywhere without passing it around

**DON'T:**
- Pass logger as a parameter (unless you need a different logger instance)
- Store logger in structs (use `zap.L()` directly)
- Create multiple logger instances unnecessarily


### Benefits of Global Logger

- **Simplicity**: No need to pass logger through function calls
- **Convenience**: Access logger from anywhere
- **Less boilerplate**: No need to store logger in every struct
- **Consistent**: Single logger instance across the application

### When to Use Different Logger Instances

Only create separate logger instances if you need:
- Different log levels for different components
- Different output destinations
- Logger with additional fields pre-attached

## Context-Based Logging

### Request-Scoped Fields

Use context to carry request-scoped identifiers and extract them when logging:

1. Store `request_id`, `user_id`, `trace_id` in context at request entry point
2. Create helper functions to extract these from context
3. Automatically add context fields to log entries

### Context Helper Pattern

Create helper functions that:
- Extract fields from context
- Return zap fields ready to use
- Handle missing context gracefully

### Using Context with Global Logger

When using `zap.L()` with context, you have two options:

**Option 1: Extract fields and spread them**
```go
zap.L().Info("processing request",
    zap.String("operation", "do_something"),
    logger.FieldsFromContext(ctx)..., // Spread context fields
)
```

**Option 2: Use WithContext helper (recommended)**
```go
logger.WithContext(ctx).Info("processing request",
    zap.String("operation", "do_something"),
)
```

The `WithContext()` helper automatically extracts all context fields and creates a logger instance with those fields pre-attached.

## Structured Logging

### Always Use Structured Fields

**DO:**
- Use `zap.String()`, `zap.Int()`, `zap.Error()`, `zap.Duration()`, etc.
- Group related fields logically
- Use consistent field names

**DON'T:**
- Use string formatting (`fmt.Sprintf`) for log messages with variables
- Mix structured and unstructured logging
- Use `zap.Sugar()` in hot paths (it's slower)

### Field Grouping

Group related fields together:
- HTTP fields: `method`, `path`, `status_code`, `duration_ms`
- Business logic fields: `user_id`, `operation`, `result`
- Error fields: `error`, `error_type`, `stack_trace`

## Error Logging

### Log Errors with Context

When logging errors:

1. Include the original error with `zap.Error(err)`
2. Add contextual fields explaining what operation failed
3. Use appropriate log levels:
   - **Error**: Recoverable errors, business logic failures
   - **Fatal**: Only when the application must exit (use sparingly)
   - **Warn**: Recoverable issues that should be monitored

### Error Logging Pattern

```go
// Using global logger
zap.L().Error("failed to process factorial",
    zap.Error(err),
    zap.String("operation", "calculate_factorial"),
    zap.Int64("input", n),
    zap.String("request_id", requestID),
)

// With context fields
zap.L().Error("failed to process factorial",
    zap.Error(err),
    zap.String("operation", "calculate_factorial"),
    zap.Int64("input", n),
    logger.FieldsFromContext(ctx)..., // Extract request_id, trace_id, etc. from context
)
```

## Performance Considerations

### Log Level Management

- In **production**: Set level to `Info` or `Warn` (avoid `Debug`)
- In **development**: Use `Debug` for detailed troubleshooting
- Consider log sampling for high-volume debug logs in production

### Performance Tips

- Prefer structured logging over `zap.Sugar()` for better performance
- Avoid logging in tight loops without sampling
- Use appropriate log levels to reduce overhead
- Consider async logging for high-throughput scenarios

## Integration Points

### Where to Add Logging

1. **HTTP Handlers**
   - Log incoming requests: method, path, request_id, client_ip
   - Log responses: status_code, duration, response_size
   - Log errors: error details, stack trace

2. **Use Cases**
   - Log business logic events
   - Log important state changes
   - Log validation failures
   - Log successful operations (at appropriate level)

3. **Repository/DB Layer**
   - Log database connection issues
   - Log query failures (be careful with sensitive data)
   - Log slow queries (if monitoring performance)

4. **External Service Calls**
   - Log API calls: endpoint, method, duration
   - Log timeouts and retries
   - Log rate limiting events

5. **Background Jobs**
   - Log job start: job_id, job_type, parameters
   - Log job completion: duration, result
   - Log job failures: error, retry_count

6. **Kafka Consumer/Producer**
   - Log message consumption: topic, partition, offset
   - Log message production: topic, key, size
   - Log processing errors: error, message_id

## Configuration

### Make Logger Configurable

Add logger configuration to your config package:

```go
type Logger struct {
    Level  string `envconfig:"LOG_LEVEL" default:"info"`
    Format string `envconfig:"LOG_FORMAT" default:"json"` // json or console
    Output string `envconfig:"LOG_OUTPUT" default:"stdout"`
}
```

### Environment-Based Configuration

- **Development**: Console format, Debug level
- **Staging**: JSON format, Info level
- **Production**: JSON format, Info/Warn level

## Middleware/Interceptors

### HTTP Logging Middleware

Create middleware that:
- Logs all incoming HTTP requests
- Calculates request duration
- Logs response status and size
- Extracts and logs request_id from headers/context
- Handles panics and logs them

### gRPC Interceptors

If using gRPC:
- Create unary/stream interceptors for logging
- Log RPC method, duration, status code
- Extract tracing information from metadata

## Field Naming Standards

### Naming Convention

- Use **snake_case** for all field names (recommended for JSON)
- Document standard field names in this file or a separate constants file
- Use constants for common field names to avoid typos

### Standard Field Names

Create a constants file with standard field names:

```go
const (
    FieldService     = "service"
    FieldRequestID   = "request_id"
    FieldUserID      = "user_id"
    FieldMethod      = "method"
    FieldPath        = "path"
    FieldStatusCode  = "status_code"
    FieldDuration    = "duration_ms"
    FieldError       = "error"
    FieldTraceID     = "trace_id"
    FieldSpanID      = "span_id"
    // ... more fields
)
```

## Security & Sensitive Data

### Never Log Sensitive Information

**NEVER log:**
- Passwords
- API keys or tokens
- Credit card numbers
- Social security numbers
- Authentication tokens (unless necessary for debugging, then mask them)

### Data Sanitization

- Create sanitization helpers for user input
- Mask sensitive fields (show only last 4 digits, etc.)
- Be careful with PII (Personally Identifiable Information)
- Consider data retention policies

### Sanitization Pattern

```go
func SanitizeEmail(email string) string {
    // Mask email for logging
    // e.g., "user@example.com" -> "u***@example.com"
}
```

## Graceful Shutdown

### Flush Logs on Shutdown

During graceful shutdown:

1. Call `logger.Sync()` to ensure all buffered logs are written
2. Handle the error from `Sync()` appropriately
3. Don't block shutdown for too long (consider timeout)

### Shutdown Pattern

```go
func gracefulShutdown() {
    // ... other shutdown logic
    
    // Sync the global logger
    if err := zap.L().Sync(); err != nil {
        // Handle error (may be harmless in some cases)
        // Sync errors on stdout/stderr are often safe to ignore
    }
}
```

## Integration with Observability

### Grafana/Loki Integration

- Ensure JSON format is used for easy parsing
- Use consistent field names across all services
- Include correlation IDs for request tracing
- Structure logs for efficient querying

### Distributed Tracing

- Include `trace_id` and `span_id` in logs
- Match trace IDs with your tracing system (Jaeger, Zipkin, etc.)
- Use context propagation for distributed tracing

### Metrics Correlation

- Include identifiers that can correlate logs with metrics
- Use consistent naming between logs and metrics
- Consider adding metric labels that match log fields

## Example Implementation Flow

1. **Initialize logger** in `main.go` or `cmd/serve.go` based on config
2. **Set global logger** using `zap.ReplaceGlobals(logger)`
3. **Use `zap.L()`** throughout the application (handlers, use cases, repositories, etc.)
4. **Use context** to carry request-scoped identifiers
5. **Extract context fields** using `logger.FieldsFromContext(ctx)` when logging
6. **Log at key points**: entry, exit, errors, important state changes


## Additional Resources

- [Zap Documentation](https://pkg.go.dev/go.uber.org/zap)
- [Zap Best Practices](https://github.com/uber-go/zap/blob/master/FAQ.md)
- [Grafana Loki Documentation](https://grafana.com/docs/loki/latest/)
- [Structured Logging Best Practices](https://www.structlog.org/en/stable/why.html)

## Checklist for Implementation

- [x] Create logger package/module
- [x] Add logger configuration to config package
- [x] Initialize logger in cmd/serve.go and cmd/jobs.go
- [x] Set global logger with zap.ReplaceGlobals()
- [x] Replace all log.Printf with zap.L() calls
- [x] Update all handlers to use zap.L()
- [x] Update all use cases to use zap.L()
- [x] Update all repositories/providers to use zap.L()
- [x] Update pkg/factorial.go to use zap.L()
- [x] Update internal/jobs to use zap.L()
- [x] Create context helpers for request-scoped logging
- [x] Create HTTP logging middleware
- [x] Add standard field name constants
- [x] Update error handling to use structured logging
- [x] Add graceful shutdown log flushing
- [x] Add service field automatically to all logs
- [x] Configure ISO8601 timestamp format
- [x] Update env.example with logger configuration=
- [x] Document field naming standards
- [ ] Review and sanitize sensitive data logging

