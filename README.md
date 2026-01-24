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

### Start REST API + WebSockets

```bash
go run main.go

Starting server on :8080
Starting gRPC server on :50051
```

## Configuration

Configuration is handled via environment variables:
- `PORT`: Port for REST API + WebSockets (default: `8080`)
- `GRPC_PORT`: Port for gRPC server (default: `50051`)
- `DB_PATH`: Path to SQLite database (default: `doggy_daycare.db`)
