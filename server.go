package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"math/rand"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"sync/atomic"
	"syscall"
	"time"
)

// Statistics
type Stats struct {
	RequestCount   uint64  `json:"request_count"`
	ResponseTime   uint64  `json:"avg_response_time_ns"`
	RequestsPerSec float64 `json:"requests_per_sec"`
}

// Response structures
type HTTPBinResponse struct {
	Args    map[string]string      `json:"args"`
	Headers map[string]string      `json:"headers"`
	Origin  string                 `json:"origin"`
	URL     string                 `json:"url"`
	Method  string                 `json:"method"`
	Data    string                 `json:"data,omitempty"`
	JSON    map[string]interface{} `json:"json,omitempty"`
}

var (
	stats         Stats
	startTime     = time.Now()
	totalTimeNano uint64
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "9999"
	}

	// Get context path from environment variable
	contextPath := os.Getenv("CONTEXT_PATH")
	if contextPath == "" {
		contextPath = "/gohttp-mock" // Default context path
	}

	// Ensure context path starts with /
	if !strings.HasPrefix(contextPath, "/") {
		contextPath = "/" + contextPath
	}

	server := &http.Server{
		Addr:         ":" + port,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  120 * time.Second,
		Handler:      setupRoutes(contextPath),
	}

	serverErrors := make(chan error, 1)

	go func() {
		log.Printf("🚀 GoHTTP Mock Server listening on %s", server.Addr)
		log.Printf("🏠 Home: http://localhost%s%s/", server.Addr, contextPath)
		log.Printf("📚 Docs: http://localhost%s%s/docs", server.Addr, contextPath)
		log.Printf("💚 Health: http://localhost%s%s/health", server.Addr, contextPath)
		log.Printf("🛣️  Context Path: %s", contextPath)
		serverErrors <- server.ListenAndServe()
	}()

	shutdown := make(chan os.Signal, 1)
	signal.Notify(shutdown, os.Interrupt, syscall.SIGTERM)

	select {
	case err := <-serverErrors:
		log.Fatalf("Error starting server: %v", err)
	case <-shutdown:
		log.Println("Shutting down...")
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := server.Shutdown(ctx); err != nil {
			log.Fatalf("Could not gracefully shutdown: %v", err)
		}
		log.Println("Server stopped")
	}
}

func setupRoutes(contextPath string) *http.ServeMux {
	mux := http.NewServeMux()

	// Helper function to add context path
	path := func(p string) string {
		if p == "/" {
			return contextPath + "/"
		}
		return contextPath + p
	}

	// Documentation
	mux.HandleFunc(path("/"), homeHandler(contextPath))
	mux.HandleFunc(path("/docs"), docsHandler(contextPath))

	// Health & Monitoring
	mux.HandleFunc(path("/health"), healthHandler)
	mux.HandleFunc(path("/stats"), statsHandler)

	// Banking API (simplified)
	mux.HandleFunc(path("/api/v1/auth/login"), authHandler)
	mux.HandleFunc(path("/api/v1/accounts/balance"), balanceHandler)
	mux.HandleFunc(path("/api/v1/payments/transfer"), paymentHandler)

	// HTTPBin endpoints
	mux.HandleFunc(path("/httpbin/get"), httpbinGetHandler)
	mux.HandleFunc(path("/httpbin/post"), httpbinPostHandler)
	mux.HandleFunc(path("/httpbin/headers"), httpbinHeadersHandler)
	mux.HandleFunc(path("/httpbin/delay/"), httpbinDelayHandler)
	mux.HandleFunc(path("/httpbin/status/"), httpbinStatusHandler)

	// Gateway testing endpoints
	mux.HandleFunc(path("/gateway/circuit-breaker/"), circuitBreakerHandler)
	mux.HandleFunc(path("/gateway/timeout/"), timeoutHandler)
	mux.HandleFunc(path("/gateway/retry/"), retryHandler)
	mux.HandleFunc(path("/gateway/load-balance"), loadBalanceHandler)
	mux.HandleFunc(path("/gateway/auth/basic"), basicAuthHandler)
	mux.HandleFunc(path("/gateway/auth/bearer"), bearerAuthHandler)

	// Add a catch-all handler for context path root
	if contextPath != "" {
		mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/" {
				http.Redirect(w, r, contextPath+"/", http.StatusFound)
				return
			}
			http.NotFound(w, r)
		})
	}

	return mux
}

func updateStats(startTime time.Time) {
	duration := time.Since(startTime).Nanoseconds()
	atomic.AddUint64(&stats.RequestCount, 1)
	atomic.AddUint64(&totalTimeNano, uint64(duration))
	if stats.RequestCount > 0 {
		atomic.StoreUint64(&stats.ResponseTime, totalTimeNano/stats.RequestCount)
	}
}

func getClientIP(r *http.Request) string {
	if forwarded := r.Header.Get("X-Forwarded-For"); forwarded != "" {
		return strings.Split(forwarded, ",")[0]
	}
	if realIP := r.Header.Get("X-Real-IP"); realIP != "" {
		return realIP
	}
	return r.RemoteAddr
}

func getHeaders(r *http.Request) map[string]string {
	headers := make(map[string]string)
	for key, values := range r.Header {
		if len(values) > 0 {
			headers[key] = values[0]
		}
	}
	return headers
}

func getQueryParams(r *http.Request) map[string]string {
	params := make(map[string]string)
	for key, values := range r.URL.Query() {
		if len(values) > 0 {
			params[key] = values[0]
		}
	}
	return params
}

// Documentation handlers
func homeHandler(contextPath string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		html := `<!DOCTYPE html>
<html>
<head>
    <title>Gateway Test API</title>
    <style>
        body { font-family: Arial, sans-serif; margin: 40px; background: #f5f5f5; }
        .container { max-width: 800px; margin: 0 auto; background: white; padding: 30px; border-radius: 10px; box-shadow: 0 2px 10px rgba(0,0,0,0.1); }
        h1 { color: #2c3e50; text-align: center; }
        .endpoint { background: #ecf0f1; padding: 15px; margin: 10px 0; border-radius: 5px; border-left: 4px solid #3498db; }
        .method { font-weight: bold; color: #27ae60; }
        .path { font-family: monospace; background: #34495e; color: white; padding: 2px 6px; border-radius: 3px; }
        .stats { background: #e8f4fd; padding: 15px; border-radius: 5px; margin: 20px 0; }
        .btn { display: inline-block; background: #3498db; color: white; padding: 8px 16px; text-decoration: none; border-radius: 4px; margin: 5px; }
        .btn:hover { background: #2980b9; }
        .context-info { background: #f39c12; color: white; padding: 10px; border-radius: 5px; margin: 10px 0; text-align: center; }
    </style>
</head>
<body>
    <div class="container">
        <h1>🚀 Gateway Test API</h1>
        <p>Simple, optimized testing server for Spring Cloud Gateway</p>

        <div class="context-info">
            <strong>📍 Context Path:</strong> ` + contextPath + `
        </div>

        <div class="stats" id="stats">
            <h3>📊 Live Stats</h3>
            <div>Requests: <span id="count">-</span> | RPS: <span id="rps">-</span> | Avg: <span id="avg">-</span>ms</div>
        </div>

        <div style="text-align: center; margin: 20px 0;">
            <a href="` + contextPath + `/docs" class="btn">📚 Full Documentation</a>
            <a href="` + contextPath + `/health" class="btn">💚 Health Check</a>
            <a href="` + contextPath + `/stats" class="btn">📊 Statistics</a>
        </div>

        <h3>🏦 Banking API</h3>
        <div class="endpoint"><span class="method">POST</span> <span class="path">` + contextPath + `/api/v1/auth/login</span> - Authentication</div>
        <div class="endpoint"><span class="method">GET</span> <span class="path">` + contextPath + `/api/v1/accounts/balance</span> - Account balance</div>
        <div class="endpoint"><span class="method">POST</span> <span class="path">` + contextPath + `/api/v1/payments/transfer</span> - Payment transfer</div>

        <h3>🌐 HTTPBin Compatible</h3>
        <div class="endpoint"><span class="method">GET</span> <span class="path">` + contextPath + `/httpbin/get</span> - HTTP GET testing</div>
        <div class="endpoint"><span class="method">POST</span> <span class="path">` + contextPath + `/httpbin/post</span> - HTTP POST testing</div>
        <div class="endpoint"><span class="method">GET</span> <span class="path">` + contextPath + `/httpbin/delay/{seconds}</span> - Response delay</div>
        <div class="endpoint"><span class="method">GET</span> <span class="path">` + contextPath + `/httpbin/status/{code}</span> - Status code testing</div>

        <h3>🔧 Gateway Testing</h3>
        <div class="endpoint"><span class="method">GET</span> <span class="path">` + contextPath + `/gateway/circuit-breaker/{rate}</span> - Circuit breaker testing</div>
        <div class="endpoint"><span class="method">GET</span> <span class="path">` + contextPath + `/gateway/timeout/{seconds}</span> - Timeout testing</div>
        <div class="endpoint"><span class="method">GET</span> <span class="path">` + contextPath + `/gateway/load-balance</span> - Load balancing</div>
        <div class="endpoint"><span class="method">GET</span> <span class="path">` + contextPath + `/gateway/auth/basic</span> - Basic auth (testuser/testpass)</div>
        <div class="endpoint"><span class="method">GET</span> <span class="path">` + contextPath + `/gateway/auth/bearer</span> - Bearer auth (test-token-123)</div>
    </div>

    <script>
        function updateStats() {
            fetch('` + contextPath + `/stats')
                .then(r => r.json())
                .then(data => {
                    document.getElementById('count').textContent = data.stats.request_count || '0';
                    document.getElementById('rps').textContent = (data.stats.requests_per_sec || 0).toFixed(1);
                    document.getElementById('avg').textContent = Math.round((data.stats.avg_response_time_ns || 0) / 1000000);
                })
                .catch(console.error);
        }
        updateStats();
        setInterval(updateStats, 3000);
    </script>
</body>
</html>`
		w.Header().Set("Content-Type", "text/html")
		w.Write([]byte(html))
	}
}

func docsHandler(contextPath string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		startTime := time.Now()
		defer updateStats(startTime)

		// Get the base URL for examples
		baseURL := fmt.Sprintf("http://%s%s", r.Host, contextPath)

		docs := `# Gateway Test API Documentation

## Context Path: ` + contextPath + `

## Quick Test Commands

### Sample Banking API (for realistic testing)
` + "```bash" + `
# Login (requires headers)
curl -X POST ` + baseURL + `/api/v1/auth/login \
  -H "X-Device-ID: device-123" \
  -H "X-Client-ID: client-456" \
  -H "Content-Type: application/json" \
  -d '{"username": "test", "password": "test"}'

# Get balance (requires headers)
curl -H "X-User-ID: user-123" -H "X-Device-ID: device-456" \
  ` + baseURL + `/api/v1/accounts/balance

# Transfer payment
curl -X POST ` + baseURL + `/api/v1/payments/transfer \
  -H "X-User-ID: user-123" -H "X-Device-ID: device-456" \
  -H "Content-Type: application/json" \
  -d '{"amount": 100, "to_account": "acc_002"}'
` + "```" + `

### HTTPBin Compatible Testing
` + "```bash" + `
# GET with parameters
curl "` + baseURL + `/httpbin/get?param1=value1&param2=value2"

# POST with JSON
curl -X POST ` + baseURL + `/httpbin/post \
  -H "Content-Type: application/json" \
  -d '{"test": "data", "number": 123}'

# Headers inspection
curl -H "Custom-Header: test-value" ` + baseURL + `/httpbin/headers

# Delay testing (1-10 seconds)
curl ` + baseURL + `/httpbin/delay/3

# Status code testing
curl ` + baseURL + `/httpbin/status/404
` + "```" + `

### Chaos & Resilience Testing
` + "```bash" + `
# Circuit breaker (0-100% failure rate)
curl ` + baseURL + `/gateway/circuit-breaker/30

# Timeout testing (1-30 seconds)
curl ` + baseURL + `/gateway/timeout/5

# Load balancing simulation
curl ` + baseURL + `/gateway/load-balance

# Authentication testing
curl -u testuser:testpass ` + baseURL + `/gateway/auth/basic
curl -H "Authorization: Bearer test-token-123" ` + baseURL + `/gateway/auth/bearer

# Retry mechanism testing
curl -H "X-Retry-Attempt: 1" ` + baseURL + `/gateway/retry/3
` + "```" + `

## 🔧 Use Cases

### 1. API Gateway Testing
Test your Spring Cloud Gateway, Kong, or Nginx configurations:

` + "```yaml" + `
spring:
  cloud:
    gateway:
      routes:
        - id: mock-backend
          uri: http://localhost:9999
          predicates:
            - Path=` + contextPath + `/api/**,` + contextPath + `/httpbin/**
          filters:
            - StripPrefix=1
            - name: CircuitBreaker
              args:
                name: backend-cb
                fallbackUri: forward:/fallback
` + "```" + `

### 2. Load Testing with Apache Bench
` + "```bash" + `
# Test throughput
ab -n 10000 -c 100 ` + baseURL + `/httpbin/get

# Test with failures
ab -n 1000 -c 50 ` + baseURL + `/gateway/circuit-breaker/20

# Test timeouts
ab -n 500 -c 10 -s 30 ` + baseURL + `/gateway/timeout/2
` + "```" + `

### 3. Chaos Engineering
` + "```bash" + `
# Simulate random failures
for i in {1..100}; do
  curl ` + baseURL + `/gateway/circuit-breaker/25
  sleep 0.1
done

# Test circuit breaker thresholds
watch -n 1 'curl -s ` + baseURL + `/gateway/circuit-breaker/80 | jq .'
` + "```" + `

### 4. Integration Testing in CI/CD
` + "```bash" + `
# Health check
curl -f ` + baseURL + `/health || exit 1

# Functional tests
curl -f ` + baseURL + `/httpbin/get?test=ci
curl -f -u testuser:testpass ` + baseURL + `/gateway/auth/basic
` + "```" + `

## Environment Variables

` + "```bash" + `
# Set custom context path
export CONTEXT_PATH="/my-api"
go run server.go

# Set custom port
export PORT=8080
export CONTEXT_PATH="/gateway-test"
go run server.go
` + "```" + `

## Docker Usage

` + "```bash" + `
# Build
docker build -t gohttp-mock .

# Run with custom context path
docker run -p 8080:9999 -e CONTEXT_PATH="/api" gohttp-mock

# Multiple instances for load balancing/chaos testing
docker run -p 8081:9999 -e CONTEXT_PATH="/backend1" --name mock-1 gohttp-mock
docker run -p 8082:9999 -e CONTEXT_PATH="/backend2" --name mock-2 gohttp-mock
docker run -p 8083:9999 -e CONTEXT_PATH="/backend3" --name mock-3 gohttp-mock

# Docker Compose for complex testing
version: '3.8'
services:
  mock-backend-1:
    image: gohttp-mock
    ports: ["8081:9999"]
    environment:
      CONTEXT_PATH: "/backend1"
  mock-backend-2:
    image: gohttp-mock
    ports: ["8082:9999"]
    environment:
      CONTEXT_PATH: "/backend2"
` + "```"

		w.Header().Set("Content-Type", "text/plain")
		w.Write([]byte(docs))
	}
}

// Health & Monitoring
func healthHandler(w http.ResponseWriter, r *http.Request) {
	startTime := time.Now()
	defer updateStats(startTime)

	health := map[string]interface{}{
		"status":    "UP",
		"service":   "Gateway Test API",
		"timestamp": time.Now().Format(time.RFC3339),
		"uptime":    time.Since(startTime).String(),
		"version":   "1.0.0",
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(health)
}

func statsHandler(w http.ResponseWriter, r *http.Request) {
	elapsed := time.Since(startTime).Seconds()
	if elapsed > 0 {
		stats.RequestsPerSec = float64(stats.RequestCount) / elapsed
	}

	response := map[string]interface{}{
		"stats":     stats,
		"uptime":    time.Since(startTime).String(),
		"timestamp": time.Now().Format(time.RFC3339),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// Banking API handlers
func authHandler(w http.ResponseWriter, r *http.Request) {
	startTime := time.Now()
	defer updateStats(startTime)

	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	deviceID := r.Header.Get("X-Device-ID")
	clientID := r.Header.Get("X-Client-ID")

	if deviceID == "" || clientID == "" {
		http.Error(w, "Missing required headers X-Device-ID and X-Client-ID", http.StatusBadRequest)
		return
	}

	time.Sleep(50 * time.Millisecond) // Simulate processing

	response := map[string]interface{}{
		"token":      fmt.Sprintf("token_%d_%s", time.Now().Unix(), deviceID),
		"expires_at": time.Now().Add(24 * time.Hour).Format(time.RFC3339),
		"user_id":    fmt.Sprintf("user_%s", deviceID),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func balanceHandler(w http.ResponseWriter, r *http.Request) {
	startTime := time.Now()
	defer updateStats(startTime)

	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	userID := r.Header.Get("X-User-ID")
	if userID == "" {
		http.Error(w, "Missing X-User-ID header", http.StatusBadRequest)
		return
	}

	time.Sleep(20 * time.Millisecond)

	response := map[string]interface{}{
		"user_id": userID,
		"accounts": []map[string]interface{}{
			{"id": "acc_001", "name": "Checking", "balance": 2547.89, "type": "CHECKING"},
			{"id": "acc_002", "name": "Savings", "balance": 15234.56, "type": "SAVINGS"},
		},
		"total": 17782.45,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func paymentHandler(w http.ResponseWriter, r *http.Request) {
	startTime := time.Now()
	defer updateStats(startTime)

	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	userID := r.Header.Get("X-User-ID")
	deviceID := r.Header.Get("X-Device-ID")

	if userID == "" || deviceID == "" {
		http.Error(w, "Missing required headers", http.StatusBadRequest)
		return
	}

	time.Sleep(100 * time.Millisecond) // Simulate payment processing

	response := map[string]interface{}{
		"transaction_id": fmt.Sprintf("txn_%d_%s", time.Now().Unix(), userID),
		"status":         "COMPLETED",
		"timestamp":      time.Now().Format(time.RFC3339),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// HTTPBin handlers
func httpbinGetHandler(w http.ResponseWriter, r *http.Request) {
	startTime := time.Now()
	defer updateStats(startTime)

	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	response := HTTPBinResponse{
		Args:    getQueryParams(r),
		Headers: getHeaders(r),
		Origin:  getClientIP(r),
		URL:     r.URL.String(),
		Method:  r.Method,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func httpbinPostHandler(w http.ResponseWriter, r *http.Request) {
	startTime := time.Now()
	defer updateStats(startTime)

	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	body, _ := io.ReadAll(r.Body)
	defer r.Body.Close()

	response := HTTPBinResponse{
		Args:    getQueryParams(r),
		Headers: getHeaders(r),
		Origin:  getClientIP(r),
		URL:     r.URL.String(),
		Method:  r.Method,
		Data:    string(body),
	}

	// Try to parse JSON
	var jsonData map[string]interface{}
	if json.Unmarshal(body, &jsonData) == nil {
		response.JSON = jsonData
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func httpbinHeadersHandler(w http.ResponseWriter, r *http.Request) {
	startTime := time.Now()
	defer updateStats(startTime)

	response := map[string]interface{}{
		"headers": getHeaders(r),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func httpbinDelayHandler(w http.ResponseWriter, r *http.Request) {
	startTime := time.Now()
	defer updateStats(startTime)

	delayStr := strings.TrimPrefix(r.URL.Path, "/httpbin/delay/")
	delay, err := strconv.Atoi(delayStr)
	if err != nil || delay < 0 || delay > 10 {
		delay = 1
	}

	time.Sleep(time.Duration(delay) * time.Second)

	response := map[string]interface{}{
		"args":    getQueryParams(r),
		"headers": getHeaders(r),
		"origin":  getClientIP(r),
		"url":     r.URL.String(),
		"delay":   delay,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func httpbinStatusHandler(w http.ResponseWriter, r *http.Request) {
	startTime := time.Now()
	defer updateStats(startTime)

	statusCode := strings.TrimPrefix(r.URL.Path, "/httpbin/status/")
	code, err := strconv.Atoi(statusCode)
	if err != nil {
		code = 200
	}

	response := map[string]interface{}{
		"code":    code,
		"message": http.StatusText(code),
		"headers": getHeaders(r),
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(response)
}

// Gateway testing handlers
func circuitBreakerHandler(w http.ResponseWriter, r *http.Request) {
	startTime := time.Now()
	defer updateStats(startTime)

	failureRateStr := strings.TrimPrefix(r.URL.Path, "/gateway/circuit-breaker/")
	failureRate, err := strconv.Atoi(failureRateStr)
	if err != nil {
		failureRate = 0
	}

	// Simulate failures based on rate
	shouldFail := rand.Intn(100) < failureRate

	if shouldFail {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"error":        "Simulated circuit breaker failure",
			"failure_rate": failureRate,
			"timestamp":    time.Now().Format(time.RFC3339),
		})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"message":      "Circuit breaker test successful",
		"failure_rate": failureRate,
		"timestamp":    time.Now().Format(time.RFC3339),
	})
}

func timeoutHandler(w http.ResponseWriter, r *http.Request) {
	startTime := time.Now()
	defer updateStats(startTime)

	timeoutStr := strings.TrimPrefix(r.URL.Path, "/gateway/timeout/")
	timeout, err := strconv.Atoi(timeoutStr)
	if err != nil || timeout < 0 || timeout > 30 {
		timeout = 5
	}

	time.Sleep(time.Duration(timeout) * time.Second)

	response := map[string]interface{}{
		"message":     "Timeout test completed",
		"timeout_sec": timeout,
		"timestamp":   time.Now().Format(time.RFC3339),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func retryHandler(w http.ResponseWriter, r *http.Request) {
	startTime := time.Now()
	defer updateStats(startTime)

	retryStr := strings.TrimPrefix(r.URL.Path, "/gateway/retry/")
	retryCount, err := strconv.Atoi(retryStr)
	if err != nil {
		retryCount = 2
	}

	attempt := r.Header.Get("X-Retry-Attempt")
	attemptNum, _ := strconv.Atoi(attempt)

	shouldFail := attemptNum < retryCount

	if shouldFail {
		w.WriteHeader(http.StatusServiceUnavailable)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"error":       "Service temporarily unavailable",
			"retry_after": "2",
			"attempt":     attemptNum,
			"max_retries": retryCount,
			"timestamp":   time.Now().Format(time.RFC3339),
		})
		return
	}

	response := map[string]interface{}{
		"message":     "Retry test successful",
		"attempt":     attemptNum,
		"max_retries": retryCount,
		"timestamp":   time.Now().Format(time.RFC3339),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func loadBalanceHandler(w http.ResponseWriter, r *http.Request) {
	startTime := time.Now()
	defer updateStats(startTime)

	// Simulate different backend instances
	instanceID := fmt.Sprintf("backend-%d", rand.Intn(3)+1)

	response := map[string]interface{}{
		"instance_id": instanceID,
		"message":     "Load balance test endpoint",
		"timestamp":   time.Now().Format(time.RFC3339),
		"request_id":  r.Header.Get("X-Request-ID"),
	}

	w.Header().Set("X-Backend-Instance", instanceID)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func basicAuthHandler(w http.ResponseWriter, r *http.Request) {
	startTime := time.Now()
	defer updateStats(startTime)

	username, password, ok := r.BasicAuth()
	if !ok || username != "testuser" || password != "testpass" {
		w.Header().Set("WWW-Authenticate", `Basic realm="Gateway Test"`)
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"error":   "Unauthorized",
			"message": "Valid credentials required (testuser/testpass)",
		})
		return
	}

	response := map[string]interface{}{
		"message":   "Basic authentication successful",
		"username":  username,
		"timestamp": time.Now().Format(time.RFC3339),
		"auth_type": "basic",
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func bearerAuthHandler(w http.ResponseWriter, r *http.Request) {
	startTime := time.Now()
	defer updateStats(startTime)

	authHeader := r.Header.Get("Authorization")
	validToken := "Bearer test-token-123"

	if authHeader != validToken {
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"error":   "Unauthorized",
			"message": "Valid Bearer token required (test-token-123)",
		})
		return
	}

	response := map[string]interface{}{
		"message":    "Bearer authentication successful",
		"timestamp":  time.Now().Format(time.RFC3339),
		"auth_type":  "bearer",
		"token_info": "Valid token received",
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}