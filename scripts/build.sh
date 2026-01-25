#!/bin/bash
set -e

echo "Building api_server..."
go build -o api_server main.go
echo "Built api_server"

echo "Build complete!"
exit 0
