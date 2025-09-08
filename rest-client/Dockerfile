# Build stage
FROM golang:1.21-alpine AS builder

WORKDIR /app

# Copy go.mod and go.sum if they exist
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY rest-client/ ./rest-client/

# Build the application
WORKDIR /app/rest-client
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o main .

# Final stage
FROM alpine:latest

RUN apk --no-cache add ca-certificates
WORKDIR /root/

COPY --from=builder /app/rest-client/main .

CMD ["./main"]