---
title: 4. First REST Request
type: docs
weight: 4
---

Now that we have Bruno installed let's make sure our backend is running, then make our first request.

## Starting the Backend

Open your terminal and navigate to the project root directory and run the api server you built in the previous lessons.

```bash
./api_server

Starting server on :8080
Starting gRPC server on :50051
```

{{< callout type="warning" >}}
  **Note**: 
  Make sure to keep this terminal open while you work through the rest of this lesson.
  If you get an error like `permission denied`, you need to make the file executable: `chmod +x api_server`.
{{< /callout >}}

## Initial Configuration and Reference

Once installed, launch Bruno, you'll be greeted by a clean interface.

![Clean Bruno UI](/images/clean-bruno-ui.png "Clean Bruno UI")

The interface is split into two main sections, the main interface and the preference bar.

### Main Interface
- **Sidebar**: Where your collections will live.
- **Main Pane**: Where you edit requests and see responses.

### Preference Bar
System preferences are available in the bottom left of the interface.
- **Gear Icon**: Accesses Preferences via the menu.
- **License**: Allows you to enter your license key if you have one.
- **Themes**: Toggle between Light and Dark mode.
- **Notifications**: See notifications.
- **GitHub Repository**: Loads Bruno's GitHub repository.

## Creating a Collection

Bruno organizes requests into **Collections**. A collection maps directly to a folder on your filesystem.

{{% steps %}}

### Open Bruno
Open Bruno.
### Initiate Collection Creation
Click on **Create Collection** on the home screen or the **Plus (+)** icon in the sidebar.
### Name Collection
**Name**: `Doggy Daycare`.
### Choose Location
**Location**: Choose a folder where you want to save this collection (e.g., `~/Documents/Collections/DoggyDaycare`).

{{< callout type="sparkles" >}}
  **Tip**: 
  It's good practice to keep this separate from your source code initially, but you can also put it INSIDE your project repo if you want to version them together immediately.
{{< /callout >}}

### Select Format
**File Format**: `OpenCollection (YAML)`.

{{< callout type="sparkles" >}}
  **Tip**: 
  This is the recommended format, however note that it is in beta and may change in the future. It is human-readable and diff-friendly.
{{< /callout >}}

### Finalize Creation
Click **Create**.
{{% /steps %}}

You will now see the `Doggy Daycare` collection in the sidebar.

## Creating a Request

{{% steps %}}

### Select Collection
Hover over the `Doggy Daycare` collection in the sidebar.
### Open New Request
Click the **Three Dots (...)** menu > **New Request**.
### Name Request
**Name**: `Get All Dogs`.
### Set Type
**Type**: `HTTP`.
### Set URL
**URL**: `http://localhost:8080/dogs`.
### Set Method
**Method**: `GET`.
### Create Request
Click **Create**.
{{% /steps %}}

## Running the Request

{{% steps %}}

### Verify New Tab
You will now see a tab open for your new request.
### Check Request Details
Ensure the method is `GET` and the URL is `http://localhost:8080/dogs`.
### Execute Request
Click the **arrow icon (Run)** on the top right (or press `Cmd + Enter` / `Ctrl + Enter`).
### Observe Response
Look at the **Response** pane on the right.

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

{{< callout type="warning" >}}
  **Note**: 
  If the list is empty `[]`, it just means the database is fresh. Be sure to run the test data entry script before running this request.
{{< /callout >}}

{{% /steps %}}

## Understanding the Request/Response UI

Bruno is split into two main panes, the request pane and the response pane. The request pane is further split into several tabs.

![Request/Response UI](/images/TODO.png)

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
