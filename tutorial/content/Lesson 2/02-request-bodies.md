---
title: 2. Working with Request Bodies
type: docs
weight: 2
---

APIs accept data in various formats. The **Doggy Daycare** API primarily uses **JSON**, which is the industry standard for REST APIs, but Bruno supports others too.

## JSON

JSON (JavaScript Object Notation) is lightweight and easy to read.

![JSON Request Body](/images/bruno-json-request-body.png)

{{% steps %}}

### Open Body Tab
Go back to the **Create Dog** request. In the Request section (left), select the **Body** tab.
### Select Format
In the drop-down, select **JSON**.
### Check Highlighting
Bruno provides syntax highlighting and validation.

{{% /steps %}}

**Example Dog Payload:**
```json
{
  "name": "Sparky",
  "breed": "Dalmatian",
  "owner_id": "owner-2",
  "birthdate": "2021-05-15",
  "notes": "Very energetic"
}
```

## Other Formats (Reference)

While our current API expects JSON, here is how you would handle other formats in Bruno if needed:

### XML
Used often by legacy enterprise APIs (SOAP).
{{% steps %}}

### Select XML
Select **XML** in the Body tab.

{{% /steps %}}
```xml
<dog>
  <name>Luna</name>
</dog>
```

### Multipart Form Data
Used for file uploads (e.g., uploading a photo of the dog).
{{% steps %}}

### Select Multipart
Select **Multipart Form**.
### Add File Field
Add a field:
- **Name**: `photo`
- **Type**: `File` (select a file from your computer).

{{% /steps %}}

### Form URL Encoded
Used for simple HTML form submissions.

{{% steps %}}

### Select Form URL
Select **Form URL Encoded**.
### Add Data
Add key-value pairs (e.g., `name`: `Luna`, `breed`: `Husky`).

{{% /steps %}}

---

{{< callout type="info" >}}
  **Auto-Headers**: Bruno sets `Content-Type: application/json` automatically when you select JSON mode. Our API checks for this header, so make sure it's set correctly!
{{< /callout >}}
