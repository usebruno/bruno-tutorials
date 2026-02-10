---
title: "1. WebSockets"
weight: 1
---

WebSockets allow for full-duplex communication channels over a single TCP connection. In our Doggy Daycare app, we use WebSockets to stream attendance events (Check-In/Check-Out).

## Creating a WebSocket Request

{{% steps %}}

### New Request
Click on the **New Request** button.
### Select Type
Select **WebSocket Request** (often denoted by `WS` in the dropdown or separate tab).
### Set Name
Set the Request Name to `Attendance Stream`.

{{% /steps %}}

## Configuring the Connection

{{% steps %}}

### Enter URL
**URL**: Enter the WebSocket URL:
   ```
   ws://localhost:8080/ws/attendance
   ```
   *Note: Ensure your environment variable `base_url` is not used here unless it lacks the `http` protocol, or manually change `http` to `ws`.*

### Connect
**Connect**: Click the **Connect** button (often a "Play" icon).
   - You should see a "Connected" status in the response pane.

{{% /steps %}}

## Testing Events

To see data flowing:

{{% steps %}}

### Open Request
Open a separate request tab.
### Run Check-In
Run the `Check-In` request (created in previous lessons) for a dog.
   - e.g., `POST /dogs/1/checkin`
### Check Stream
Switch back to the WebSocket request tab.
### Observe Message
You should see a JSON message appear in the **Messages** pane, looking like:

{{% /steps %}}

   ```json
   {
     "type": "CHECK_IN",
     "timestamp": "2023-10-27T10:00:00Z",
     "payload": { ... }
   }
   ```
