#!/bin/bash
set -e

# Create bin directory if it doesn't exist
mkdir -p bin

echo "Building api_server..."
go build -o api_server ./cmd/api
echo "Built api_server"


echo "Build complete!"
