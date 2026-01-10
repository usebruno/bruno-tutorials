# Bruno Doggy Daycare

A teaching backend for exploring [Bruno](https://github.com/usebruno/bruno) capabilities with REST and WebSockets.
Use this with the [Hands-On tutorial for Bruno](TODO) to explore Bruno's capabilities.

## Overview

This application simulates a doggy daycare backend with features for:
- **Dogs**: Profile management.
- **Attendance**: Check-in/Check-out tracking and real-time status updates.
- **Social**: Managing friendships between dogs.
- **Feed**: Posting updates and streaming them via WebSockets.

## Running the Application

### Requirements
- Go 1.20+

### Start REST API + WebSockets

```bash
go run cmd/api/main.go
# Server starts on :8080 (default)
```


## Configuration

Configuration is handled via environment variables:
- `PORT`: Port for REST API + WebSockets (default: `8080`)
- `DB_PATH`: Path to SQLite database (default: `doggy_daycare.db`)
