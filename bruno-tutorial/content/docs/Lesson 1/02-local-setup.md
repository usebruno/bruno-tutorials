---
title: Local Microservices Setup
type: docs
weight: 2
---

# Local Microservices Setup

Before we start using Bruno, we need an API to test against. We will be using the **Doggy Daycare** microservice, which is designed specifically for this tutorial.

## Prerequisites

- **Go 1.20+**: You need to have Go installed to run the backend. Verify with `go version`.
- **Git**: To clone the repository.

## Setting up the Project

1.  **Clone the Repository**:
    If you haven't already, clone the `Bruno-Doggy-Daycare` repository.

    ```bash
    git clone https://github.com/bruno-doggy-daycare/bruno-doggy-daycare.git
    ```

2.  **Explore the Project Structure**:
    The project contains several components:
    - `cmd/api`: The entry point for the REST API and WebSockets.
    - `cmd/grpc`: The entry point for the gRPC server.
    - TODO: Add more components as needed.

## Starting the Services

We need to start two separate processes: one for the REST/WebSocket API and one for the gRPC service.

### 1. Start the REST API

Open a terminal and run:

```bash
go run cmd/api/main.go
```

You should see output similar to:
```text
Starting REST API server on :8080...
```

### 2. Start the gRPC Server

Open a **new** terminal window/tab and run:

```bash
go run cmd/grpc/main.go
```

You should see output similar to:
```text
Starting gRPC server on :50051...
```

## Verify the Setup

You can verify the REST API is running by opening your browser or using `curl`:

```bash
# TODO: Add curl command
```

If you receive a `200 OK` or a healthy response, you are ready to proceed!

## Initiate Test Data Entry

TODO: Run a script to create some test data.
