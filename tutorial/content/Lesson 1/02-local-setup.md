---
title: 2. Local Microservices Setup
type: docs
weight: 2
---

Before we start using Bruno, we need an API to test against. We will be using the **Doggy Daycare** microservice, which is designed specifically for this tutorial.

## About Doggy Daycare

Doggy Daycare is a microservice that provides an API for attendance, dogs, feed, and social.

TODO: Add more information about the microservice. Including a table
on the routes and their functionality.

## Prerequisites

- **Go 1.25+**: You need to have Go installed to run the backend. Verify with `go version`.
- **Git**: To clone the repository.

## Setting up the Project

1.  **Clone the Repository**:
    If you haven't already, clone the `Bruno-Doggy-Daycare` repository.

    ```bash
    git clone https://github.com/bruno-doggy-daycare/bruno-doggy-daycare.git
    ```

2.  **Explore the Project Structure**:
    The project contains several components:
    - `main.go`: The entry point for the REST API and WebSockets.
    - `internal/platform/`: Contains the server and db logic microservice.
    - `tutorial/`: This tutorial.
    - `scripts/`: The scripts for the microservice.
    - `.github/`: The GitHub Actions for the microservice.
    - `tests/collection`: The collection for the microservice which is run in a GitHub Actions pipeline.

3.  **Application Routes**:
    The application has the following functionality:
    - `internal/attendance/`: The attendance logic. (REST, WebSocket)
    - `internal/dogs/`: The dogs logic. (REST)
    - `internal/feed/`: The feed logic. (gRPC)
    - `internal/social/`: The social logic. (GraphQL)

## Starting the Services

Before we can start using Bruno, we need a service we can send requests to. We will start the backend server included in the repository.

### Build the Server Binary

```bash
./scripts/build.sh
# This will create the api_server binary
```

Then run the server:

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

### Verify the Functionality

Close the server terminal and run the following to verify that the server is running correctly:

```bash
./scripts/verify.sh
```

_Note: The script launches the server in the background. Make sure that nothing is listening on ports `8080` and `50051` before running the script._
