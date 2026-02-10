---
title: 3. Setting up Authentication
type: docs
weight: 3
---

Most public APIs require authentication to prevent unauthorized access.

# Setting up Authentication

Most public APIs require authentication to prevent unauthorized access.

{{< callout type="info" >}}
  **Check-in/Check-out Requirement**: While most of the **Doggy Daycare** microservice is open, the **Attendance** endpoints (`/checkin`, `/checkout`) now require authentication to simulate a secure workflow.
{{< /callout >}}

## Inheriting Authentication

In a real project, you don't want to copy-paste your token into every single request. Instead, you define it once at the **Collection** level.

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

Now, lets create a new request to an authenticated path:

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

### Copy or Save the Generated Id
Copy are save the generated `id` from the response, e.g. `e8e0e024-8240-4a70-9022-5d4741cd452b`.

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
This means it will use the token configured in the collection settings.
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

If you did not have authentication, you would recieve a `401 Unauthorized` with the message:

```text
Unauthorized
```

{{% /steps %}}

## Authentication Types

### Bearer Token
The most common modern standard. The client sends `Authorization: Bearer <token>`.

### Basic Auth
Uses a username and password. Bruno groups them into a Base64 string: `Authorization: Basic <base64(user:pass)>`.

### OAuth 2.0
A complex flow used by major providers (Google, Facebook).
- **Grant Types**: Client Credentials, Authorization Code, etc.
- Bruno can handle the "dance" of redirecting to the provider, logging in, and capturing the access token for you.
