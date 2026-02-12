---
title: "3. GraphQL Queries"
type: docs
weight: 3
---

GraphQL allows clients to request exactly the data they need. Our **Social Service** uses GraphQL to manage friendships.

## Creating a GraphQL Request

{{% steps %}}


### New Folder
Create a new folder named `Social`.
### New Request
Create a **New Request** in the `Social` folder.
- **Name**: `Social Graph`
- **Type**: `GraphQL`
- **URL**: `http://localhost:8080/graphql`
- **Method**: `POST`
### Save Request
Save the request by clicking the **Create** button.

{{< callout type="info" >}}
  **Note**: While GraphQL can work over GET, POST is the standard for most operations to support large queries.
{{< /callout >}}

{{% /steps %}}

## Schema Fetching

{{% steps %}}

### Introspect
Bruno can introspect the schema.
### Load Schema
Click the **Schema** tab and select Load from Introspection.

![](/images/load-schema.png)

{{< callout type="info" >}}
  **Note**: You can also load from file.
{{< /callout >}}

### View Docs
Once loaded, you can press the **Docs** button on the to view the schema.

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

![](/images/add-friend-query.png)

### Run Get All Dogs Query
Run the Get All Dogs query created in a previous lesson to see the list of dogs.

![](/images/get-all-dogs-query.png)

### Enter Variables
In the **Variables** pane (bottom):
   ```json
   {
     "dog": "DOG_ID_1",
     "friend": "DOG_ID_2"
   }
   ```

Replace DOG_ID_1 and DOG_ID_2 with the actual IDs of the dogs you want to add as friends.

![](/images/add-friend-variables.png)

### Execute
Click **Execute** (Play button).

![](/images/add-friend-response.png)

{{% /steps %}}

## Running a Query (List Friends)

{{% steps %}}

### Create Request
Create a **New Request** in the `Social` folder.
- **Name**: `List Friends`
- **Type**: `GraphQL`
- **URL**: `http://localhost:8080/graphql`
- **Method**: `POST`

### Save Request
Save the request by clicking the **Create** button.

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
     "dog": "DOG_ID_1"
   }
   ```

Replace DOG_ID_1 with the actual ID of the dog you want to list friends for, e.g. the ID of the dog you just added as a friend.

![](/images/list-friends-variables.png)

### Execute
Execute to see the list of friend IDs.

![](/images/list-friends-response.png)

{{% /steps %}}
