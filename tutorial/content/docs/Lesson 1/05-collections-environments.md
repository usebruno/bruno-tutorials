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

## Simulating Production

Imagine we deployed our service to the cloud.

1.  Create another environment named `Production`.
2.  Add the same variable `baseUrl`, but set the value to `https://api.doggy-daycare.com` (this is a hypothetical URL).
3.  Now, simply switching the dropdown from **Local** to **Production** updates ALL your requests instantly!

## Secret Variables

If our API required an API Key, we wouldn't want to commit it to Git.

1.  In the Environment configuration, checking **Secret** for a variable stores it in a separate local file (`.env` equivalent) instead of the main environment file.
2.  This ensures you can share your collection without leaking your personal credentials.
