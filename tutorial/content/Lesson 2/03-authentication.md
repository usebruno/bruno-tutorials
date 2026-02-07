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
Click the **Settings** (gear icon) next to the **Doggy Daycare** collection name in the sidebar.
### Navigate to Auth Tab
Navigate to the **Auth** tab.
### Select Bearer Token
Select **Bearer Token** (a common standard).
### Enter Token
Enter the valid token: `my-secret-token`.
### Save
Click **Save**.
{{% /steps %}}

Now,{{% steps %}}
### Create Request
Right-click the **Attendance** folder and select **New Request**.
- **Name**: `Check-in`
- **Method**: `POST`
- **URL**: `{{baseUrl}}/dogs/id/checkin`.
{{% /steps %}}

Once the request is open:

{{% steps %}}
### Open Auth Tab
Click the **Auth** tab.
### Check Inheritance
Notice it is set to **Inherit** by default.
### Verify Configuration
This means it will use the token configured in the collection settings.
### Send Request
Hit **Send**. You should receive a `200 OK` response.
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
