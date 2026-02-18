---
title: "2. gRPC Requests"
type: docs
weight: 2
---

{{< callout type="info" >}}
  **What You'll Learn**: What gRPC and Protocol Buffers are, how to configure Bruno for gRPC requests, and how to make both unary and server-streaming calls.
{{< /callout >}}

## What Is gRPC?

gRPC (Google Remote Procedure Call) is a high-performance framework that uses **Protocol Buffers (protobuf)** for service definition and data serialization. It's widely used in microservice architectures where performance and type safety matter.

### gRPC vs REST

| Feature | REST | gRPC |
|:--------|:-----|:-----|
| **Protocol** | HTTP/1.1 or HTTP/2 | HTTP/2 (always) |
| **Data Format** | JSON (text-based) | Protobuf (binary) |
| **Speed** | Good | Faster (smaller payloads) |
| **Streaming** | Limited | Native support (unary, server, client, bidirectional) |
| **Schema** | Optional (OpenAPI) | Required (`.proto` files) |
| **Browser Support** | Native | Requires gRPC-Web proxy |

### Call Types

gRPC supports four communication patterns:

| Type | Description | Our Example |
|:-----|:-----------|:-----------|
| **Unary** | Single request, single response (like REST) | `CreatePost` |
| **Server Streaming** | Single request, stream of responses | `GetFeed` |
| **Client Streaming** | Stream of requests, single response | — |
| **Bidirectional** | Both sides stream simultaneously | — |

Our Doggy Daycare app uses gRPC for the **Feed Service**, which supports both unary (`CreatePost`) and server-streaming (`GetFeed`) calls.

## Creating a gRPC Request

{{% steps %}}

### New Folder
Create a new folder named `Feed`.
### New Request
Create a **New Request** in the `Feed` folder.
- **Name**: `Create Post`
- **Type**: `gRPC`
- **URL**: `localhost:50051`.
### Save Request
Save the request by clicking the **Create** button.

{{< callout type="info" >}}
  **Note**: gRPC typically runs on a different port than the REST API. In our setup, REST runs on `:8080` and gRPC runs on `:50051`.
{{< /callout >}}

{{% /steps %}}

## Configuring the Request

{{% steps %}}

### Use Reflection
Use reflection: 
   - Check the box next to **Use reflection**.
   - This allows Bruno to automatically discover available services and methods by querying the server's reflection API — no need to manually import `.proto` files.

{{< callout type="info" >}}
  **About Reflection**: gRPC reflection is a server-side feature that allows clients to discover available services and methods at runtime. Not all servers support it — if reflection is unavailable, you can import a `.proto` file directly in Bruno.
{{< /callout >}}

### Select Method
**Method Selection**:
   - Service: `feed.FeedService`
   - Method: `CreatePost`

![gRPC Method Selection](/images/grpc-method-selection.png)

{{% /steps %}}

## Making a Unary Call

A **unary call** is the simplest gRPC pattern — one request, one response. It's similar to a regular REST API call.

{{% steps %}}

### Enter Body
**Message Body**: Under the **Message** body tab, enter the JSON representation of the protobuf message:
   ```json
   {
     "dog_id": "1",
     "content": "Having a great time!",
     "type": "text",
     "media_url": ""
   }
   ```

![gRPC Request Body](/images/grpc-request-body.png)

{{< callout type="sparkles" >}}
  **Tip**: Even though gRPC uses binary protobuf on the wire, Bruno lets you write the message in JSON format for convenience. Bruno handles the serialization automatically.
{{< /callout >}}

### Invoke
Click **Invoke** (->).
### Verify Response
You should see the created Post object in the response, including a generated `postId` and timestamp.

![gRPC Response](/images/grpc-response.png)

{{% /steps %}}

## Making a Server Streaming Call

A **server streaming call** sends a single request and receives a stream of responses. This is ideal for fetching feeds, logs, or any data that arrives incrementally.

{{% steps %}}

### New Request
Create a **New Request** in the `Feed` folder.
- **Name**: `Get Feed`
- **Type**: `gRPC`
- **URL**: `localhost:50051`.
### Save Request
Save the request by clicking the **Create** button.

### Use Reflection
Check **Use reflection** to discover available methods.
### Select Method
**Method Selection**:
   - Service: `feed.FeedService`
   - Method: `GetFeed`
### Enter Body
**Message Body**:
   ```json
   {
     "dog_id": "1",
     "limit": 10,
     "offset": 0
   }
   ```
### Invoke
Click **Invoke** (->).
### Verify Stream
As this is a streaming response, you will see messages appear one by one in the response stream pane. Each message is an individual post from the feed. If there are multiple posts, they arrive sequentially.

![gRPC Streaming Response](/images/grpc-streaming-response.png)

{{% /steps %}}

{{< callout type="info" >}}
  **Note**: For server streaming, you can cancel the stream at any time by clicking the **Cancel** button. This is useful if you're streaming a large feed and only need to see the first few results.
{{< /callout >}}
