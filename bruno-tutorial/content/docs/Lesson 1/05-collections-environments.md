---
title: Collections and Environments
type: docs
weight: 5
---

# Collections and Environments

As your API grows, hardcoding URLs like `http://localhost:8080` becomes unmanageable. Bruno solves this with **Environments**. The bruno collection hierarchy works as follows:

TODO: Add Mermaid Chart with sample hierarchy

## Organizing Requests

You can create folders inside your collection to group related requests.

1.  Click the `...` on the `Doggy Daycare` collection.
2.  Select **New Folder**.
3.  Name it `Dogs`.
4.  Drag your `Get All Dogs` request into the `Dogs` folder.

This keeps your collection clean as you add more endpoints (e.g., `Owners`, `Attendance`).

## Creating an Environment

Environments allow you to define variables that change based on context (e.g., Local, Staging, Production).

1.  Click on the **No Environment** dropdown in the top right.
2.  Select **Configure**.
3.  Click **Create Environment**.
4.  **Name**: `Local`.
5.  Click **Create**.

## Adding Variables

1.  Select the `Local` environment you just created.
2.  Click **Add Variable**.
3.  **Name**: `baseUrl`.
4.  **Value**: `http://localhost:8080`.
5.  **Secret**: Unchecked (Secrets are for keys you don't want committed to git).
6.  Click **Save**.

## Using Variables

Now, let's update our request to use this variable.

1.  Go back to your `Get All Dogs` request.
2.  Change the URL from `http://localhost:8080/dogs` to `{{baseUrl}}/dogs`.
    *   *Notice how the variable turns orange/green to indicate it is recognized.*
3.  Ensure `Local` is selected in the Environment dropdown at the top right.
4.  Run the request again.

It should work exactly as before!

## Managing Secrets

If you have an API Key, you should mark it as **Secret** in the environment config.
- **Secrets** are NOT saved to the collection file by default.
- They are stored in your local user preferences, ensuring you don't accidentally leak production keys to Git.

TODO: Provide more info on how it is stored
