---
title: "2. gRPC Requests"
type: docs
weight: 2
---

gRPC is a high-performance framework that uses Protocol Buffers (protobuf) for service definition. Our Doggy Daycare app uses gRPC for the **Feed Service**.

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
  **Note**: gRPC often runs on a different port than the REST API.
{{< /callout >}}

{{% /steps %}}

## Configuring the Request

{{% steps %}}

### Use Reflection
Use reflection: 
   - Check the box next to **Use reflection**.
   - This allows Bruno to automatically discover available services and methods.

{{< callout type="info" >}}
  **Note**: If reflection is not supported you can import a proto file
{{< /callout >}}

### Select Method
**Method Selection**:
   - Service: `feed.FeedService`
   - Method: `CreatePost`

![gRPC Method Selection](/images/grpc-method-selection.png)

{{% /steps %}}

## Making a Unary Call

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

### Invoke
Click **Invoke** (->).
### Verify Response
You should see the created Post object in the response.

![gRPC Response](/images/grpc-response.png)

{{% /steps %}}

## Making a Server Streaming Call

{{% steps %}}

### New Request
Create a **New Request** in the `Feed` folder.
- **Name**: `Get Feed`
- **Type**: `gRPC`
- **URL**: `localhost:50051`.
### Save Request
Save the request by clicking the **Create** button.

### Use Reflection
Use reflection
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
As this is a streaming response, you will see messages appear one by one in the response stream pane if there are multiple posts.

![gRPC Streaming Response](/images/grpc-streaming-response.png)

{{% /steps %}}
