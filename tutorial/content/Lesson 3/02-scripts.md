---
title: 2. Pre & Post Scripts
type: docs
weight: 2
---

Scripts allow you to run JavaScript code at key points in the request lifecycle. This enables powerful workflows like generating random data or logging responses.

## Scripting Environment

Bruno scripts run in a Node.js-compatible environment. You have access to the `bru` object, which is your gateway to interacting with the request and response.

-   **Pre Request**: Runs *before* the request is sent.
-   **Post Response**: Runs *after* the response is received.

## Pre-request Scripts

Use pre-request scripts to modify the request before it leaves Bruno. A common use case is generating random data to avoid "Duplicate" errors.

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

Use post-response scripts to inspect the response or save data for future use.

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