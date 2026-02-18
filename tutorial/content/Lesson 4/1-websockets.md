---
title: "1. WebSockets"
type: docs
weight: 1
---

{{< callout type="info" >}}
  **What You'll Learn**: What WebSockets are, how they differ from regular HTTP, and how to use Bruno to connect to a WebSocket endpoint and observe real-time events.
{{< /callout >}}

## What Are WebSockets?

WebSockets allow for **full-duplex communication** channels over a single TCP connection. Unlike HTTP where the client sends a request and waits for a response, WebSockets establish a persistent connection where both the client and server can send messages at any time.

| Feature | HTTP | WebSocket |
|:--------|:-----|:----------|
| **Connection** | Short-lived (per request) | Persistent |
| **Direction** | Client → Server (request/response) | Bidirectional |
| **Use Case** | CRUD operations, data fetching | Real-time updates, live feeds |
| **Protocol** | `http://` / `https://` | `ws://` / `wss://` |

In our Doggy Daycare app, we use WebSockets to stream attendance events (Check-In/Check-Out) in real-time. When a dog is checked in or out, all connected WebSocket clients receive the event immediately — no polling required.

## Creating a WebSocket Request

{{% steps %}}

### New Request
Create a **New Request** in the `Attendance` folder.
- **Name**: `Attendance Stream`
- **Type**: `WebSocket`
- **URL**: `{{baseURL}}/ws/attendance`.

### Save Request
Save the request by clicking the **Create** button.

### Start the Connection
Click the **Connect** button to start the WebSocket connection. You should see a "Connected" status in the response pane, indicating that a persistent connection has been established with the server.

![WebSocket Request](/images/websocket-request.png)

{{% /steps %}}

## Understanding the Connection Lifecycle

```mermaid
sequenceDiagram
    participant C as Bruno (Client)
    participant S as Doggy Daycare (Server)
    C->>S: WebSocket Handshake (HTTP Upgrade)
    S->>C: 101 Switching Protocols
    Note over C,S: Connection is now open
    S->>C: Event: Dog Checked In
    S->>C: Event: Dog Checked Out
    C->>S: Disconnect
```

1. **Handshake**: Bruno sends an HTTP request with an `Upgrade: websocket` header
2. **Connection**: The server responds with `101 Switching Protocols`, upgrading the connection
3. **Messages**: Both sides can now send messages freely — the server pushes events as they happen
4. **Disconnect**: Either side can close the connection

## Testing Events

To see data flowing through the WebSocket:

{{% steps %}}

### Open Request
Open a separate request tab with the `Check-In` request (created in previous lessons).

### Edit the Check-In Request
Edit the `Check-In` request to use the `{{newDogId}}` variable.

### Run Check-In
Run the `Check-In` request for a dog.
   - e.g., `POST /dogs/{{newDogId}}/checkin`

![Check-In Request](/images/checkin-request.png)

{{< callout type="warning" >}}
  **Note**: Make sure that your authentication method is still set to inherit so the Bearer token is included.
{{< /callout >}}

### Check Stream
Switch back to the WebSocket request tab.
### Observe Message
You should see a JSON message appear in the **Messages** pane. The message contains the attendance event data, including the dog's ID, check-in timestamp, and status.

![WebSocket Message](/images/websocket-message.png)

{{% /steps %}}

{{< callout type="sparkles" >}}
  **Tip**: WebSocket connections remain open until you explicitly disconnect. You can keep the connection open in one tab while making other requests in separate tabs to observe real-time events as they flow in.
{{< /callout >}}