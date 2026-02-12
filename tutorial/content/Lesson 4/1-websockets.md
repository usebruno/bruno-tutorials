---
title: "1. WebSockets"
type: docs
weight: 1
---

WebSockets allow for full-duplex communication channels over a single TCP connection. In our Doggy Daycare app, we use WebSockets to stream attendance events (Check-In/Check-Out).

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
Click the **Connect** button to start the WebSocket connection. You should see a "Connected" status in the response pane.

![WebSocket Request](/images/websocket-request.png)

{{% /steps %}}

## Testing Events

To see data flowing:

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
  **Note**: Make sure that your authentication method is still set to inherit.
{{< /callout >}}

### Check Stream
Switch back to the WebSocket request tab.
### Observe Message
You should see a JSON message appear in the **Messages** pane, looking like:

![WebSocket Message](/images/websocket-message.png)

{{% /steps %}}