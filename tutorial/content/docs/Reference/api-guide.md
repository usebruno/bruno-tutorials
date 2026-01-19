---
title: "API Guide"
weight: 10
description: "Reference guide for the Doggy Daycare REST API and WebSockets."
---

# API Guide

This guide details the available endpoints for the **Bruno Doggy Daycare** application.

## Base URL

By default, the API server runs on:
`http://localhost:8080`

## Dogs API

Manage dog profiles.

### List Dogs
Retrieve a list of all dogs.

- **Method**: `GET`
- **Path**: `/dogs`
- **Query Parameters**:
  - `ownerId` (optional): Filter by owner ID.
  - `name` (optional): Filter by partial name match.

**Response**:
```json
[
  {
    "id": "uuid-string",
    "name": "Bruno",
    "breed": "Golden Retriever",
    "owner_id": "owner-1",
    "birthdate": "2020-01-01",
    "notes": "Loves treats",
    "created_at": "2024-01-01T12:00:00Z",
    "updated_at": "2024-01-01T12:00:00Z"
  }
]
```

### Create Dog
Register a new dog.

- **Method**: `POST`
- **Path**: `/dogs`
- **Body**:
```json
{
  "name": "Bruno",
  "breed": "Golden Retriever",
  "owner_id": "owner-1",
  "birthdate": "2020-01-01",
  "notes": "Loves treats"
}
```

### Get Dog
Retrieve a specific dog's profile.

- **Method**: `GET`
- **Path**: `/dogs/{id}`

### Update Dog
Update an existing dog's profile.

- **Method**: `PATCH`
- **Path**: `/dogs/{id}`
- **Body** (fields are optional):
```json
{
  "notes": "Updated notes"
}
```

### Delete Dog
Remove a dog profile.

- **Method**: `DELETE`
- **Path**: `/dogs/{id}`

---

## Attendance API

Track dog check-ins and check-outs.

### Check In
Check a dog into the daycare.

- **Method**: `POST`
- **Path**: `/dogs/{id}/checkin`
- **Body**:
```json
{
  "notes": "Brought own lunch"
}
```

### Check Out
Check a dog out using the Stay ID.

- **Method**: `POST`
- **Path**: `/stays/{stayId}/checkout`

### Check Out (By Dog ID)
Convenience endpoint to check out a dog using their Dog ID.

- **Method**: `POST`
- **Path**: `/dogs/{id}/checkout`

### List Dog Stays
Get history of stays for a specific dog.

- **Method**: `GET`
- **Path**: `/dogs/{id}/stays`

### List Current Stays
Get a list of all dogs currently checking in.

- **Method**: `GET`
- **Path**: `/stays/current`

---

## Social API

Manage friendships between dogs.

### List Friends
Get a dog's friends.

- **Method**: `GET`
- **Path**: `/dogs/{id}/friends`

### Add Friend
Create a friendship.

- **Method**: `POST`
- **Path**: `/dogs/{id}/friends/{friendId}`

### Remove Friend
Remove a friendship.

- **Method**: `DELETE`
- **Path**: `/dogs/{id}/friends/{friendId}`

---

## Feed API

Post updates and view the activity feed.

### Get Feed
Retrieve posts for a dog (including friends' posts).

- **Method**: `GET`
- **Path**: `/dogs/{id}/feed`
- **Query Parameters**:
  - `limit` (default: 10)
  - `offset` (default: 0)

### Create Post
Create a new post for a dog.

- **Method**: `POST`
- **Path**: `/dogs/{id}/posts`
- **Body**:
```json
{
  "content": "Having a great time!",
  "media_url": "http://example.com/photo.jpg",
  "type": "image"
}
```

---

## WebSockets

Real-time updates.

### Attendance Stream
Receive real-time check-in/check-out events.

- **URL**: `ws://localhost:8080/ws/attendance`
- **Events**:
  - `CHECK_IN`
  - `CHECK_OUT`

**Payload Example**:
```json
{
  "type": "CHECK_IN",
  "timestamp": "2024-01-01T12:00:00Z",
  "payload": {
    "stay_id": "...",
    "dog_id": "...",
    "status": "CHECKED_IN"
  }
}
```

### Feed Stream
Receive real-time feed posts.

- **URL**: `ws://localhost:8080/ws/feed`
- **Payload**: JSON object representing the new `Post`.

---

## gRPC Services

High-performance RPC services. Listening on port `50051`.

### Feed Service
**Service**: `feed.FeedService`

#### CreatePost
Create a new post.
- **RPC**: `CreatePost`
- **Request**:
  ```json
  {
    "dog_id": "string",
    "content": "string",
    "type": "string",
    "media_url": "string"
  }
  ```
- **Response**: `Post` object.

#### GetFeed
Stream posts for a dog.
- **RPC**: `GetFeed` (Server Streaming)
- **Request**:
  ```json
  {
    "dog_id": "string",
    "limit": 10,
    "offset": 0
  }
  ```
- **Response Stream**: Series of `Post` objects.

---

## GraphQL API

Flexible data querying for the Social Service.
- **Endpoint**: `http://localhost:8080/graphql`
- **Playground**: `http://localhost:8080/playground`

### Queries

#### friends
List friends of a dog.
```graphql
query {
  friends(dogID: "string")
}
```

### Mutations

#### addFriend
Add a new friendship.
```graphql
mutation {
  addFriend(dogID: "string", friendID: "string") {
    dog_id_1
    dog_id_2
    created_at
  }
}
```

#### removeFriend
Remove a friendship.
```graphql
mutation {
  removeFriend(dogID: "string", friendID: "string")
}
```

