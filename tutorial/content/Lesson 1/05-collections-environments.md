---
title: 5. Collections and Environments
type: docs
weight: 5
---

As your API grows, hardcoding URLs like `http://localhost:8080` becomes unmanageable. Bruno solves this with **Environments**. Before diving into environments, let's look at the bruno collection hierarchy works as follows:

```mermaid
graph TD
    subgraph "Doggy Daycare Collection"
    C[Collection Root] --> J[bruno.json]
    C --> E[environments/]
    E --> E1[Local.yml]
    E --> E2[Production.yml]
    C --> F[Dogs/]
    F --> R1[Get All Dogs.yml]
    F --> R2[Create Dog.yml]
    C --> R3[Health Check.yml]
    end
```

*   **Collection Root**: The top-level folder representing your API collection.
*   **bruno.json**: The configuration file containing collection settings.
*   **environments/**: Directory storing environment-specific variables (e.g. `Local.yml`).
*   **Folders** (e.g., `Dogs/`): Directories for organizing related requests.
*   **.yml files**: Your actual requests and environments, stored in the OpenCollection YAML format.

## Organizing Requests

You can create folders inside your collection to group related requests.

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

This keeps your collection clean as you add more endpoints (e.g., `Owners`, `Attendance`).

## Creating an Environment

Environments allow you to define variables that change based on context (e.g., Local, Staging, Production).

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
**Secret**: Unchecked (Secrets are for keys you don't want committed to git).
### Save Changes
Click **Save**.

{{% /steps %}}

## Using Variables

Now, let's update our request to use this variable.

{{% steps %}}

### Select Request
Go back to your `Get All Dogs` request.
### Update URL
Change the URL from `http://localhost:8080/dogs` to `{{baseURL}}/dogs`.
 *Notice how the variable turns green to indicate it is recognized.*
### Select Environment
Ensure `Local` is selected in the Environment dropdown at the top right.
### Run Request
Run the request again.

{{% /steps %}}

It should work exactly as before!

## Simulating Production (Optional)

Imagine we deployed our service to the cloud.

{{% steps %}}

### Create Production Environment
Create another environment named `Production`.
### Add Variables
Add the same variable `baseUrl`, but set the value to `https://api.doggy-daycare.com` (this is a hypothetical URL).
### Switch Environments
Now, simply switching the dropdown from **Local** to **Production** updates ALL your requests instantly!

{{% /steps %}}

## Secret Variables

If our API required an API Key, we wouldn't want to commit it to Git.

{{% steps %}}

### Check Secret Box
In the Environment configuration, checking **Secret** for a variable stores it in a separate local file (`.env` equivalent) instead of the main environment file.
### Security Benefit
This ensures you can share your collection without leaking your personal credentials.

{{% /steps %}}
