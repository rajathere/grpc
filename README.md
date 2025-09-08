# gRPC vs REST Performance Benchmark

This project benchmarks and compares the performance of gRPC vs REST APIs using Go microservices orchestrated with Docker Compose.

## Project Architecture

The project consists of four microservices:

- **grpc-server**: gRPC server that handles benchmark requests
- **grpc-client**: Client that sends 10,000 requests to the gRPC server and measures performance
- **rest-server**: HTTP/1.1 REST server with a `/benchmark` endpoint
- **rest-client**: Client that sends 10,000 requests to the REST server and measures performance

Both client services perform identical benchmarking operations and output detailed performance metrics.

## Project Structure

```
├── proto/
│   └── benchmark.proto          # Protocol buffer definitions
├── grpc-server/
│   ├── main.go                 # gRPC server implementation
│   └── Dockerfile              # Multi-stage Docker build
├── grpc-client/
│   ├── main.go                 # gRPC client with benchmarking
│   └── Dockerfile              # Multi-stage Docker build
├── rest-server/
│   ├── main.go                 # REST server implementation
│   └── Dockerfile              # Multi-stage Docker build
├── rest-client/
│   ├── main.go                 # REST client with benchmarking
│   └── Dockerfile              # Multi-stage Docker build
├── docker-compose.yml          # Service orchestration
├── go.mod                      # Go module dependencies
├── go.sum                      # Go module checksums
├── generate-proto.sh           # Protocol buffer code generation
└── README.md                   # This file
```

## Payload Structure

Both gRPC and REST services use equivalent data structures:

- **id**: string (UUID-like identifier)
- **name**: string (descriptive name)
- **timestamp**: int64 (Unix timestamp in nanoseconds)
- **data**: bytes (1KB of random data)

The gRPC service uses Protocol Buffers while the REST service uses JSON.

## Benchmark Metrics

Both client services output the following performance metrics:

- Total requests sent (10,000)
- Successful requests count
- Total time taken (seconds)
- Requests Per Second (RPS)
- Average latency (milliseconds)
- Median latency - p50 (milliseconds)
- 90th percentile latency - p90 (milliseconds)
- 99th percentile latency - p99 (milliseconds)

## Prerequisites

- Docker
- Docker Compose
- Protocol Buffers compiler (protoc) - for local development

## Running the Benchmark

### Using Docker Compose (Recommended)

1. Clone or download this project to your local machine
2. Navigate to the project directory
3. Run the complete benchmark:

```bash
docker-compose up --build
```

This will:
- Build all four services with optimized Docker images
- Start the gRPC and REST servers
- Wait for servers to be healthy
- Run both client benchmarks simultaneously
- Display performance results for both gRPC and REST

### Individual Service Testing

To run individual services for testing:

```bash
# Start only servers
docker-compose up --build grpc-server rest-server

# Run only gRPC benchmark
docker-compose up --build grpc-server grpc-client

# Run only REST benchmark
docker-compose up --build rest-server rest-client
```

### Local Development

For local development and protobuf generation:

```bash
# Generate Go code from protobuf (requires protoc)
./generate-proto.sh

# Run services locally (requires Go 1.21+)
go mod tidy
go run grpc-server/main.go  # Terminal 1
go run grpc-client/main.go  # Terminal 2
```

## Understanding the Results

The benchmark results will help you understand:

- **Throughput**: Requests Per Second (RPS) indicates how many requests each protocol can handle
- **Latency Distribution**: Average, median, p90, and p99 latencies show response time characteristics
- **Efficiency**: Compare resource usage and performance between gRPC and REST

### Expected Performance Characteristics

- **gRPC** typically shows:
  - Higher throughput (RPS)
  - Lower latency due to binary protocol
  - Better performance under high load
  - HTTP/2 multiplexing benefits

- **REST** typically shows:
  - Good performance for simple requests
  - Higher latency due to JSON parsing
  - HTTP/1.1 connection overhead
  - More familiar debugging with standard tools

## Configuration

### Modifying Request Count

To change the number of benchmark requests, edit the `numRequests` constant in:
- `grpc-client/main.go`
- `rest-client/main.go`

### Modifying Payload Size

To change the payload size, edit the `dataSize` constant in:
- `grpc-client/main.go`
- `rest-client/main.go`

### Server Ports

- gRPC Server: `50051`
- REST Server: `8080`

## Troubleshooting

### Build Issues

If you encounter build issues:

```bash
# Clean up containers and rebuild
docker-compose down
docker system prune -f
docker-compose up --build
```

### Protocol Buffer Issues

If protobuf generation fails:

```bash
# Install protoc on Ubuntu/Debian
sudo apt-get install protobuf-compiler

# Install protoc on macOS
brew install protobuf

# Regenerate Go code
./generate-proto.sh
```

### Health Check Failures

If services fail health checks:
- Ensure no other services are using ports 8080 or 50051
- Check Docker logs: `docker-compose logs [service-name]`

## License

This project is provided as-is for educational and benchmarking purposes.