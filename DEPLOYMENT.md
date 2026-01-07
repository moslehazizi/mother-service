# Deployment Guide

This guide explains how to build and deploy the challenge-mother-service using Docker.

## Table of Contents

- [Prerequisites](#prerequisites)
- [Building the Docker Image](#building-the-docker-image)
- [Running with Docker](#running-with-docker)
- [Running with Docker Compose](#running-with-docker-compose)
- [Service Modes](#service-modes)

## Prerequisites

Before deploying, ensure you have:

- **Docker** installed (version 20.10 or later)
- **Docker Compose** installed (version 2.0 or later)
- Access to **PostgreSQL** database
- Access to **Kafka** broker
- A `.env` file with all required environment variables

## Building the Docker Image

### Build from Project Root

From the project root directory, run:

```bash
docker build -f deploy/Dockerfile -t challenge-mother-service:latest .
```

### Build with Specific Tag

For production deployments, use version tags:

```bash
docker build -f deploy/Dockerfile -t challenge-mother-service:v1.0.0 .
```

### Build Process

The Dockerfile uses a multi-stage build:
1. **Builder stage**: Compiles the Go application with CGO enabled (required for Kafka)
2. **Runtime stage**: Creates a minimal Alpine Linux image with only the compiled binary

The final image:
- Runs as non-root user (`appuser`) for security
- Exposes port 8080
- Defaults to running the `serve` command (HTTP server)

## Running with Docker

### Run HTTP Server

To run the HTTP server service:

```bash
docker run -d \
  --name challenge-mother-service \
  -p 8080:8080 \
  --env-file .env \
  challenge-mother-service:latest
```

### Run Jobs Service

To run the background jobs service:

```bash
docker run -d \
  --name challenge-mother-jobs-service \
  --env-file .env \
  --entrypoint ./main \
  challenge-mother-service:latest jobs
```

### Run with Custom Network

If you need to connect to other services on a Docker network:

```bash
# Create network (if it doesn't exist)
docker network create backend

# Run with network
docker run -d \
  --name challenge-mother-service \
  -p 8080:8080 \
  --env-file .env \
  --network backend \
  challenge-mother-service:latest
```

## Running with Docker Compose

Docker Compose is the recommended way to run both services together.

### Prerequisites for Docker Compose

1. **Create the backend network** (if it doesn't exist):
   ```bash
   docker network create backend
   ```

2. **Ensure `.env` file exists** in the project root directory (one level up from `deploy/`)

3. **Update the image tag** in `deploy/docker-compose.yaml`:
   - Replace `TAG_NAME` with your desired tag (e.g., `latest`, `v1.0.0`)

### Start Services

From the `deploy/` directory:

```bash
cd deploy
docker-compose up -d
```

This will start:
- `mother-service`: HTTP server on port 8080
- `mother-jobs-service`: Background jobs processor

### View Logs

```bash
# All services
docker-compose logs -f

# Specific service
docker-compose logs -f mother-service
docker-compose logs -f mother-jobs-service
```

### Stop Services

```bash
docker-compose down
```

### Rebuild and Restart

```bash
docker-compose up -d --build
```

## Service Modes

The service supports two modes:

### 1. HTTP Server Mode (`serve`)

- Default mode when running the container
- Serves HTTP API on port 8080
- Handles API requests (e.g., `/api/v1/factorial/calc`)
- Requires: PostgreSQL and Kafka connections

### 2. Jobs Mode (`jobs`)

- Background job processor
- Consumes messages from Kafka
- Processes asynchronous tasks
- Requires: PostgreSQL and Kafka connections

Both services can run simultaneously using Docker Compose.

