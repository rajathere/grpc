# Build stage
FROM golang:1.21-alpine AS builder

WORKDIR /app

# Install protobuf compiler and dependencies
RUN apk add --no-cache protobuf-dev git

# Copy go.mod and go.sum if they exist
COPY go.mod go.sum ./
RUN go mod download

# Install protoc-gen-go and protoc-gen-go-grpc (compatible versions for Go 1.21)
RUN go install google.golang.org/protobuf/cmd/protoc-gen-go@v1.31.0
RUN go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@v1.3.0

# Copy proto files and generate Go code
COPY proto/ ./proto/
RUN protoc --go_out=. --go-grpc_out=. --go_opt=paths=source_relative --go-grpc_opt=paths=source_relative proto/*.proto

# Copy source code
COPY grpc-server/ ./grpc-server/

# Build the application
WORKDIR /app/grpc-server
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o main .

# Final stage
FROM alpine:latest

RUN apk --no-cache add ca-certificates netcat-openbsd
WORKDIR /root/

COPY --from=builder /app/grpc-server/main .

EXPOSE 50051

CMD ["./main"]