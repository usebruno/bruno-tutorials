---
title: 1. Introduction to Bruno
type: docs
weight: 1
---

{{< callout type="info" >}}
  **What You'll Learn**: What Bruno is, how it differs from other API clients, and why it's the ideal tool for modern API development workflows.
{{< /callout >}}

## What is Bruno?

[Bruno](https://www.usebruno.com/) is a new, innovative API client that is challenging the status quo of tools like Postman and Insomnia. It is designed to be fast, offline-first, and git-friendly.

Unlike other API clients that store your collections in a cloud database or a monolithic local database, Bruno stores your collections directly on your filesystem as plain YAML files. This fundamental difference means your API collections are just files — files you can version control, diff, review in pull requests, and manage with the same tools you already use for code.

![Bruno UI](/images/bruno-ui.png)

## Key Features

- **Offline-First:** No cloud sync by default. You own your data, and it never leaves your machine unless you choose to share it.
- **Git-Friendly:** Collections are just folders and files. You can check them into version control (Git) to collaborate with your team, review changes in pull requests, and maintain a full history of your API definitions.
- **No Cloud Account Required:** You don't need to create an account to use Bruno. Download it and start working immediately.
- **OpenCollection YAML:** Bruno uses human-readable YAML files to describe your API requests, making them easy to read, edit, and diff.
- **Scripting:** Support for Pre-Request Scripts and Post-Response Scripts using JavaScript, enabling dynamic data generation, response validation, and request chaining.
- **Open Source:** The core of Bruno is open source (MIT License), so you're never locked into a proprietary ecosystem.

## Bruno vs Other API Clients

| Feature | Bruno | Postman | Insomnia |
|:--------|:------|:--------|:---------|
| **Storage** | Local filesystem (YAML) | Cloud-synced (JSON) | Local DB / Cloud |
| **Git Integration** | Native (files on disk) | Export/Import required | Export/Import required |
| **Account Required** | No | Yes (for most features) | Yes (for sync) |
| **Offline Support** | Full | Limited | Partial |
| **Open Source** | Yes (MIT) | No | Partial |
| **Collection Format** | Human-readable YAML | Proprietary JSON | Proprietary format |
| **Team Collaboration** | Via Git (PRs, branches) | Via cloud workspaces | Via cloud sync |

## Who Is This Tutorial For?

This tutorial is designed for:

- **Developers** looking to integrate API testing directly into their codebase and version control workflow.
- **QA Engineers** building automated, repeatable API test suites that live alongside application code.
- **DevOps & Platform Engineers** interested in running API tests in CI/CD pipelines using the Bruno CLI.
- **Technical Enthusiasts** who want to explore a modern, privacy-respecting alternative to cloud-based API tools.

## Why Use Bruno?

If you are tired of:
- Mandatory cloud synchronization that puts your API definitions on someone else's server.
- Bloated interfaces that slow down your workflow.
- Difficulties in versioning your API collections or reviewing changes.
- Losing access to your data when a subscription expires or a service shuts down.
- Complex team sharing that requires paid plans or proprietary sync mechanisms.

Then Bruno is the perfect tool for you. It treats your API collections as code, allowing you to use the tools you already know and love (like Git) to manage them. Your collections live in your repository, right next to the code they test.
