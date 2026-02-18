---
title: 2. Pre & Post Scripts
type: docs
weight: 2
---

{{< callout type="info" >}}
  **What You'll Learn**: How to use JavaScript scripts that run before a request is sent (pre-request) and after a response is received (post-response) to build dynamic, automated workflows.
{{< /callout >}}

Scripts allow you to run JavaScript code at key points in the request lifecycle. This enables powerful workflows like generating random data, logging responses, setting variables dynamically, and preparing data for the next request.

## Scripting Environment

Bruno scripts run in a Node.js-compatible environment. You have access to special objects that let you interact with the request, response, and Bruno's variable system.

-   **Pre Request**: Runs *before* the request is sent. Use it to modify headers, generate dynamic data, or set variables.
-   **Post Response**: Runs *after* the response is received. Use it to extract values from the response, log data, or set variables for subsequent requests.

### Key Objects Reference

| Object | Available In | Description |
|:-------|:------------|:-----------|
| `bru.setVar(name, value)` | Pre & Post | Set a runtime variable |
| `bru.getVar(name)` | Pre & Post | Get a runtime variable |
| `bru.setCollectionVar(name, value)` | Pre & Post | Set a collection-level variable |
| `bru.getCollectionVar(name)` | Pre & Post | Get a collection-level variable |
| `bru.setEnvVar(name, value)` | Pre & Post | Set an environment variable |
| `bru.getEnvVar(name)` | Pre & Post | Get an environment variable |
| `req.getUrl()` | Pre | Get the request URL |
| `req.setUrl(url)` | Pre | Modify the request URL |
| `req.setHeader(name, value)` | Pre | Add/modify a request header |
| `res.getStatus()` | Post | Get the response status code |
| `res.getBody()` | Post | Get the parsed response body |
| `res.getHeader(name)` | Post | Get a response header value |

## Pre-request Scripts

Use pre-request scripts to modify the request before it leaves Bruno. A common use case is generating random data to avoid "Duplicate" errors when testing creation endpoints repeatedly.

### Example: Generating a Random Dog Name

{{% steps %}}

### Open Request
Open your **Create Dog** request.

### Navigate to Script
Navigate to the **Script** tab -> **Pre Request**.

![Pre Request Tab](/images/pre-request-tab.png)

### Add Code
Add the following code:

```javascript
const names = ["Rex", "Buddy", "Spot", "Rover", "Duke"];
const randomName = names[Math.floor(Math.random() * names.length)];

// Set a variable that can be used in the Body
bru.setVar("dogName", randomName);
```

### Update Body
Go to the **Body** tab and update your JSON:

```json
{
  "name": "{{dogName}}",
  "breed": "Bulldog",
  "owner_id": "owner-1"
}
```

### Send Request
Hit **Send**. Each time you send the request, it will pick a random name! You'll get a response like this:

```json
{
  "id": "bedd4644-cfc6-403d-9db1-cd796831aaa2",
  "name": "Rex",
  "breed": "Bulldog",
  "owner_id": "owner-1",
  "birthdate": "",
  "notes": "",
  "created_at": "2026-02-10T09:57:20.56635436-06:00",
  "updated_at": "2026-02-10T09:57:20.56635436-06:00"
}
```

{{% /steps %}}

## Post-response Scripts

Use post-response scripts to inspect the response or save data for future use. This is the foundation of **request chaining**, which we'll explore in the next section.

### Example: Logging the ID

{{% steps %}}

### Navigate to Post Response
Navigate to the **Script** tab -> **Post Response**.

![Post Response Tab](/images/post-response-tab.png)

### Add Code
Add the following code:

```javascript
// Access the response body
const data = res.getBody();

if (res.getStatus() === 201) {
    console.log("Created dog with ID: " + data.id);
}
```

### Open Console
Open the **Developer Console** by clicking the default `Dev Tools` button in bottom right.

### Send Request
Hit **Send**. You should receive a log message in the console.

```
Created dog with ID: bedd4644-cfc6-403d-9db1-cd796831aaa2
```

{{% /steps %}}

## Script Execution Order

Understanding when scripts execute is important for building complex workflows:

```mermaid
graph LR
    A[Pre-Request Script] --> B[Send HTTP Request]
    B --> C[Post-Response Script]
    C --> D[Assertions Run]
    D --> E[Tests Run]
```

1. **Pre-Request Script** runs first — modify headers, set variables, generate data
2. **HTTP Request** is sent to the server
3. **Post-Response Script** runs — extract data, set variables for the next request
4. **Assertions** are evaluated (from the Assert tab)
5. **Tests** are executed (from the Tests tab)

This order is consistent whether you run requests manually in the GUI or via the CLI.