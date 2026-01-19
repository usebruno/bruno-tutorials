---
title: "2. gRPC Requests"
weight: 2
---

# gRPC Requests

gRPC is a high-performance framework that uses Protocol Buffers (protobuf) for service definition. Our Doggy Daycare app uses gRPC for the **Feed Service**.

## Creating a gRPC Request

1. Click on **New Request**.
2. Select **gRPC Request**.
3. Name it `Create Post`.

## Configuring the Request

1. **URL**: `localhost:50051`.
   - *Note: gRPC often runs on a different port than the REST API.*

2. Use reflection: 
   - Check the box next to **Use reflection**.
   - This allows Bruno to automatically discover available services and methods.

Note: If reflection is not supported you can
import a proto file

3. **Method Selection**:
   - Service: `feed.FeedService`
   - Method: `CreatePost`

## Making a Unary Call

1. **Message Body**: Enter the JSON representation of the protobuf message:
   ```json
   {
     "dog_id": "1",
     "content": "Having a great time!",
     "type": "text",
     "media_url": ""
   }
   ```
2. Click **Invoke** (->).
3. You should see the created Post object in the response.

## Making a Server Streaming Call

1. Create another gRPC Request named `Get Feed`.
2. **URL**: `localhost:50051`.
3. Use reflection
4. **Method Selection**:
   - Service: `feed.FeedService`
   - Method: `GetFeed`
5. **Message Body**:
   ```json
   {
     "dog_id": "1",
     "limit": 10,
     "offset": 0
   }
   ```
6. Click **Invoke** (->).
7. As this is a streaming response, you will see messages appear one by one in the response stream pane if there are multiple posts.
