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

In the terminal, navigate to the project root directory and run the build script:

```bash
./scripts/build.sh
```

which outputs:

```bash
Building api_server...
Built api_server
Build complete!
```

Then run the server:

```bash
./api_server
```

which outputs:

```bash
Starting server on :8080
Starting gRPC server on :50051
```

{{< callout type="info" >}}
  **Note**: 
  On the initial run, the server will create a new database file named `doggy-daycare.db` in the project root directory.
{{< /callout >}}

To verify that it's running, open a separate terminal and run:

```bash
curl http://localhost:8080/health
```

which outputs:

```bash
OK
```

### Verify the Functionality

Kill the server process and run the following to verify that the server is running correctly:

```bash
./scripts/verify.sh
```

which outputs:

```bash
2026/02/07 17:47:58 Starting server on :8080
2026/02/07 17:47:58 Starting gRPC server on :50051
Creating Dog...
2026/02/07 17:48:00 [request-000001] "POST http://localhost:8080/dogs HTTP/1.1" from [::1]:49268 - 201 253B in 8.394797ms
{"id":"8291d650-69b4-4946-8253-5583f59311f5","name":"Bruno","breed":"Golden Retriever","owner_id":"user1","birthdate":"2020-01-01","notes":"Good boy","created_at":"2026-02-07T17:48:00.059531049-06:00","updated_at":"2026-02-07T17:48:00.059531049-06:00"}
Getting Dog...
2026/02/07 17:48:00 [request-000002] "GET http://localhost:8080/dogs/8291d650-69b4-4946-8253-5583f59311f5 HTTP/1.1" from [::1]:49280 - 200 253B in 237.492µs
{
  "id": "8291d650-69b4-4946-8253-5583f59311f5",
  "name": "Bruno",
  "breed": "Golden Retriever",
  "owner_id": "user1",
  "birthdate": "2020-01-01",
  "notes": "Good boy",
  "created_at": "2026-02-07T17:48:00.059531049-06:00",
  "updated_at": "2026-02-07T17:48:00.059531049-06:00"
}
Checking In...
2026/02/07 17:48:00 [request-000003] "POST http://localhost:8080/dogs/8291d650-69b4-4946-8253-5583f59311f5/checkin HTTP/1.1" from [::1]:49288 - 201 196B in 3.944079ms
{
  "stay_id": "15a63609-5c7b-420f-84bb-03e03d930d5c",
  "dog_id": "8291d650-69b4-4946-8253-5583f59311f5",
  "check_in_at": "2026-02-07T17:48:00.08777801-06:00",
  "status": "CHECKED_IN",
  "notes": "Morning shift"
}
Listing Stays...
2026/02/07 17:48:00 [request-000004] "GET http://localhost:8080/dogs/8291d650-69b4-4946-8253-5583f59311f5/stays HTTP/1.1" from [::1]:49302 - 200 198B in 215.902µs
[
  {
    "stay_id": "15a63609-5c7b-420f-84bb-03e03d930d5c",
    "dog_id": "8291d650-69b4-4946-8253-5583f59311f5",
    "check_in_at": "2026-02-07T17:48:00.08777801-06:00",
    "status": "CHECKED_IN",
    "notes": "Morning shift"
  }
]
Creating Post (gRPC)...
{
  "postId": "c6eb0631-3c2f-4bb4-a4e4-c860c8f5c0d6",
  "dogId": "8291d650-69b4-4946-8253-5583f59311f5",
  "content": "Bruno arrived!",
  "type": "ACTIVITY",
  "createdAt": "2026-02-07T23:48:00.608034164Z"
}
Getting Feed (gRPC)...
{
  "postId": "c6eb0631-3c2f-4bb4-a4e4-c860c8f5c0d6",
  "dogId": "8291d650-69b4-4946-8253-5583f59311f5",
  "content": "Bruno arrived!",
  "type": "ACTIVITY",
  "createdAt": "2026-02-07T23:48:00.608034164Z"
}
Adding Friend (GraphQL)...
2026/02/07 17:48:00 [request-000005] "POST http://localhost:8080/dogs HTTP/1.1" from [::1]:34954 - 201 245B in 2.754106ms
2026/02/07 17:48:00 [request-000006] "POST http://localhost:8080/graphql HTTP/1.1" from [::1]:34958 - 200 124B in 3.170879ms
{
  "data": {
    "addFriend": {
      "dog_id_1": "8291d650-69b4-4946-8253-5583f59311f5",
      "dog_id_2": "0f91c1b0-4439-403f-9c50-d6d3a1bc5a26"
    }
  }
}
Listing Friends (GraphQL)...
2026/02/07 17:48:00 [request-000007] "POST http://localhost:8080/graphql HTTP/1.1" from [::1]:34974 - 200 61B in 346.701µs
{
  "data": {
    "friends": [
      "0f91c1b0-4439-403f-9c50-d6d3a1bc5a26"
    ]
  }
}
Checking Out...
2026/02/07 17:48:00 [request-000008] "POST http://localhost:8080/dogs/8291d650-69b4-4946-8253-5583f59311f5/checkout HTTP/1.1" from [::1]:34980 - 200 250B in 2.739409ms
{
  "stay_id": "15a63609-5c7b-420f-84bb-03e03d930d5c",
  "dog_id": "8291d650-69b4-4946-8253-5583f59311f5",
  "check_in_at": "2026-02-07T17:48:00.08777801-06:00",
  "check_out_at": "2026-02-07T17:48:00.719334645-06:00",
  "status": "CHECKED_OUT",
  "notes": "Morning shift"
}
Cleaning up...
Done.
```

{{< callout type="warning" >}}
  **Note**: 
  The script launches the server in the background. Make sure that nothing is listening on ports `8080` and `50051` before running the script.
{{< /callout >}}

{{% /steps %}}