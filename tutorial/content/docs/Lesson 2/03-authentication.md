---
title: Setting up Authentication
type: docs
weight: 3
---

# Setting up Authentication

Most public APIs require authentication to prevent unauthorized access.

# Setting up Authentication

Most public APIs require authentication to prevent unauthorized access.

> [!NOTE]
> **Check-in/Check-out Requirement**: While most of the **Doggy Daycare** microservice is open, the **Attendance** endpoints (`/checkin`, `/checkout`) now require authentication to simulate a secure workflow.

## Inheriting Authentication

In a real project, you don't want to copy-paste your token into every single request. Instead, you define it once at the **Collection** level.

1.  Click the **Settings** (gear icon) next to the **Doggy Daycare** collection name in the sidebar.
2.  Navigate to the **Auth** tab.
3.  Select **Bearer Token** (a common standard).
4.  Enter the valid token: `my-secret-token`.
5.  Click **Save**.

Now, create a new folder in your **Doggy Daycare** collection called **Attendance**:
1.  Right-click the **Attendance** folder and select **New Request**.
    - **Name**: `Check-in`
    - **Method**: `POST`
    - **URL**: `{{baseUrl}}/dogs/id/checkin`.

Once the request is open:

1.  Click the **Auth** tab.
2.  Notice it is set to **Inherit** by default.
3.  This means it will use the token configured in the collection settings.

TODO: Run request and verify it works.
Fail case and Pass case.

## Authentication Types

### Bearer Token
The most common modern standard. The client sends `Authorization: Bearer <token>`.

### Basic Auth
Uses a username and password. Bruno groups them into a Base64 string: `Authorization: Basic <base64(user:pass)>`.

### OAuth 2.0
A complex flow used by major providers (Google, Facebook).
- **Grant Types**: Client Credentials, Authorization Code, etc.
- Bruno can handle the "dance" of redirecting to the provider, logging in, and capturing the access token for you.
