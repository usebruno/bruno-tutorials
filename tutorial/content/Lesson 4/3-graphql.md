---
title: "3. GraphQL Queries"
type: docs
weight: 3
---

{{< callout type="info" >}}
  **What You'll Learn**: What GraphQL is and how it differs from REST, how to use Bruno to send GraphQL queries and mutations, and how to use schema introspection for auto-completion.
{{< /callout >}}

## What Is GraphQL?

GraphQL is a query language for APIs that was developed by Facebook (Meta). Unlike REST where each endpoint returns a fixed data structure, GraphQL lets clients request **exactly the data they need** — no more, no less.

### GraphQL vs REST

| Feature | REST | GraphQL |
|:--------|:-----|:--------|
| **Endpoints** | Multiple (`/dogs`, `/dogs/1`, `/dogs/1/stays`) | Single (`/graphql`) |
| **Data Shape** | Fixed by server | Defined by client query |
| **Over-fetching** | Common (returns all fields) | None (only requested fields) |
| **Under-fetching** | Common (requires multiple calls) | None (nest related data in one query) |
| **Schema** | Optional (OpenAPI) | Required and self-documenting |

### Operation Types

GraphQL supports three operation types:

| Type | Purpose | Example |
|:-----|:--------|:--------|
| **Query** | Read data (like GET) | Fetch a list of friends |
| **Mutation** | Write/modify data (like POST/PUT/DELETE) | Add a new friendship |
| **Subscription** | Real-time updates (like WebSocket) | Listen for new friendships |

Our **Social Service** uses GraphQL to manage friendships between dogs, supporting both queries and mutations.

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
  **Note**: While GraphQL can technically work over GET, POST is the standard for most operations. This allows support for large queries that would exceed URL length limits.
{{< /callout >}}

{{% /steps %}}

## Schema Fetching

One of GraphQL's most powerful features is **introspection** — the ability to query the schema itself to discover available types, queries, and mutations. Bruno can use this to provide auto-completion and validation.

{{% steps %}}

### Introspect
Bruno can introspect the schema to discover all available operations.
### Load Schema
Click the **Schema** tab and select Load from Introspection.

![](/images/load-schema.png)

{{< callout type="info" >}}
  **Note**: You can also load the schema from a local `.graphql` file if introspection is disabled on the server (common in production environments for security reasons).
{{< /callout >}}

### View Docs
Once loaded, you can press the **Docs** button to view the full schema documentation, including all types, queries, mutations, and their arguments. This is like having built-in API documentation right in your client.

{{% /steps %}}

## Running a Mutation (Add Friend)

Mutations are GraphQL operations that modify data on the server. They're analogous to POST/PUT/DELETE in REST.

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

Notice how the mutation defines exactly which fields to return (`dog_id_1`, `dog_id_2`, `created_at`). You control the response shape.

![](/images/add-friend-query.png)

### Run Get All Dogs Query
Run the Get All Dogs query created in a previous lesson to see the list of dogs and get their IDs.

![](/images/get-all-dogs-query.png)

### Enter Variables
In the **Variables** pane (bottom):
   ```json
   {
     "dog": "DOG_ID_1",
     "friend": "DOG_ID_2"
   }
   ```

Replace `DOG_ID_1` and `DOG_ID_2` with actual IDs from the dog list. Variables keep your queries clean and reusable — you change the values without modifying the query itself.

![](/images/add-friend-variables.png)

### Execute
Click **Execute** (Play button).

![](/images/add-friend-response.png)

{{% /steps %}}

## Running a Query (List Friends)

Queries are GraphQL operations that read data without modifying it. They're analogous to GET in REST.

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

Replace `DOG_ID_1` with the actual ID of the dog you want to list friends for, e.g. the ID of the dog you just added as a friend.

![](/images/list-friends-variables.png)

### Execute
Execute to see the list of friend IDs.

![](/images/list-friends-response.png)

{{% /steps %}}

{{< callout type="sparkles" >}}
  **Tip**: As you build out your GraphQL requests, take advantage of the loaded schema for auto-completion. Bruno will suggest available fields and validate your queries against the schema as you type.
{{< /callout >}}

---

## What's Next?

In **[Lesson 5: Automation & CI/CD]({{< ref "/Lesson 5" >}})**, you'll take everything you've built — REST requests, tests, assertions, and advanced protocol support — and automate it. We'll cover the Bruno CLI for running collections from the terminal, integrating with GitHub Actions and GitLab CI/CD pipelines, and generating test reports.
