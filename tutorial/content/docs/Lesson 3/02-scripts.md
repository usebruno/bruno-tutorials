---
title: Pre & Post Scripts
type: docs
weight: 2
---

# Pre-request and Post-response Scripts

Scripts allow you to run JavaScript code at key points in the request lifecycle. This enables powerful workflows like generating random data or logging responses.

## Scripting Environment

Bruno scripts run in a Node.js-compatible environment. You have access to the `bru` object, which is your gateway to interacting with the request and response.

-   **Pre Request**: Runs *before* the request is sent.
-   **Post Response**: Runs *after* the response is received.

## Pre-request Scripts

Use pre-request scripts to modify the request before it leaves Bruno. A common use case is generating random data to avoid "Duplicate" errors.

### Example: Generating a Random Dog Name

1.  Open your **Create Dog** request.
2.  Navigate to the **Script** tab -> **Pre Request**.
3.  Add the following code:

```javascript
const names = ["Rex", "Buddy", "Spot", "Rover", "Duke"];
const randomName = names[Math.floor(Math.random() * names.length)];

// Set a variable that can be used in the Body
bru.setVar("dogName", randomName);
```

4.  Go to the **Body** tab and update your JSON:

```json
{
  "name": "{{dogName}}",
  "breed": "Bulldog",
  "owner_id": "owner-1"
}
```

5.  Hit **Send**. Each time you send the request, it will pick a random name!

## Post-response Scripts

Use post-response scripts to inspect the response or save data for future use.

### Example: Logging the ID

1.  Navigate to the **Script** tab -> **Post Response**.
2.  Add the following code:

```javascript
// Access the response body
const data = res.getBody();

if (res.getStatus() === 201) {
    console.log("Created dog with ID: " + data.id);
}
```

3.  Open the **Developer Console* (by clicking the default `Dev Tools` button in bottom right usually, or `Cmd/Ctrl + Option + I` to open Developer Tools if inside the desktop app.
4.  Hit **Send**. You should see the log message in the console.