---
title: 1. Handling Requests
type: docs
weight: 1
---

{{< callout type="info" >}}
  **What You'll Learn**: How to create, update, and delete resources using POST, PATCH, and DELETE HTTP methods, and understand when to use each one.
{{< /callout >}}

In the previous lesson, we learned how to make `GET` requests to retrieve data. Now, we'll learn how to modify data using `POST`, `PATCH`, and `DELETE` requests using our local **Doggy Daycare** API.

### HTTP Methods Overview

Before we begin, here's a quick reference for the HTTP methods we'll use:

| Method | Purpose | Typical Status Code | Idempotent? |
|:-------|:--------|:-------------------|:------------|
| `GET` | Retrieve data | `200 OK` | Yes |
| `POST` | Create a new resource | `201 Created` | No |
| `PATCH` | Partially update a resource | `200 OK` | No |
| `PUT` | Fully replace a resource | `200 OK` | Yes |
| `DELETE` | Remove a resource | `204 No Content` | Yes |

{{< callout type="sparkles" >}}
  **Tip**: **Idempotent** means that making the same request multiple times produces the same result. For example, `DELETE /dogs/123` will delete the dog the first time and return `204`. Calling it again won't delete it twice — it will return `404` because the dog is already gone.
{{< /callout >}}

## POST Requests

POST requests are used to send data to a server to create a new resource. Each time you send a POST request, a new resource is created — even if the data is identical (which is why POST is not idempotent).

### Creating a New Dog

{{% steps %}}

### Create POST Request
Create a new Request in your **Doggy Daycare** collection under the **Dogs** folder:
- **Type**: `HTTP`
- **Name**: `Create Dog`
- **Method**: `POST`
- **URL**: `{{baseURL}}/dogs`

### Configure Body
Navigate to the **Body** tab.

### Select Format
From the dropdown set to **No body**, Select **JSON** format.

### Add Payload
Enter the following JSON payload:

```json
{
  "name": "Sparky",
  "breed": "Dalmatian",
  "owner_id": "owner-2",
  "birthdate": "2021-05-15",
  "notes": "Very energetic"
}
```

### Send Request
Hit **Send**. You should receive a `201 Created` response with the newly created dog object, including its generated `id`.

```json
{
  "id": "764384a3-42b7-4421-b0a4-982d50623517",
  "name": "Sparky",
  "breed": "Dalmatian",
  "owner_id": "owner-2",
  "birthdate": "2021-05-15",
  "notes": "Very energetic",
  "created_at": "2026-02-09T21:09:48.183839984-06:00",
  "updated_at": "2026-02-09T21:09:48.183839984-06:00"
}
```

{{< callout type="warning" >}}
  **Note**: 
  Be sure to copy or save the `id` as it will be used in the next request.
{{< /callout >}}

{{% /steps %}}

## PATCH vs PUT Requests

Understanding the difference between PATCH and PUT is important:

- **PUT**: Replaces an entire resource. If you omit a field, it is often set to null or default. Think of it as "replace the entire object."
- **PATCH**: Partially updates a resource. Only the fields you send are updated; everything else stays the same. Think of it as "modify specific fields."

Our Doggy Daycare API uses **PATCH** for updates, which is the more common and practical choice for most APIs.

### Updating a Dog

{{% steps %}}

### Create PATCH Request
Create a new Request in your **Doggy Daycare** collection under the **Dogs** folder:
- **Type**: `HTTP`
- **Name**: `Update Dog`
- **Method**: `PATCH`
- **URL**: `{{baseURL}}/dogs/YOUR_DOG_ID` 

Replace `YOUR_DOG_ID` with the ID from the previous POST response; e.g. `764384a3-42b7-4421-b0a4-982d50623517`.

### Configure Body
Navigate to the **Body** tab and select **JSON**.

### Add Fields
Enter the fields you want to update:

```json
{
  "notes": "Energetic and loves playing fetch"
}
```

Notice we're only sending the `notes` field — all other fields (name, breed, etc.) remain unchanged.

### Send Request
Hit **Send**. You should receive a `200 OK` response with the updated dog profile.

```json
{
  "id": "764384a3-42b7-4421-b0a4-982d50623517",
  "name": "Sparky",
  "breed": "Dalmatian",
  "owner_id": "owner-2",
  "birthdate": "2021-05-15",
  "notes": "Energetic and loves playing fetch",
  "created_at": "2026-02-09T21:09:48.183839984-06:00",
  "updated_at": "2026-02-09T21:16:45.95368526-06:00"
}
```

{{% /steps %}}

## DELETE Requests

DELETE requests are used to remove a resource from the server. A successful deletion typically returns `204 No Content` — meaning the server processed the request but has nothing to send back.

### Deleting a Dog

{{% steps %}}

### Create DELETE Request
Create a new Request:
- **Name**: `Delete Dog`
- **Method**: `DELETE`
- **URL**: `{{baseURL}}/dogs/YOUR_DOG_ID`.

Replace `YOUR_DOG_ID` with the ID from the previous POST response; e.g. `764384a3-42b7-4421-b0a4-982d50623517`.

### Send Request
Hit **Send**. You should receive a `204 No Content` response.

### Verify Deletion
Create a new Request:
- **Name**: `Get Dog`
- **Method**: `GET`
- **URL**: `{{baseURL}}/dogs/YOUR_DOG_ID`.

Hit send to `GET` the recently deleted dog, verify it's gone. You should get a `404 Not Found`, with the message:

```text
dog not found
```

{{% /steps %}}

{{< callout type="info" >}}
  **Chaining Requests**: You can manually copy the ID from the Create response and paste it into the Update/Delete URL. This works, but it's tedious and error-prone. In **Lesson 3**, we'll learn how to automate this with post-response scripts!
{{< /callout >}}
