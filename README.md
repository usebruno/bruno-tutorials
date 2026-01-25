# Bruno Doggy Daycare

A teaching backend for exploring [Bruno](https://github.com/usebruno/bruno) capabilities.
Use this with the [Hands-On tutorial for Bruno](TODO) to explore Bruno's capabilities.

## Overview

This application simulates a doggy daycare backend with features for:
- **Dogs**: Profile management.
- **Attendance**: Check-in/Check-out tracking and real-time status updates.
- **Social**: Managing friendships between dogs.
- **Feed**: Posting updates and streaming them via WebSockets.

## Running the Application

### Requirements
- Go 1.25+

### Building and Verifying

```bash
./scripts/build.sh
Building api_server...
Built api_server
Build complete!
# Creates the api_server binary

./scripts/verify.sh
# Verifys that the microservice is running correctly
# by sending requests to verify several routes
```

### Running the server

```bash
./api_server

Starting server on :8080
Starting gRPC server on :50051
```

To verify that it's running, open a separate terminal and run:

```bash
curl http://localhost:8080/health

OK
```

## Configuration

Configuration is handled via environment variables:
- `PORT`: Port for REST API + WebSockets (default: `8080`)
- `GRPC_PORT`: Port for gRPC server (default: `50051`)
- `DB_PATH`: Path to SQLite database (default: `doggy_daycare.db`)
