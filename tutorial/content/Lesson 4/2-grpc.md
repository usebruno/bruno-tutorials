---
title: "2. gRPC Requests"
weight: 2
---

gRPC is a high-performance framework that uses Protocol Buffers (protobuf) for service definition. Our Doggy Daycare app uses gRPC for the **Feed Service**.

## Creating a gRPC Request

{{% steps %}}

### New Request
Click on **New Request**.
### Select Type
Select **gRPC Request**.
### Set Name
Name it `Create Post`.

{{% /steps %}}

## Configuring the Request

{{% steps %}}

### Enter URL
**URL**: `localhost:50051`.
   - *Note: gRPC often runs on a different port than the REST API.*

### Use Reflection
Use reflection: 
   - Check the box next to **Use reflection**.
   - This allows Bruno to automatically discover available services and methods.

   *Note: If reflection is not supported you can import a proto file*

### Select Method
**Method Selection**:
   - Service: `feed.FeedService`
   - Method: `CreatePost`

{{% /steps %}}

## Making a Unary Call

{{% steps %}}

### Enter Body
**Message Body**: Enter the JSON representation of the protobuf message:
   ```json
   {
     "dog_id": "1",
     "content": "Having a great time!",
     "type": "text",
     "media_url": ""
   }
   ```
### Invoke
Click **Invoke** (->).
### Verify Response
You should see the created Post object in the response.

{{% /steps %}}

## Making a Server Streaming Call

{{% steps %}}

### Create Request
Create another gRPC Request named `Get Feed`.
### Enter URL
**URL**: `localhost:50051`.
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

{{% /steps %}}
