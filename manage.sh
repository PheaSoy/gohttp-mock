#!/bin/bash

# =============================================================================
# GoHTTP Mock Docker Management Scripts
# =============================================================================

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Helper function for colored output
log() {
    echo -e "${GREEN}[$(date +'%Y-%m-%d %H:%M:%S')]${NC} $1"
}

warn() {
    echo -e "${YELLOW}[WARNING]${NC} $1"
}

error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

# =============================================================================
# Build Functions
# =============================================================================

build_image() {
    log "Building GoHTTP Mock Docker image..."
    docker build -t gohttp-mock:latest .
    if [ $? -eq 0 ]; then
        log "✅ Image built successfully"
    else
        error "❌ Failed to build image"
        exit 1
    fi
}

build_and_push() {
    local registry=${1:-"your-registry.com"}
    local tag=${2:-"latest"}

    log "Building and pushing to $registry/gohttp-mock:$tag"

    # Build with multiple tags
    docker build -t gohttp-mock:$tag -t $registry/gohttp-mock:$tag .

    # Push to registry
    docker push $registry/gohttp-mock:$tag

    log "✅ Image pushed to registry"
}

# =============================================================================
# Single Container Functions
# =============================================================================

run_single() {
    local port=${1:-8080}
    local context_path=${2:-"/gohttp-mock"}

    log "Starting single GoHTTP Mock container on port $port"

    docker run -d \
        --name gohttp-mock-single \
        -p $port:9999 \
        -e CONTEXT_PATH="$context_path" \
        -e PORT=9999 \
        --memory=128m \
        --cpus=0.5 \
        --restart unless-stopped \
        gohttp-mock:latest

    log "✅ Container started at http://localhost:$port$context_path"
}

stop_single() {
    log "Stopping single container..."
    docker stop gohttp-mock-single 2>/dev/null
    docker rm gohttp-mock-single 2>/dev/null
    log "✅ Single container stopped"
}

# =============================================================================
# Docker Compose Functions
# =============================================================================

start_all() {
    log "Starting all GoHTTP Mock services with Docker Compose..."

    # Create required directories
    mkdir -p nginx-logs prometheus-data

    # Start all services
    docker-compose up -d

    if [ $? -eq 0 ]; then
        log "✅ All services started successfully"
        log ""
        log "📍 Service URLs:"
        log "   Main Service:    http://localhost:8080/gohttp-mock"
        log "   Service A:       http://localhost:8081/service-a"
        log "   Service B:       http://localhost:8082/service-b"
        log "   Service C:       http://localhost:8083/service-c"
        log "   Chaos Service:   http://localhost:8084/chaos-test"
        log "   HTTPBin Service: http://localhost:8085/httpbin-test"
        log "   Load Balancer:   http://localhost:80"
        log "   Prometheus:      http://localhost:9090"
        log ""
        log "🔍 Check status with: $0 status"
    else
        error "❌ Failed to start services"
        exit 1
    fi
}

stop_all() {
    log "Stopping all services..."
    docker-compose down
    log "✅ All services stopped"
}

restart_all() {
    log "Restarting all services..."
    docker-compose restart
    log "✅ All services restarted"
}

# =============================================================================
# Management Functions
# =============================================================================

status() {
    log "Checking service status..."
    echo ""
    docker-compose ps
    echo ""

    # Check individual service health
    services=("8080" "8081" "8082" "8083" "8084" "8085")
    paths=("/gohttp-mock" "/service-a" "/service-b" "/service-c" "/chaos-test" "/httpbin-test")

    for i in "${!services[@]}"; do
        port=${services[$i]}
        path=${paths[$i]}

        response=$(curl -s -o /dev/null -w "%{http_code}" "http://localhost:$port$path/health" 2>/dev/null)
        if [ "$response" = "200" ]; then
            echo -e "✅ Port $port$path: ${GREEN}Healthy${NC}"
        else
            echo -e "❌ Port $port$path: ${RED}Unhealthy${NC} (HTTP $response)"
        fi
    done
}

logs() {
    local service=${1:-""}

    if [ -z "$service" ]; then
        log "Showing logs for all services..."
        docker-compose logs -f --tail=100
    else
        log "Showing logs for $service..."
        docker-compose logs -f --tail=100 "$service"
    fi
}

scale() {
    local service=${1:-"gohttp-mock-service-a"}
    local replicas=${2:-3}

    log "Scaling $service to $replicas replicas..."
    docker-compose up -d --scale $service=$replicas
    log "✅ Service scaled"
}

# =============================================================================
# Testing Functions
# =============================================================================

test_endpoints() {
    log "Testing all endpoints..."

    # Test main service
    echo "Testing main service..."
    curl -s "http://localhost:8080/gohttp-mock/health" | jq .

    # Test HTTPBin functionality
    echo "Testing HTTPBin endpoints..."
    curl -s "http://localhost:8085/httpbin-test/httpbin/get?test=value" | jq .

    # Test load balancing
    echo "Testing load balancing (5 requests)..."
    for i in {1..5}; do
        curl -s "http://localhost:80/gateway/load-balance" | jq -r .instance_id
    done

    # Test chaos engineering
    echo "Testing circuit breaker..."
    curl -s "http://localhost:8084/chaos-test/gateway/circuit-breaker/30" | jq .

    log "✅ Endpoint testing completed"
}

load_test() {
    local endpoint=${1:-"http://localhost:8080/gohttp-mock/httpbin/get"}
    local requests=${2:-1000}
    local concurrency=${3:-10}

    log "Running load test on $endpoint"
    log "Requests: $requests, Concurrency: $concurrency"

    if command -v ab >/dev/null 2>&1; then
        ab -n $requests -c $concurrency "$endpoint"
    else
        warn "Apache Bench (ab) not found. Install with: apt-get install apache2-utils"
        log "Using curl for basic testing..."

        start_time=$(date +%s)
        for i in $(seq 1 $requests); do
            curl -s "$endpoint" > /dev/null
            if [ $((i % 100)) -eq 0 ]; then
                echo "Completed $i requests..."
            fi
        done
        end_time=$(date +%s)

        duration=$((end_time - start_time))
        rps=$((requests / duration))
        log "Completed $requests requests in ${duration}s (${rps} req/s)"
    fi
}

# =============================================================================
# Monitoring Functions
# =============================================================================

monitor() {
    log "Opening monitoring interfaces..."

    # Check if xdg-open is available (Linux)
    if command -v xdg-open >/dev/null 2>&1; then
        xdg-open "http://localhost:9090" # Prometheus
        xdg-open "http://localhost:8080/gohttp-mock" # Main service
    # Check if open is available (macOS)
    elif command -v open >/dev/null 2>&1; then
        open "http://localhost:9090" # Prometheus
        open "http://localhost:8080/gohttp-mock" # Main service
    else
        log "📍 Open these URLs manually:"
        log "   Prometheus: http://localhost:9090"
        log "   Main Service: http://localhost:8080/gohttp-mock"
    fi
}

stats() {
    log "Fetching service statistics..."

    services=("8080" "8081" "8082" "8083" "8084" "8085")
    paths=("/gohttp-mock" "/service-a" "/service-b" "/service-c" "/chaos-test" "/httpbin-test")
    names=("Main" "Service-A" "Service-B" "Service-C" "Chaos" "HTTPBin")

    echo ""
    printf "%-12s %-8s %-8s %-12s %-10s\n" "Service" "Requests" "RPS" "Avg Time(ms)" "Status"
    printf "%-12s %-8s %-8s %-12s %-10s\n" "--------" "--------" "---" "------------" "------"

    for i in "${!services[@]}"; do
        port=${services[$i]}
        path=${paths[$i]}
        name=${names[$i]}

        stats_data=$(curl -s "http://localhost:$port$path/stats" 2>/dev/null)
        if [ $? -eq 0 ]; then
            requests=$(echo "$stats_data" | jq -r '.stats.request_count // 0')
            rps=$(echo "$stats_data" | jq -r '.stats.requests_per_sec // 0' | xargs printf "%.1f")
            avg_time=$(echo "$stats_data" | jq -r '.stats.avg_response_time_ns // 0' | awk '{printf "%.1f", $1/1000000}')
            printf "%-12s %-8s %-8s %-12s %-10s\n" "$name" "$requests" "$rps" "$avg_time" "✅ UP"
        else
            printf "%-12s %-8s %-8s %-12s %-10s\n" "$name" "-" "-" "-" "❌ DOWN"
        fi
    done
    echo ""
}

cleanup() {
    log "Cleaning up Docker resources..."

    # Stop and remove containers
    docker-compose down --remove-orphans

    # Remove unused images
    docker image prune -f

    # Remove unused volumes
    docker volume prune -f

    # Remove unused networks
    docker network prune -f

    log "✅ Cleanup completed"
}

# =============================================================================
# Backup and Restore Functions
# =============================================================================

backup() {
    local backup_dir="backup-$(date +%Y%m%d-%H%M%S)"

    log "Creating backup in $backup_dir..."
    mkdir -p "$backup_dir"

    # Backup configurations
    cp docker-compose.yml "$backup_dir/"
    cp Dockerfile "$backup_dir/"
    cp nginx.conf "$backup_dir/"
    cp prometheus.yml "$backup_dir/"

    # Backup logs
    cp -r nginx-logs "$backup_dir/" 2>/dev/null || true

    # Export container configurations
    docker-compose config > "$backup_dir/docker-compose-resolved.yml"

    # Create archive
    tar -czf "${backup_dir}.tar.gz" "$backup_dir"
    rm -rf "$backup_dir"

    log "✅ Backup created: ${backup_dir}.tar.gz"
}

# =============================================================================
# Development Functions
# =============================================================================

dev_setup() {
    log "Setting up development environment..."

    # Create necessary directories
    mkdir -p nginx-logs prometheus-data

    # Set permissions
    chmod 755 nginx-logs prometheus-data

    # Create .env file for local development
    cat > .env << EOF
# GoHTTP Mock Development Environment
CONTEXT_PATH=/gohttp-mock
PORT=9999
COMPOSE_PROJECT_NAME=gohttp-mock
EOF

    log "✅ Development environment ready"
    log "Edit .env file to customize settings"
}

rebuild() {
    log "Rebuilding and restarting services..."

    # Build new image
    docker-compose build --no-cache

    # Restart services
    docker-compose up -d --force-recreate

    log "✅ Services rebuilt and restarted"
}

# =============================================================================
# Main Script Logic
# =============================================================================

show_help() {
    echo ""
    echo "🚀 GoHTTP Mock Docker Management Script"
    echo ""
    echo "Usage: $0 [COMMAND] [OPTIONS]"
    echo ""
    echo "Build Commands:"
    echo "  build                     Build Docker image"
    echo "  build-push [registry] [tag] Build and push to registry"
    echo ""
    echo "Single Container Commands:"
    echo "  run [port] [context_path] Run single container (default: 8080 /gohttp-mock)"
    echo "  stop-single               Stop single container"
    echo ""
    echo "Docker Compose Commands:"
    echo "  start                     Start all services"
    echo "  stop                      Stop all services"
    echo "  restart                   Restart all services"
    echo "  status                    Show service status"
    echo "  logs [service]            Show logs (all services or specific)"
    echo "  scale [service] [count]   Scale service replicas"
    echo ""
    echo "Testing Commands:"
    echo "  test                      Test all endpoints"
    echo "  load-test [url] [n] [c]   Run load test (default: 1000 req, 10 concurrent)"
    echo ""
    echo "Monitoring Commands:"
    echo "  monitor                   Open monitoring dashboards"
    echo "  stats                     Show service statistics"
    echo ""
    echo "Maintenance Commands:"
    echo "  cleanup                   Clean up unused Docker resources"
    echo "  backup                    Create configuration backup"
    echo "  dev-setup                 Setup development environment"
    echo "  rebuild                   Rebuild and restart all services"
    echo ""
    echo "Examples:"
    echo "  $0 start                           # Start all services"
    echo "  $0 run 8080 /my-api              # Run single container"
    echo "  $0 load-test http://localhost:8080/gohttp-mock/httpbin/get 5000 20"
    echo "  $0 scale gohttp-mock-service-a 5  # Scale service A to 5 replicas"
    echo "  $0 logs gohttp-mock-main          # Show logs for main service"
    echo ""
}

# Main command dispatcher
case "${1:-help}" in
    "build")
        build_image
        ;;
    "build-push")
        build_and_push "$2" "$3"
        ;;
    "run")
        run_single "$2" "$3"
        ;;
    "stop-single")
        stop_single
        ;;
    "start")
        start_all
        ;;
    "stop")
        stop_all
        ;;
    "restart")
        restart_all
        ;;
    "status")
        status
        ;;
    "logs")
        logs "$2"
        ;;
    "scale")
        scale "$2" "$3"
        ;;
    "test")
        test_endpoints
        ;;
    "load-test")
        load_test "$2" "$3" "$4"
        ;;
    "monitor")
        monitor
        ;;
    "stats")
        stats
        ;;
    "cleanup")
        cleanup
        ;;
    "backup")
        backup
        ;;
    "dev-setup")
        dev_setup
        ;;
    "rebuild")
        rebuild
        ;;
    "help"|"--help"|"-h")
        show_help
        ;;
    *)
        error "Unknown command: $1"
        show_help
        exit 1
        ;;
esac