---
title: First REST Request
type: docs
weight: 4
---

# Your First REST Request

Now that we have Bruno installed and our backend running, let's make our first request.

## Creating a Collection

Bruno organizes requests into **Collections**. A collection maps directly to a folder on your filesystem.

1.  Open Bruno.
2.  Click on **Create Collection** on the home screen or the **Plus (+)** icon in the sidebar.
3.  **Name**: `Doggy Daycare`.
4.  **Location**: Choose a folder where you want to save this collection (e.g., `~/Documents/Bruno/DoggyDaycare`).
    *   *Tip: It's good practice to keep this separate from your source code initially, but you can also put it INSIDE your project repo if you want to version them together immediately.*
5. **File Format**: `OpenCollection (YAML)`.
    *   *Tip: This is the recommended format, however note that it is in beta and may change in the future. It is human-readable and diff-friendly.*
6.  Click **Create**.

You will now see the `Doggy Daycare` collection in the sidebar.

## Creating a Request

1.  Hover over the `Doggy Daycare` collection in the sidebar.
2.  Click the **Three Dots (...)** menu > **New Request**.
3.  **Name**: `Get All Dogs`.
4.  **Type**: `HTTP`.
5.  **URL**: `http://localhost:8080/dogs`.
6.  **Method**: `GET`.
7.  Click **Create**.

## Running the Request

1.  You will now see a tab open for your new request.
2.  Ensure the method is `GET` and the URL is `http://localhost:8080/dogs`.
3.  Click the **arrow icon (Run)** on the top right (or press `Cmd + Enter` / `Ctrl + Enter`).
4.  Look at the **Response** pane on the right.

You should see a JSON response similar to:

```json
[
  {
    "id": "9f4a3c11-7212-4086-bed7-2ee3c52b19dc",
    "name": "Bruno",
    "breed": "Golden Retriever",
    "owner_id": "user1",
    "birthdate": "2020-01-01",
    "notes": "Good boy",
    "created_at": "2025-12-24T14:52:54.964130104-06:00",
    "updated_at": "2025-12-24T14:52:54.964130104-06:00"
  }
]
```

*Note: If the list is empty `[]`, it just means the database is fresh. Be sure to run the test data entry script before running this request.*

## Understanding the UI

- **Request Tab**:
    - **Query**: Add generic query parameters here.
    - **Params**: Add URL parameters here.
    - **Headers**: Add headers like `Authorization` or `Content-Type`.
    - **Body**: For POST/PUT requests, add JSON/Form-Data here.
    - **Variables**: Add variables here.
    - **Auth**: Add authentication here.
- **Response Tab**:
    - **Preview**: Pretty-printed JSON/HTML.
    - **Raw**: The raw text response.
    - **Headers**: Response headers sent by the server.
    - **Timeline**: A log of the request/response cycle (useful for debugging connection issues).
