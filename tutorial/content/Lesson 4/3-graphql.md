---
title: "3. GraphQL Queries"
weight: 3
---

GraphQL allows clients to request exactly the data they need. Our **Social Service** uses GraphQL to manage friendships.

## Creating a GraphQL Request

{{% steps %}}

### New Request
Click on **New Request**.
### Select Type
Select **GraphQL Request**.
### Set Name
Name it `Social Graph`.

{{% /steps %}}

## Configuring the Endpoint

{{% steps %}}

### Enter URL
**URL**: `http://localhost:8080/graphql`
### Select Method
**Method**: Select `POST` from the method dropdown.
   - *Note: While GraphQL can work over GET, POST is the standard for most operations to support large queries.*

{{% /steps %}}

## Schema Fetching

{{% steps %}}

### Introspect
Bruno can introspect the schema.
### Load Schema
Click the **Schema** tab and select Load from Introspection.
_Note: You can also load from file.
### View Docs
Once loaded, you can see Docs on the right side.

{{% /steps %}}

## Running a Mutation (Add Friend)

{{% steps %}}

### Enter Query
In the Query pane, enter:
   ```graphql
   mutation AddFriend($dog: String!, $friend: String!) {
     addFriend(dogID: $dog, friendID: $friend) {
       dog_id_1
       dog_id_2
       created_at
     }
   }
   ```
### Enter Variables
In the **Variables** pane (bottom):
   ```json
   {
     "dog": "1",
     "friend": "2"
   }
   ```
### Execute
Click **Execute** (Play button).

{{% /steps %}}

## Running a Query (List Friends)

{{% steps %}}

### Create Request
Create a new request `List Friends`.
### Enter Query
Query:
   ```graphql
   query ListFriends($dog: String!) {
     friends(dogID: $dog)
   }
   ```
### Enter Variables
Variables:
   ```json
   {
     "dog": "1"
   }
   ```
### Execute
Execute to see the list of friend IDs.

{{% /steps %}}
