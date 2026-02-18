---
title: 2. Working with Request Bodies
type: docs
weight: 2
---

{{< callout type="info" >}}
  **What You'll Learn**: The different request body formats supported by Bruno (JSON, XML, Multipart Form, URL Encoded) and when to use each one in real-world scenarios.
{{< /callout >}}

APIs accept data in various formats. The **Doggy Daycare** API primarily uses **JSON**, which is the industry standard for REST APIs, but Bruno supports many others. Understanding these formats is important because you'll encounter all of them in real-world API work.

## Body Format Comparison

| Format | Use Case | Content-Type Header |
|:-------|:---------|:-------------------|
| **JSON** | Most modern REST APIs | `application/json` |
| **XML** | Legacy/enterprise APIs (SOAP) | `application/xml` |
| **Multipart Form** | File uploads | `multipart/form-data` |
| **Form URL Encoded** | Simple HTML form submissions | `application/x-www-form-urlencoded` |

## JSON

JSON (JavaScript Object Notation) is the most widely used format for modern APIs. It's lightweight, easy to read, and natively supported by JavaScript and most programming languages.

![JSON Request Body](/images/bruno-json-request-body.png)

{{% steps %}}

### Open Body Tab
Go back to the **Create Dog** request. In the Request section (left), select the **Body** tab.
### Select Format
In the drop-down, select **JSON**.
### Check Highlighting
Bruno provides syntax highlighting and validation. If your JSON is malformed (e.g., missing a comma or quote), Bruno will flag the error before you send the request.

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

{{< callout type="sparkles" >}}
  **Tip**: You can use Bruno's built-in JSON formatter to pretty-print messy JSON. If you paste minified JSON, Bruno will format it automatically.
{{< /callout >}}

## Other Formats (Reference)

While our current API expects JSON, here is how you would handle other formats in Bruno if needed:

### XML
Used often by legacy enterprise APIs (SOAP) and some government/financial APIs that predate REST+JSON conventions.

{{% steps %}}

### Select XML
Select **XML** in the Body tab.

{{% /steps %}}

```xml
<dog>
  <name>Luna</name>
  <breed>Husky</breed>
  <owner_id>owner-3</owner_id>
</dog>
```

### Multipart Form Data
Used for file uploads (e.g., uploading a photo of the dog) or when you need to send both text fields and binary data in a single request.

{{% steps %}}

### Select Multipart
Select **Multipart Form**.
### Add File Field
Add a field:
- **Name**: `photo`
- **Type**: `File` (select a file from your computer).

You can also add regular text fields alongside file fields, which is a common pattern for APIs that accept a file plus metadata.

{{% /steps %}}

### Form URL Encoded
Used for simple HTML form submissions. This is the default format used by web browsers when submitting `<form>` elements. The data is sent as key-value pairs in the request body, similar to URL query parameters.

{{% steps %}}

### Select Form URL
Select **Form URL Encoded**.
### Add Data
Add key-value pairs (e.g., `name`: `Luna`, `breed`: `Husky`).

{{% /steps %}}

---

{{< callout type="info" >}}
  **Auto-Headers**: Bruno sets `Content-Type: application/json` automatically when you select JSON mode. Our API checks for this header, so make sure it's set correctly! If you ever see unexpected errors, check the Content-Type header first.
{{< /callout >}}
