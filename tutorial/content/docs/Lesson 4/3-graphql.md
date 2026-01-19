---
title: "3. GraphQL Queries"
weight: 3
---

# GraphQL Queries

GraphQL allows clients to request exactly the data they need. Our **Social Service** uses GraphQL to manage friendships.

## Creating a GraphQL Request

1. Click on **New Request**.
2. Select **GraphQL Request**.
3. Name it `Social Graph`.

## Configuring the Endpoint

1. **URL**: `http://localhost:8080/graphql`
   - *Note: This is an HTTP endpoint, but Bruno treats it specifically for GraphQL capabilities.*

## Schema Fetching

1. Bruno can introspect the schema.
2. Click the **Schema** tab or the "Refresh Schema" button/icon if available.
3. Once loaded, you can see Docs on the right side.

## Running a Mutation (Add Friend)

1. In the Query pane, enter:
   ```graphql
   mutation AddFriend($dog: String!, $friend: String!) {
     addFriend(dogID: $dog, friendID: $friend) {
       dog_id_1
       dog_id_2
       created_at
     }
   }
   ```
2. In the **Variables** pane (bottom):
   ```json
   {
     "dog": "1",
     "friend": "2"
   }
   ```
3. Click **Execute** (Play button).

## Running a Query (List Friends)

1. Create a new request `List Friends`.
2. Query:
   ```graphql
   query ListFriends($dog: String!) {
     friends(dogID: $dog)
   }
   ```
3. Variables:
   ```json
   {
     "dog": "1"
   }
   ```
4. Execute to see the list of friend IDs.
