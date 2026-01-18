---
title: Handling POST, PUT, DELETE
type: docs
weight: 1
---

# Handling POST, PATCH, DELETE Requests

In the previous lesson, we learned how to make `GET` requests to retrieve data. Now, we'll learn how to modify data using `POST`, `PATCH`, and `DELETE` requests using our local **Doggy Daycare** API.

## POST Requests

POST requests are used to send data to a server to create a new resource.

### Creating a New Dog

1.  Create a new Request in your **Doggy Daycare** collection under the **Dogs** folder:
    - **Type**: `HTTP`
    - **Name**: `Create Dog`
    - **Method**: `POST`
    - **URL**: `{{baseUrl}}/dogs`

2.  Navigate to the **Body** tab.
3.  Select **JSON** format.
4.  Enter the following JSON payload:

```json
{
  "name": "Sparky",
  "breed": "Dalmatian",
  "owner_id": "owner-2",
  "birthdate": "2021-05-15",
  "notes": "Very energetic"
}
```

5.  Hit **Send**. You should receive a `201 Created` response with the newly created dog object, including its generated `id`.

## PATCH vs PUT Requests

- **PUT**: Replaces an entire resource. If you omit a field, it is often set to null or default.
- **PATCH**: Partially updates a resource. Only the fields you send are updated.

Our Doggy Daycare API uses **PATCH** for updates.

### Updating a Dog

1.  Create a new Request in your **Doggy Daycare** collection under the **Dogs** folder:
    - **Type**: `HTTP`
    - **Name**: `Update Dog`
    - **Method**: `PATCH`
    - **URL**: `{{baseUrl}}/dogs/YOUR_DOG_ID` (replace `YOUR_DOG_ID` with the ID from the POST response, or use a variable).
2.  Navigate to the **Body** tab and select **JSON**.
3.  Enter the fields you want to update:

```json
{
  "notes": " Energetic and loves playing fetch"
}
```

4.  Hit **Send**. You should receive a `200 OK` response with the updated dog profile.

## DELETE Requests

DELETE requests are used to remove a resource.

### Deleting a Dog

1.  Create a new Request:
    - **Name**: `Delete Dog`
    - **Method**: `DELETE`
    - **URL**: `{{baseUrl}}/dogs/YOUR_DOG_ID`.
2.  Hit **Send**. You should receive a `204 No Content` response.
3.  Try to `GET` that dog again to verify it's gone (you should get a `404 Not Found`).

---

> [!TIP]
> **Chaining Requests**: You can validly copy the ID from the Create response and paste it into the Update/Delete URL. Later, we'll learn how to automate this with scripts!
