---
title: Working with Request Bodies
type: docs
weight: 2
---

# Working with Request Bodies

APIs accept data in various formats. The **Doggy Daycare** API primarily uses **JSON**, which is the industry standard for REST APIs, but Bruno supports others too.

## JSON

JSON (JavaScript Object Notation) is lightweight and easy to read.

1.  Go to the **Body** tab.
2.  Select **JSON**.
3.  Bruno provides syntax highlighting and validation.

**Example Dog Payload:**
```json
{
  "name": "Luna",
  "breed": "Husky",
  "owner_id": "owner-3",
  "birthdate": "2019-12-01",
  "notes": "Loves the snow"
}
```

## Other Formats (Reference)

While our current API expects JSON, here is how you would handle other formats in Bruno if needed:

### XML
Used often by legacy enterprise APIs (SOAP).
1. Select **XML** in the Body tab.
```xml
<dog>
  <name>Luna</name>
</dog>
```

### Multipart Form Data
Used for file uploads (e.g., uploading a photo of the dog).
1. Select **Multipart Form**.
2. Add a field:
   - **Name**: `photo`
   - **Type**: `File` (select a file from your computer).

### Form URL Encoded
Used for simple HTML form submissions.
1. Select **Form URL Encoded**.
2. Add key-value pairs (e.g., `name`: `Luna`, `breed`: `Husky`).

---

> [!NOTE]
> **Auto-Headers**: Bruno sets `Content-Type: application/json` automatically when you select JSON mode. Our API checks for this header, so make sure it's set correctly!
