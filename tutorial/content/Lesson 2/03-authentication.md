---
title: 3. Setting up Authentication
type: docs
weight: 3
---

{{< callout type="info" >}}
  **What You'll Learn**: How to configure authentication in Bruno at the collection and request level, understand auth inheritance, and learn about the different authentication types Bruno supports.
{{< /callout >}}

Most real-world APIs require authentication to prevent unauthorized access. In this section, we'll configure authentication for our Doggy Daycare API and learn how Bruno's auth inheritance system keeps your workflow DRY.

{{< callout type="info" >}}
  **Check-in/Check-out Requirement**: While most of the **Doggy Daycare** microservice is open, the **Attendance** endpoints (`/checkin`, `/checkout`) require authentication to simulate a secure workflow. The token is `my-secret-token`.
{{< /callout >}}

## Inheriting Authentication

In a real project, you don't want to copy-paste your token into every single request. Instead, you define it once at the **Collection** level, and all requests within that collection automatically inherit it. This is one of Bruno's most powerful features for managing authentication.

{{% steps %}}

### Open Collection Settings
Click on the top-level Collection, **Doggy Daycare** to see the collection settings.
### Navigate to Auth Tab
Navigate to the **Auth** tab.
### Select Bearer Token
Select **Bearer Token** (a common standard) from the dropdown currently set to `No Auth`.
### Enter Token
Enter the valid token: `my-secret-token`.
### Save
Click **Save**.

{{% /steps %}}

Now, let's create a new request to an authenticated path:

{{% steps %}}

### Create a New Dog
Run the Create Dog Request with the following JSON body:
```json
{
  "name": "Sparky",
  "breed": "Dalmatian",
  "owner_id": "owner-2",
  "birthdate": "2021-05-15",
  "notes": "Very energetic"
}
```

### Copy or Save the Generated ID
Copy or save the generated `id` from the response, e.g. `e8e0e024-8240-4a70-9022-5d4741cd452b`.

```json
{
  "id": "e8e0e024-8240-4a70-9022-5d4741cd452b",
  "name": "Sparky",
  "breed": "Dalmatian",
  "owner_id": "owner-2",
  "birthdate": "2021-05-15",
  "notes": "Very energetic",
  "created_at": "2026-02-09T21:39:47.420595462-06:00",
  "updated_at": "2026-02-09T21:39:47.420595462-06:00"
}
```

### Create New Folder
Create a new folder under the **Doggy Daycare** collection named **Attendance**.

### Create Request
In the **Attendance** folder create a **New Request**.
- **Name**: `CheckIn`
- **Method**: `POST`
- **URL**: `{{baseURL}}/dogs/GENERATED_ID/checkin`, replacing `GENERATED_ID` with a valid `id`; e.g. `e8e0e024-8240-4a70-9022-5d4741cd452b`.

### Save the Request
Press the `Save` button.

{{% /steps %}}

Once the request is open:

{{% steps %}}

### Open Auth Tab
Click the **Auth** tab.
### Check Inheritance
Notice it is set to **Inherit** by default.

![Auth Inheritance](/images/auth-inherit.png)

### Verify Configuration
This means it will use the token configured in the collection settings. You don't need to enter the token again — it flows down from the collection to every request automatically.
### Send Request
Hit **Send**. You should receive a `201 Created` response.

```json
{
  "stay_id": "71952e50-1728-42b2-8fcc-02396378efaf",
  "dog_id": "e8e0e024-8240-4a70-9022-5d4741cd452b",
  "check_in_at": "2026-02-09T21:45:27.019102623-06:00",
  "status": "CHECKED_IN",
  "notes": ""
}
```

If you did not have authentication, you would receive a `401 Unauthorized` with the message:

```text
Unauthorized
```

{{% /steps %}}

### How Auth Inheritance Works

Auth inheritance follows a hierarchy:

```mermaid
graph TD
    A[Collection Auth: Bearer Token] --> B[Folder: Dogs - Inherit]
    A --> C[Folder: Attendance - Inherit]
    B --> D[Get All Dogs - Inherit]
    B --> E[Create Dog - Inherit]
    C --> F[CheckIn - Inherit]
    C --> G[CheckOut - Inherit]
```

Any request set to **Inherit** will use its parent's auth configuration. You can override this at any level — for example, a specific request can use a different token or no auth at all by changing its auth type from "Inherit" to something else.

## Authentication Types

Bruno supports multiple authentication types to cover a wide range of APIs:

### Bearer Token
The most common modern standard. The client sends an `Authorization: Bearer <token>` header with every request. This is used by most REST APIs, JWTs, and API gateways.

**When to use**: Most modern APIs, especially those using JWTs or API keys.

### Basic Auth
Uses a username and password. Bruno encodes them into a Base64 string: `Authorization: Basic <base64(user:pass)>`. While simple, this method is less secure than Bearer tokens and should only be used over HTTPS.

**When to use**: Internal tools, legacy APIs, or APIs behind a VPN.

### OAuth 2.0
A complex flow used by major providers (Google, GitHub, Facebook, etc.) for delegated authorization.

- **Grant Types**: Client Credentials, Authorization Code, Implicit, and more.
- Bruno can handle the full OAuth "dance" — redirecting to the provider, allowing you to log in, and capturing the access token for you.
- **Client Credentials** is the simplest flow, used for server-to-server communication where no user interaction is needed.
- **Authorization Code** is the most common flow for user-facing applications, involving a redirect to the provider's login page.

**When to use**: Third-party API integrations (Google APIs, GitHub API, Stripe, etc.).
