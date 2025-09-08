#!/bin/bash

# Create the proto directory if it doesn't exist
mkdir -p proto

# Generate Go code from protobuf
protoc --go_out=. --go-grpc_out=. --go_opt=paths=source_relative --go-grpc_opt=paths=source_relative proto/benchmark.proto

echo "Protobuf code generated successfully!"