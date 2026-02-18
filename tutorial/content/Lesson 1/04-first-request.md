---
title: 4. First REST Request
type: docs
weight: 4
---

{{< callout type="info" >}}
  **What You'll Learn**: How to navigate the Bruno interface, create your first collection, build and send a GET request, and interpret the response.
{{< /callout >}}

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
- **Collections Sidebar**: Where your collections will live. Think of this as your file explorer for API requests.
- **Main Pane**: Where you edit requests and see responses. This is where you'll spend most of your time.

### Preference Bar
System preferences are available in the bottom of the interface.
- **Gear Icon**: Accesses Preferences via the menu.
- **Key Icon**: Allows you to enter your license key if you have one.
- **Paint Palette Icon**: Toggle between Light and Dark mode.
- **Bell Icon**: See notifications.
- **GitHub Icon**: Loads Bruno's GitHub repository.
- **Magnifying Glass Icon**: Search for requests.
- **Cookie Icon**: Manage cookies.
- **Wrench Icon**: Access Devtools.
- **Version Number**: Shows the current version of Bruno.

When in a collection, you will see a new set of icons in the main pane (on the top right), these include:
- **File Icon**: Switch between Code and File view.
- **Branch Icon**: Enable basic git view.
- **Clock Icon**: View request history.
- **Runner Icon**: Runner settings.
- **Eye Icon**: View variables.
- **Gears Icon**: Edit collection settings.
- **Ship Icon**: Switch between Safe and Developer mode.

## Creating a Collection

Bruno organizes requests into **Collections**. A collection maps directly to a folder on your filesystem — unlike other tools where collections exist in a database, Bruno collections are just directories containing YAML files.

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
  This is the recommended format, however note that it is in beta and may change in the future. It is human-readable and diff-friendly, making it ideal for version control.
{{< /callout >}}

### Finalize Creation
Click **Create**.
{{% /steps %}}

You will now see the `Doggy Daycare` collection in the sidebar. Behind the scenes, Bruno has created a new folder on your disk with an `opencollection.yml` file inside it.

## Creating a Request

Now let's create our first API request — a simple `GET` request to retrieve all dogs from our backend.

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

{{< callout type="info" >}}
  **HTTP Methods Primer**: `GET` is used to retrieve data without modifying anything on the server. It's the safest method — you can call it as many times as you want without side effects. We'll explore `POST`, `PATCH`, and `DELETE` in Lesson 2.
{{< /callout >}}

### Create Request
Click **Create**.
{{% /steps %}}

You will now see the `Get All Dogs` request in the sidebar under the `Doggy Daycare` collection.

## Running the Request

{{% steps %}}

### Verify New Tab
Select the newly created tab in the main pane to view your new request.
### Check Request Details
Ensure the method is `GET` and the URL is `http://localhost:8080/dogs`.
### Execute Request
Click the **arrow icon (Run)** on the top right.
### Observe Response
Look at the **Response** pane on the right.

You should see a JSON response similar to:

```json
[
  {
    "id": "0f91c1b0-4439-403f-9c50-d6d3a1bc5a26",
    "name": "FriendDog",
    "breed": "Poodle",
    "owner_id": "user2",
    "birthdate": "2021-01-01",
    "notes": "Friendly",
    "created_at": "2026-02-07T17:48:00.69549235-06:00",
    "updated_at": "2026-02-07T17:48:00.69549235-06:00"
  },
  {
    "id": "8291d650-69b4-4946-8253-5583f59311f5",
    "name": "Bruno",
    "breed": "Golden Retriever",
    "owner_id": "user1",
    "birthdate": "2020-01-01",
    "notes": "Good boy",
    "created_at": "2026-02-07T17:48:00.059531049-06:00",
    "updated_at": "2026-02-07T17:48:00.059531049-06:00"
  }
]
```

{{< callout type="warning" >}}
  **Note**: 
  If the list is empty `[]`, it just means the database is fresh. Be sure to run the test data entry script (`./scripts/verify.sh`) before running this request.
{{< /callout >}}

{{% /steps %}}

### Understanding the Response

Take a moment to examine what the server returned:

- **Status Code `200 OK`**: This means the request succeeded. You'll see this in the response header area.
- **JSON Array**: The response body is an array (`[...]`) containing dog objects.
- **Each object** has fields like `id`, `name`, `breed`, and timestamps — these map directly to the database columns.

## Understanding the Request/Response UI

Bruno is split into two main panes, the request pane and the response pane. The request pane is further split into several tabs.

![Request/Response UI](/images/bruno-request-response-ui.png)

- **Request Tab**:
    - **Query**: Add generic query parameters here (e.g., `?limit=10`).
    - **Params**: Add URL parameters here (e.g., path variables like `{id}`).
    - **Headers**: Add headers like `Authorization` or `Content-Type`.
    - **Body**: For POST/PUT requests, add JSON/Form-Data here.
    - **Vars**: Add variables here.
    - **Auth**: Add authentication here (Bearer, Basic, OAuth 2.0, etc.).
    - **Script**: Add pre/post request scripts here (JavaScript).
    - **Assert**: Add declarative assertions here (no code needed).
    - **Test**: Add JavaScript test assertions here.
    - **Docs**: Add documentation here to describe what this request does.
    - **File**: See the generated OpenCollection YAML file here.
    - **Settings**: Edit request settings here (Tags, Encoding, Timeouts, etc.).
- **Response Tab**:
    - **Preview**: Pretty-printed JSON/HTML/XML/etc.
    - **Headers**: Response headers sent by the server.
    - **Timeline**: A log of the request/response cycle (useful for debugging connection issues, DNS resolution, and TLS handshakes).
    - **Tests**: View test results here after running assertions or tests.
    - **Actions (3 dots)**: Copy/Save/Download/Clear a response.
