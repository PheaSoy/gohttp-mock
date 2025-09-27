# 🚀 GoHTTP Mock Server

[![Go Version](https://img.shields.io/badge/Go-1.21+-blue.svg)](https://golang.org)
[![Docker](https://img.shields.io/badge/Docker-Ready-blue.svg)](https://docker.com)
[![License](https://img.shields.io/badge/License-MIT-green.svg)](LICENSE)
[![Build Status](https://img.shields.io/badge/Build-Passing-brightgreen.svg)](#)

**GoHTTP Mock Server** is a lightweight, feature-rich HTTP testing server designed for developers, QA teams, and DevOps engineers. Perfect for API gateway testing, chaos engineering, load testing, and microservice mocking.

## ✨ Features

### 🎯 **Core Capabilities**
- **HTTPBin Compatible** - Drop-in replacement for httpbin.org
- **Banking API Simulation** - Realistic REST API with authentication
- **Chaos Engineering** - Circuit breakers, timeouts, and failure simulation
- **Load Balancing Testing** - Multiple backend instances
- **Authentication Testing** - Basic Auth and Bearer token support
- **Performance Monitoring** - Real-time metrics and Prometheus integration

### 🔧 **Developer-Friendly**
- **Configurable Context Paths** - Multi-tenant support
- **Resource Limits** - Docker resource constraints
- **Health Checks** - Built-in monitoring endpoints
- **Live Statistics** - Real-time performance dashboard
- **Management Scripts** - Easy deployment and scaling

### 🌐 **Integration Ready**
- **API Gateway Testing** - Spring Cloud Gateway, Kong, Nginx
- **CI/CD Pipelines** - Automated testing backends
- **Microservice Mocking** - Replace external dependencies
- **Load Testing** - Apache Bench, JMeter, K6 compatible

## 🏃‍♂️ Quick Start

### **Option 1: Run with Go**
```bash
# Clone and run
git clone https://github.com/your-org/gohttp-mock.git
cd gohttp-mock
go run server.go

# Access the service
curl http://localhost:9999/gohttp-mock/health
```

### **Option 2: Docker (Recommended)**
```bash
# Build and run single container
docker build -t gohttp-mock .
docker run -p 8080:9999 gohttp-mock

# Or use management script
chmod +x manage.sh
./manage.sh run 8080 /my-api
```

### **Option 3: Full Stack with Docker Compose**
```bash
# Start complete testing environment
./manage.sh start

# Access services
open http://localhost:8080/gohttp-mock  # Main service
open http://localhost:9090              # Prometheus monitoring
```

## 📋 Table of Contents

- [Installation](#-installation)
- [Usage](#-usage)
- [API Endpoints](#-api-endpoints)
- [Docker Deployment](#-docker-deployment)
- [Configuration](#-configuration)
- [Testing Examples](#-testing-examples)
- [Monitoring](#-monitoring)
- [Contributing](#-contributing)

## 🛠 Installation

### **Prerequisites**
- Go 1.21+ (for source installation)
- Docker & Docker Compose (for containerized deployment)
- curl (for testing)

### **From Source**
```bash
# Clone repository
git clone https://github.com/your-org/gohttp-mock.git
cd gohttp-mock

# Run directly
go mod init gohttp-mock
go run server.go

# Or build binary
go build -o gohttp-mock server.go
./gohttp-mock
```

### **Using Docker**
```bash
# Pull from registry (when available)
docker pull your-registry.com/gohttp-mock:latest

# Or build locally
docker build -t gohttp-mock .
```

### **Environment Variables**
```bash
export CONTEXT_PATH="/gohttp-mock"  # Default: /gohttp-mock
export PORT="9999"                  # Default: 9999
```

## 🎮 Usage

### **Basic Usage**
```bash
# Start server
go run server.go

# Health check
curl http://localhost:9999/gohttp-mock/health

# View documentation
curl http://localhost:9999/gohttp-mock/docs
```

### **Custom Configuration**
```bash
# Custom context path and port
CONTEXT_PATH="/my-service" PORT=8080 go run server.go

# Multiple instances for load balancing
CONTEXT_PATH="/backend-1" PORT=8081 go run server.go &
CONTEXT_PATH="/backend-2" PORT=8082 go run server.go &
CONTEXT_PATH="/backend-3" PORT=8083 go run server.go &
```

## 🌐 API Endpoints

### **Health & Monitoring**
| Method | Path | Description |
|--------|------|-------------|
| `GET` | `/health` | Service health check |
| `GET` | `/stats` | Request statistics |
| `GET` | `/metrics` | Prometheus metrics |

### **Sample Banking API**
| Method | Path | Description | Headers Required |
|--------|------|-------------|------------------|
| `POST` | `/api/v1/auth/login` | User authentication | `X-Device-ID`, `X-Client-ID` |
| `GET` | `/api/v1/accounts/balance` | Account balances | `X-User-ID`, `X-Device-ID` |
| `POST` | `/api/v1/payments/transfer` | Payment processing | `X-User-ID`, `X-Device-ID` |

### **HTTPBin Compatible**
| Method | Path | Description |
|--------|------|-------------|
| `GET` | `/httpbin/get` | HTTP GET testing |
| `POST` | `/httpbin/post` | HTTP POST testing |
| `GET` | `/httpbin/headers` | Header inspection |
| `GET` | `/httpbin/delay/{seconds}` | Response delay (1-10s) |
| `GET` | `/httpbin/status/{code}` | HTTP status testing |

### **Chaos & Resilience Testing**
| Method | Path | Description |
|--------|------|-------------|
| `GET` | `/gateway/circuit-breaker/{rate}` | Circuit breaker (0-100% failure) |
| `GET` | `/gateway/timeout/{seconds}` | Timeout testing (1-30s) |
| `GET` | `/gateway/retry/{attempts}` | Retry mechanism testing |
| `GET` | `/gateway/load-balance` | Load balancing verification |
| `GET` | `/gateway/auth/basic` | Basic auth (testuser/testpass) |
| `GET` | `/gateway/auth/bearer` | Bearer auth (test-token-123) |

## 🐳 Docker Deployment

### **Single Container**
```bash
# Basic deployment
docker run -d \
  --name gohttp-mock \
  -p 8080:9999 \
  -e CONTEXT_PATH="/api" \
  --memory=128m \
  --cpus=0.5 \
  gohttp-mock:latest
```

### **Docker Compose (Recommended)**
```bash
# Start full stack
./manage.sh start

# Services started:
# - Main service (port 8080)
# - Service A, B, C (ports 8081-8083) 
# - Chaos service (port 8084)
# - HTTPBin service (port 8085)
# - Nginx load balancer (port 80)
# - Prometheus monitoring (port 9090)
```

### **Resource Limits**
```yaml
deploy:
  resources:
    limits:
      cpus: '0.3'     # 30% of 1 CPU
      memory: 96M     # 96MB RAM
    reservations:
      cpus: '0.05'    # 5% CPU minimum
      memory: 16M     # 16MB RAM minimum
```

### **Scaling Services**
```bash
# Scale service replicas
./manage.sh scale gohttp-mock-service-a 5

# Check status
./manage.sh status
```

## ⚙️ Configuration

### **Environment Variables**
| Variable | Default | Description |
|----------|---------|-------------|
| `CONTEXT_PATH` | `/gohttp-mock` | URL context path |
| `PORT` | `9999` | Server port |
| `COMPOSE_PROJECT_NAME` | `gohttp-mock` | Docker Compose project name |

### **Docker Compose Override**
Create `docker-compose.override.yml` for custom settings:
```yaml
version: '3.8'
services:
  gohttp-mock-main:
    environment:
      - CONTEXT_PATH=/custom-path
    deploy:
      resources:
        limits:
          memory: 256M
```

## 🧪 Testing Examples

### **Basic HTTP Testing**
```bash
# GET request with parameters
curl "http://localhost:8080/gohttp-mock/httpbin/get?param1=value1&test=true"

# POST request with JSON
curl -X POST http://localhost:8080/gohttp-mock/httpbin/post \
  -H "Content-Type: application/json" \
  -d '{"name": "John", "age": 30}'

# Headers inspection
curl -H "Custom-Header: test-value" \
  http://localhost:8080/gohttp-mock/httpbin/headers
```

### **Banking API Testing**
```bash
# Authentication
curl -X POST http://localhost:8080/gohttp-mock/api/v1/auth/login \
  -H "X-Device-ID: device-123" \
  -H "X-Client-ID: client-456" \
  -H "Content-Type: application/json" \
  -d '{"username": "testuser", "password": "testpass"}'

# Get account balance
curl -H "X-User-ID: user-123" -H "X-Device-ID: device-456" \
  http://localhost:8080/gohttp-mock/api/v1/accounts/balance
```

### **Chaos Engineering**
```bash
# Circuit breaker with 30% failure rate
curl http://localhost:8080/gohttp-mock/gateway/circuit-breaker/30

# Timeout testing (5 second delay)
curl http://localhost:8080/gohttp-mock/gateway/timeout/5

# Authentication testing
curl -u testuser:testpass \
  http://localhost:8080/gohttp-mock/gateway/auth/basic
```

### **Load Testing**
```bash
# Using Apache Bench
ab -n 10000 -c 100 http://localhost:8080/gohttp-mock/httpbin/get

# Using the management script
./manage.sh load-test http://localhost:8080/gohttp-mock/httpbin/get 5000 50

# Circuit breaker load test
for i in {1..100}; do
  curl -s http://localhost:8080/gohttp-mock/gateway/circuit-breaker/25
  sleep 0.1
done
```

## 📊 Monitoring

### **Built-in Dashboard**
Visit `http://localhost:8080/gohttp-mock/` for:
- Live request statistics
- Response time metrics
- Service status
- Interactive endpoint documentation

### **Prometheus Metrics**
```bash
# Metrics endpoint
curl http://localhost:8080/gohttp-mock/metrics

# Key metrics:
# - http_requests_total
# - http_request_duration_nanoseconds  
# - http_requests_per_second
```

### **Service Statistics**
```bash
# Real-time stats
./manage.sh stats

# Individual service stats
curl http://localhost:8081/service-a/stats | jq
```

### **Health Monitoring**
```bash
# Check all services
./manage.sh status

# Individual health checks
curl http://localhost:8080/gohttp-mock/health
curl http://localhost:8081/service-a/health
```

## 🔗 Integration Examples

### **Spring Cloud Gateway**
```yaml
spring:
  cloud:
    gateway:
      routes:
        - id: mock-backend
          uri: http://localhost:8080
          predicates:
            - Path=/gohttp-mock/api/**,/gohttp-mock/httpbin/**
          filters:
            - StripPrefix=1
            - name: CircuitBreaker
              args:
                name: backend-cb
                fallbackUri: forward:/fallback
            - name: Retry
              args:
                retries: 3
                statuses: BAD_GATEWAY,SERVICE_UNAVAILABLE
```

### **Kong API Gateway**
```bash
# Add service
curl -X POST http://localhost:8001/services \
  --data name=gohttp-mock \
  --data url=http://localhost:8080

# Add route
curl -X POST http://localhost:8001/services/gohttp-mock/routes \
  --data paths[]=/mock
```

### **Nginx Load Balancer**
```nginx
upstream gohttp_backends {
    server localhost:8081;
    server localhost:8082;
    server localhost:8083;
}

server {
    listen 80;
    location /api/ {
        proxy_pass http://gohttp_backends;
    }
}
```

### **CI/CD Pipeline (GitHub Actions)**
```yaml
name: API Tests
on: [push, pull_request]

jobs:
  test:
    runs-on: ubuntu-latest
    services:
      gohttp-mock:
        image: gohttp-mock:latest
        ports:
          - 8080:9999
        env:
          CONTEXT_PATH: /test-backend
          
    steps:
      - uses: actions/checkout@v3
      - name: Wait for service
        run: |
          timeout 30 bash -c 'until curl -f http://localhost:8080/test-backend/health; do sleep 1; done'
      - name: Run API tests
        run: |
          curl -f http://localhost:8080/test-backend/httpbin/get
          curl -f -u testuser:testpass http://localhost:8080/test-backend/gateway/auth/basic
```

## 🛠 Management Scripts

The included `manage.sh` script provides comprehensive management:

```bash
# Development
./manage.sh dev-setup    # Setup development environment
./manage.sh build        # Build Docker image
./manage.sh rebuild      # Rebuild and restart services

# Deployment
./manage.sh start        # Start all services
./manage.sh stop         # Stop all services
./manage.sh restart      # Restart all services
./manage.sh status       # Show service status

# Testing
./manage.sh test         # Test all endpoints
./manage.sh load-test    # Run load tests
./manage.sh stats        # Show statistics

# Monitoring
./manage.sh monitor      # Open monitoring dashboards
./manage.sh logs [service] # View logs

# Maintenance
./manage.sh cleanup      # Clean unused resources
./manage.sh backup       # Create configuration backup
./manage.sh scale [service] [count] # Scale services
```

## 🎯 Use Cases

### **API Gateway Testing**
- Test routing, load balancing, circuit breakers
- Validate timeout and retry configurations
- Verify authentication and authorization flows

### **Microservice Development**
- Mock external service dependencies
- Test inter-service communication
- Simulate various failure scenarios

### **Load & Performance Testing**
- Baseline performance benchmarks
- Stress testing with controlled failures
- Response time and throughput validation

### **Chaos Engineering**
- Failure injection and resilience testing
- Circuit breaker threshold validation
- Recovery time measurement

### **CI/CD Integration**
- Automated API testing in pipelines
- Integration test backends
- Contract testing support

### **Training & Education**
- Learn HTTP protocols and REST APIs
- Practice with containerization
- Understand microservice patterns

## 🤝 Contributing

We welcome contributions! Please see our [Contributing Guide](CONTRIBUTING.md) for details.

### **Development Setup**
```bash
# Setup development environment
git clone https://github.com/your-org/gohttp-mock.git
cd gohttp-mock
./manage.sh dev-setup

# Make changes and test
go run server.go
./manage.sh test

# Build and test with Docker
./manage.sh build
./manage.sh start
```

### **Code Style**
- Follow Go conventions (`gofmt`, `golint`)
- Add tests for new features
- Update documentation
- Use conventional commit messages

## 📄 License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## 🙏 Acknowledgments

- Inspired by [httpbin.org](https://httpbin.org) for HTTP testing
- Built with Go's excellent standard library
- Docker and containerization best practices
- Prometheus monitoring integration

## 📞 Support

- **Documentation**: Check the `/docs` endpoint on your running instance
- **Issues**: [GitHub Issues](https://github.com/your-org/gohttp-mock/issues)
- **Discussions**: [GitHub Discussions](https://github.com/your-org/gohttp-mock/discussions)
- **Wiki**: [Project Wiki](https://github.com/your-org/gohttp-mock/wiki)

## 🗺 Roadmap

- [ ] **WebSocket support** for real-time testing
- [ ] **gRPC endpoints** for modern API testing
- [ ] **Database mocking** with SQL interface
- [ ] **Message queue simulation** (RabbitMQ, Kafka)
- [ ] **OAuth 2.0/OIDC flows** for advanced auth testing
- [ ] **GraphQL endpoint** simulation
- [ ] **Distributed tracing** with Jaeger/Zipkin
- [ ] **Custom scripting** with embedded JavaScript

---

**Made with ❤️ for the developer community**

*GoHTTP Mock Server - Making HTTP testing simple, reliable, and fun!*