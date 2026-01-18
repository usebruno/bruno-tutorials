---
title: Chaining Requests
type: docs
weight: 3
---

# Chaining Requests using Variables

A common workflow in API testing is to create a resource and then immediately use its ID in a subsequent request (e.g., specific GET, UPDATE, or DELETE). This is called **request chaining**.

## The Manual Way (Bad)
1. Send `POST /dogs`.
2. Copy the `id` from the response JSON.
3. Paste it into the URL of `GET /dogs/{id}`.
4. Send the GET request.

This is tedious and error-prone. Let's automate it!

## The Automated Way (Good)

We will use a **Post Response Script** to automatically capture the ID and save it as a variable.

### Step 1: Capture the Variable

1.  Open your **Create Dog** request.
2.  Go to **Script** -> **Post Response**.
3.  Add the following code:

```javascript
const data = res.getBody();

// Check if creation was successful
if (res.getStatus() === 201) {
    // Save the 'id' to a collection variable named 'newDogId'
    bru.setVar("newDogId", data.id);
}
```

### Step 2: Use the Variable

1.  Create a new **Get Dog** (or edit Update/Delete) request:
    - **Name**: `Get Dog`
    - **URL**: `{{baseUrl}}/dogs/{{newDogId}}`
    - **Method**: `GET`

### Initial Run
1.  Run **Create Dog** first. Bruno will execute the script and save the `newDogId`.
2.  Run **Get Dog**. Bruno will replace `{{newDogId}}` with the value captured from the previous request.

## Viewing Variables

You can see the current value of your variables by clicking the **Environment** menu (top right) or clicking the **Vars** button in the top right of the request pane to see runtime variables.

TODO: Move auth to after this section