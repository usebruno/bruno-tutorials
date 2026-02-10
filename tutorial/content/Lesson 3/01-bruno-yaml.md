---
title: 1. Introduction to Bruno YAML
type: docs
weight: 1
---

Unlike other API clients that store collections in massive, unreadable JSON files, Bruno stores every request as a separate file on your filesystem. 

While Bruno originally introduced a custom DSL (`.bru`), it also supports the **OpenCollection** format, which uses standard **YAML** (`.yml`).

## The `.yml` File Structure

A `.yml` file in Bruno follows the OpenCollection specification. It's designed to be clean, readable, and perfectly suited for Git version control. We saw this structure in Lesson 2. In this lesson, we will go into detail on each field,

Here is an example of what a `Create Dog.yml` file looks like:

```yaml
info:
  name: Create Dog
  type: http
  seq: 2

http:
  method: POST
  url: "{{baseURL}}/dogs"
  body:
    type: json
    data: |-
      {
        "name": "Sparky",
        "breed": "Dalmatian",
        "owner_id": "owner-2",
        "birthdate": "2021-05-15",
        "notes": "Very energetic"
      }
  auth: inherit

settings:
  encodeUrl: true
  timeout: 0
  followRedirects: true
  maxRedirects: 5
```

### Breakdown

{{% steps %}}

### Metadata
**Metadata**: Top-level keys define the request identity.
-   `name`: The display name in the sidebar.
-   `type`: Usually `http`.
-   `seq`: The sequence number for ordering.

### Request Block
**Request Block**: The `request` object contains the core configuration.
-   `method`: HTTP verb (POST, GET, etc.).
-   `url`: The endpoint URL.
-   `body`: Contains the `mode` (e.g., `json`) and the content itself.
-   `auth`: Authentication configuration.

### Body Content
**Body Content**:
-   The JSON payload is stored as a multi-line string (using the `|` operator). This keeps indentation intact and avoids complex escaping.

{{% /steps %}}

## Why This Matters

-   **Standardization**: YAML is a widely used standard in the industry (Kubernetes, Ansible, CI/CD).
-   **Readability**: The structure is immediately obvious to anyone familiar with YAML.
-   **Git-Friendly**: Changes are essentially line-diffs, making code reviews seamless.
