---
title: 1. Introduction to Bruno YAML
type: docs
weight: 1
---

{{< callout type="info" >}}
  **What You'll Learn**: How Bruno stores your requests as OpenCollection YAML files, the structure and purpose of each field, and why this format is ideal for version control.
{{< /callout >}}

Unlike other API clients that store collections in massive, unreadable JSON files or proprietary databases, Bruno stores every request as a separate file on your filesystem. 

While Bruno originally introduced a custom DSL (`.bru`), it also supports the **OpenCollection** format, which uses standard **YAML** (`.yml`). This is the format we've been using throughout this tutorial.

## The `.yml` File Structure

A `.yml` file in Bruno follows the OpenCollection specification. It's designed to be clean, readable, and perfectly suited for Git version control. We saw this structure briefly in Lesson 2. In this lesson, we will go into detail on each section.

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

### Metadata (`info`)
The top-level `info` block defines the request identity.
-   `name`: The display name in the sidebar.
-   `type`: The request type — usually `http`, but can also be `graphql` or `grpc`.
-   `seq`: The sequence number for ordering requests within a folder. This determines the execution order when running collections via the CLI.

### Request Block (`http`)
The `http` object contains the core configuration for the request.
-   `method`: HTTP verb (`GET`, `POST`, `PATCH`, `PUT`, `DELETE`).
-   `url`: The endpoint URL. Supports environment variables like `{{baseURL}}`.
-   `body`: Contains the `type` (e.g., `json`, `xml`, `formUrlEncoded`, `multipartForm`) and the `data` content itself.
-   `auth`: Authentication configuration. Set to `inherit` to use the parent folder/collection's auth, or specify a specific auth type.

### Body Content
The JSON payload is stored as a multi-line string (using the `|-` operator). This YAML feature preserves the original formatting and indentation, making the payload human-readable and easy to diff in Git.

### Settings Block (`settings`)
The `settings` object controls request behavior:
-   `encodeUrl`: Whether to URL-encode the URL (default: `true`).
-   `timeout`: Request timeout in milliseconds (`0` means no timeout).
-   `followRedirects`: Whether to follow HTTP redirects automatically.
-   `maxRedirects`: Maximum number of redirects to follow before stopping.

{{% /steps %}}

## Additional Fields

Beyond the basic structure, OpenCollection YAML files can include additional sections you'll encounter as you use more features:

| Section | Purpose |
|:--------|:--------|
| `headers` | Custom HTTP headers to send with the request |
| `params` | URL query parameters |
| `script.pre` | Pre-request JavaScript code |
| `script.post` | Post-response JavaScript code |
| `assertions` | Declarative assertion rules |
| `tests` | JavaScript test code |
| `docs` | Documentation text for the request |

## Why This Matters

-   **Standardization**: YAML is a widely used standard in the industry (Kubernetes, Ansible, CI/CD pipelines, Docker Compose). If you can read a `docker-compose.yml`, you can read a Bruno request file.
-   **Readability**: The structure is immediately obvious to anyone familiar with YAML. No proprietary format to learn.
-   **Git-Friendly**: Changes are line-diffs, making code reviews seamless. When someone adds a header or changes the URL, you see exactly that in the PR.
-   **Portable**: Since it's just YAML, you can generate, transform, or validate these files with any tool that processes YAML.
