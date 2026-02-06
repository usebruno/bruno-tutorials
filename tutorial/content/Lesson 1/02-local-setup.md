---
title: 2. Local Microservices Setup
type: docs
weight: 2
---

Before we start using Bruno, we need an API to test against. We will be using the **Doggy Daycare** microservice, which is designed specifically for this tutorial.

## About Doggy Daycare

Doggy Daycare is a comprehensive microservice designed to demonstrate various API patterns including REST, GraphQL, and gRPC. It manages dog profiles, tracks their daily attendance, handles social connections, and streams activity feeds.

### API Routes

Here is the complete list of available endpoints:

| Domain | Protocol | Method | Route / RPC | Description |
| :--- | :--- | :--- | :--- | :--- |
| **Dogs** | REST | `POST` | `/dogs` | Create a new dog profile. |
| | | `GET` | `/dogs` | List all dogs. |
| | | `GET` | `/dogs/{id}` | Get details of a specific dog. |
| | | `PATCH` | `/dogs/{id}` | Update a dog profile. |
| | | `DELETE` | `/dogs/{id}` | Delete a dog profile. |
| **Attendance** | REST | `GET` | `/dogs/{id}/stays` | List past stays for a dog. |
| | | `GET` | `/stays/current` | List all currently active stays. |
| | | `GET` | `/ws/attendance` | WebSocket for real-time update events. |
| | | `POST` | `/dogs/{id}/checkin` | Check-in a dog (**Auth Required**). |
| | | `POST` | `/dogs/{id}/checkout` | Check-out a dog (**Auth Required**). |
| | | `POST` | `/stays/{stayId}/checkout`| Check-out by Stay ID (**Auth Required**). |
| **Social** | GraphQL | `POST` | `/graphql` | Endpoint for queries and mutations. |
| | | `GET` | `/playground` | Interactive GraphQL Playground. |
| **Feed** | gRPC | `RPC` | `CreatePost` | Create a new activity post. |
| | | `RPC` | `GetFeed` | Stream the activity feed. |

{{< callout type="info" >}}
  **Note**: 
  The "Protected" Attendance routes require an Authorization header with the value `Bearer my-secret-token`.
{{< /callout >}}

## Prerequisites

- **Go 1.25+**: You need to have Go installed to run the backend. Verify with `go version`.
- **Git**: To clone the repository.

## Project Structure

The project contains several components:
    - `main.go`: The entry point for the REST API and WebSockets.
    - `internal/platform/`: Contains the server and db logic microservice.
    - `tutorial/`: This tutorial.
    - `scripts/`: The scripts for the microservice.
    - `.github/`: The GitHub Actions for the microservice.
    - `tests/collection`: The collection for the microservice which is run in a GitHub Actions pipeline.

## Running and Verifying the Backend

Before we can start using Bruno, we need a service we can send requests to. We will start the backend server included in the repository.

{{% steps %}}

### Clone the Repository

If you haven't already, clone the `Bruno-Doggy-Daycare` repository.

```bash
git clone https://github.com/bruno-doggy-daycare/bruno-doggy-daycare.git
```

### Build the Server Binary

```bash
./scripts/build.sh
```

Then run the server:

```bash
./api_server
```

To verify that it's running, open a separate terminal and run:

```bash
curl http://localhost:8080/health
```

### Verify the Functionality

Close the server terminal and run the following to verify that the server is running correctly:

```bash
./scripts/verify.sh
```

{{< callout type="warning" >}}
  **Note**: 
  The script launches the server in the background. Make sure that nothing is listening on ports `8080` and `50051` before running the script.
{{< /callout >}}

{{% /steps %}}