---
title: 3. Chaining Requests
type: docs
weight: 3
---

A common workflow in API testing is to create a resource and then immediately use its ID in a subsequent request (e.g., specific GET, UPDATE, or DELETE). This is called **request chaining**.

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

This is tedious and error-prone. Let's automate it!

## The Automated Way (Better)

We will use a **Post Response Script** to automatically capture the ID and save it as a variable.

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
    // Save the 'id' to a collection variable named 'newDogId'
    bru.setVar("newDogId", data.id);
}
```

### Step 2: Use the Variable

{{% steps %}}

### Update Request
Update your **Get Dog** request:
- **URL**: `{{baseURL}}/dogs/{{newDogId}}`

{{% /steps %}}

### Initial Run
{{% steps %}}

### Run Create Dog
Run **Create Dog** first. Bruno will execute the script and save the `newDogId`.
### Run Get Dog
Run **Get Dog**. Bruno will replace `{{newDogId}}` with the value captured from the previous request.

{{% /steps %}}

{{< callout type="info" >}}
  **Note**: This can be done for other requests such as Update and Delete requests as well. For example, you can create a dog, then update it, then delete it, all in one go. You can also use the `bru.setCollectionVar` method to set variables at the collection level.
{{< /callout >}}

## Viewing Variables

You can see the current value of your variables by selecting the top-level **Collection** and clicking the **Vars** (Eye Icon) button in the top right of the request pane to see runtime variables.

![Viewing Variables](/images/viewing-variables.png)