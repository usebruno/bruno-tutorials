---
title: 5. Collections and Environments
type: docs
weight: 5
---

{{< callout type="info" >}}
  **What You'll Learn**: How to organize requests into folders, create environments with variables, and use those variables across your requests for a clean, maintainable workflow.
{{< /callout >}}

As your API grows, hardcoding URLs like `http://localhost:8080` becomes unmanageable. Imagine having 50 requests all pointing to `localhost` — what happens when you need to test against a staging server? You'd have to change every single URL. Bruno solves this with **Environments**.

Before diving into environments, let's understand how a Bruno collection is structured on disk:

```mermaid
graph TD
    subgraph "Doggy Daycare Collection"
    C[Collection Root]
    C --> E[environments/]
    E --> E1[Local.yml]
    E --> E2[Production.yml]
    C --> F[Dogs/]
    F --> R1[Get All Dogs.yml]
    F --> R2[Create Dog.yml]
    end
```

*   **Collection Root**: The top-level folder representing your API collection.
*   **environments/**: Directory storing environment-specific variables (e.g. `Local.yml`).
*   **Folders** (e.g., `Dogs/`): Directories for organizing related requests — just like folders in a file system.
*   **.yml files**: Your actual requests and environments, stored in the OpenCollection YAML format.

## Organizing Requests

You can create folders inside your collection to group related requests. This follows the same principle as organizing code into packages or modules — keep related things together.

{{% steps %}}

### Open Collection Menu
Click the `...` on the `Doggy Daycare` collection.
### Create Folder
Select **New Folder**.
### Name Folder
Name it `Dogs`.
### Organize Requests
Drag your `Get All Dogs` request into the `Dogs` folder.

{{% /steps %}}

This keeps your collection clean as you add more endpoints. As we progress through this tutorial, we'll add folders for `Attendance`, `Social`, and `Feed` to mirror the API's domain structure.

## Creating an Environment

Environments allow you to define variables that change based on context (e.g., Local, Staging, Production). This means you define your URLs, tokens, and other configuration values once, and swap them instantly by switching environments.

{{% steps %}}

### Open Environment Menu
Click on the **No Environment** dropdown in the top right.
### Configure Environments
Select **Collection**.
### Create New
Click **Create**.
### Name Environment
**Name**: `Local`.
### Save
Click **Create**.

{{% /steps %}}

## Adding Variables

{{% steps %}}

### Select Environment
Select the `Local` environment you just created under **Environments**.
### Examine the Environment
You should see an empty table with **Name** and **Value** columns.
### Set Name
**Name**: `baseURL`.
### Set Value
**Value**: `http://localhost:8080`.
### Configure Secret
**Secret**: Unchecked (Secrets are for keys you don't want committed to git — we'll cover this below).
### Save Changes
Click **Save**.

{{% /steps %}}

## Using Variables

Now, let's update our request to use this variable. Variables in Bruno are referenced using double curly braces: `{{variableName}}`.

{{% steps %}}

### Select Request
Go back to your `Get All Dogs` request.
### Update URL
Change the URL from `http://localhost:8080/dogs` to `{{baseURL}}/dogs`.
 *Notice how the variable turns green to indicate it is recognized and will be resolved at runtime.*
### Select Environment
Ensure `Local` is selected in the Environment dropdown at the top right.
### Run Request
Run the request again.

{{% /steps %}}

It should work exactly as before! The difference is that now `{{baseURL}}` is resolved dynamically based on which environment is active.

## Simulating Production (Optional)

Imagine we deployed our service to the cloud. Let's see how environments make switching contexts effortless.

{{% steps %}}

### Create Production Environment
Create another environment named `Production`.
### Add Variables
Add the same variable `baseURL`, but set the value to `https://api.doggy-daycare.com` (this is a hypothetical URL).
### Switch Environments
Now, simply switching the dropdown from **Local** to **Production** updates ALL your requests instantly! No need to change a single URL.

{{% /steps %}}

This is the power of environments — your requests are written once with variables, and you control the context by selecting an environment. This becomes invaluable when you have dozens or hundreds of requests.

## Secret Variables

If our API required an API Key, we wouldn't want to commit it to Git. Bruno has built-in support for secret variables.

{{% steps %}}

### Check Secret Box
In the Environment configuration, checking **Secret** for a variable stores it in a separate local file (similar to `.env`) instead of the main environment YAML file.
### Security Benefit
This ensures you can share your collection (and commit it to Git) without leaking your personal credentials. The secret values stay on your machine only.

{{% /steps %}}

{{< callout type="sparkles" >}}
  **Best Practice**: Always mark sensitive values like API keys, passwords, and tokens as **Secret**. This way, your teammates can clone the collection and add their own values without risk of exposure.
{{< /callout >}}

## Lesson Recap

In this lesson, you've accomplished a lot! Here's what you now know:

- ✅ What Bruno is and how it differs from other API clients
- ✅ How to set up a local backend service for testing
- ✅ How to install Bruno on your operating system
- ✅ How to create collections, requests, and send your first GET request
- ✅ How to organize requests into folders
- ✅ How to create environments and use variables to keep your workflow DRY

---

## What's Next?

In **[Lesson 2: Advanced Requests & Auth]({{< ref "/Lesson 2" >}})**, you'll learn how to go beyond simple GET requests. We'll cover creating, updating, and deleting resources using POST, PATCH, and DELETE methods, work with different request body formats, set up authentication, and collaborate with your team using Git.
