---
title: 3. Chaining Requests
type: docs
weight: 3
---

{{< callout type="info" >}}
  **What You'll Learn**: How to pass data between requests automatically using variables, eliminating manual copy-paste and enabling end-to-end API workflows.
{{< /callout >}}

A common workflow in API testing is to create a resource and then immediately use its ID in a subsequent request (e.g., specific GET, UPDATE, or DELETE). This is called **request chaining** and it's one of the most powerful patterns in API testing.

## The Manual Way
{{% steps %}}

### Send Request
Send `POST /dogs`.
### Copy ID
Copy the `id` from the response JSON.
### Paste ID
Paste it into the URL of `GET /dogs/{id}`.
### Send Second Request
Send the GET request.

{{% /steps %}}

This is tedious and error-prone, especially when you have multi-step workflows with many requests. Let's automate it!

## The Automated Way (Better)

We will use a **Post Response Script** to automatically capture the ID and save it as a variable that other requests can reference.

### Step 1: Capture the Variable

{{% steps %}}

### Open Request
Open your **Create Dog** request.
### Navigate to Script
Go to **Script** -> **Post Response**.
### Add Code
Add the following code:

{{% /steps %}}

```javascript
const data = res.getBody();

// Check if creation was successful
if (res.getStatus() === 201) {
    // Save the 'id' to a runtime variable named 'newDogId'
    bru.setVar("newDogId", data.id);
}
```

### Step 2: Use the Variable

{{% steps %}}

### Update Request
Update your **Get Dog** request:
- **URL**: `{{baseURL}}/dogs/{{newDogId}}`

{{% /steps %}}

When Bruno encounters `{{newDogId}}`, it resolves it from the runtime variables — pulling in the value that was captured by the Create Dog post-response script.

### Initial Run
{{% steps %}}

### Run Create Dog
Run **Create Dog** first. Bruno will execute the post-response script and save the `newDogId` variable.
### Run Get Dog
Run **Get Dog**. Bruno will replace `{{newDogId}}` with the value captured from the previous request.

{{% /steps %}}

## Variable Scoping

Understanding variable scopes is important for building reliable chains:

| Method | Scope | Persists Between Runs? | Use Case |
|:-------|:------|:----------------------|:---------|
| `bru.setVar()` | Runtime (current session) | No | Temporary values for chaining within a single run |
| `bru.setCollectionVar()` | Collection level | Yes (saved to file) | Values shared across the collection |
| `bru.setEnvVar()` | Environment level | Yes (saved to env file) | Values that vary between environments |

{{< callout type="sparkles" >}}
  **Tip**: Use `bru.setVar()` for request chaining (temporary values like IDs) and `bru.setEnvVar()` for values that should persist across sessions (like dynamically generated tokens).
{{< /callout >}}

## Multi-Step Chaining Example

You can chain as many requests as you need. Here's a common Create → Verify → Update → Delete workflow:

```mermaid
graph LR
    A["Create Dog (POST)"] -->|saves newDogId| B["Get Dog (GET)"]
    B -->|uses newDogId| C["Update Dog (PATCH)"]
    C -->|uses newDogId| D["Delete Dog (DELETE)"]
```

Each request's post-response script can save additional variables for downstream requests. For example:

```javascript
// In Create Dog's post-response script
const data = res.getBody();
if (res.getStatus() === 201) {
    bru.setVar("newDogId", data.id);
    bru.setVar("dogName", data.name);
}
```

Now both `{{newDogId}}` and `{{dogName}}` are available in subsequent requests.

## Viewing Variables

You can see the current value of your variables by selecting the top-level **Collection** and clicking the **Vars** (Eye Icon) button in the top right of the request pane to see runtime variables.

![Viewing Variables](/images/viewing-variables.png)

This is invaluable for debugging — if a request fails because a variable is empty, you can check here to see if it was set correctly by the previous request.