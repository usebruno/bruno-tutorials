---
title: "1. WebSockets"
weight: 1
---

# WebSocket Connections

WebSockets allow for full-duplex communication channels over a single TCP connection. In our Doggy Daycare app, we use WebSockets to stream attendance events (Check-In/Check-Out).

## Creating a WebSocket Request

1. Click on the **New Request** button.
2. Select **WebSocket Request** (often denoted by `WS` in the dropdown or separate tab).
3. Set the Request Name to `Attendance Stream`.

## Configuring the Connection

1. **URL**: Enter the WebSocket URL:
   ```
   ws://localhost:8080/ws/attendance
   ```
   *Note: Ensure your environment variable `base_url` is not used here unless it lacks the `http` protocol, or manually change `http` to `ws`.*

2. **Connect**: Click the **Connect** button (often a "Play" icon).
   - You should see a "Connected" status in the response pane.

## Testing Events

To see data flowing:
1. Open a separate request tab.
2. Run the `Check-In` request (created in previous lessons) for a dog.
   - e.g., `POST /dogs/1/checkin`
3. Switch back to the WebSocket request tab.
4. You should see a JSON message appear in the **Messages** pane, looking like:
   ```json
   {
     "type": "CHECK_IN",
     "timestamp": "2023-10-27T10:00:00Z",
     "payload": { ... }
   }
   ```
