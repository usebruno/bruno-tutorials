---
title: "1. Installing the CLI"
type: docs
weight: 1
---

{{< callout type="info" >}}
  **What You'll Learn**: How to install the Bruno CLI, understand the differences between the GUI and CLI, and verify your installation is working correctly.
{{< /callout >}}

To automate your requests, you need the Bruno CLI tool. It allows you to run your collections from the command line, which is essential for CI/CD integration and automated testing workflows.

## CLI vs GUI

The Bruno CLI and desktop application share the same collection format and runtime behavior, but serve different purposes:

| Feature | GUI (Desktop App) | CLI (`bru`) |
|:--------|:-----------------|:-----------|
| **Purpose** | Interactive development & debugging | Automation & CI/CD |
| **Execution** | Click to run individual requests | Run entire collections in sequence |
| **Output** | Visual UI with pretty-printed responses | Terminal output + exportable reports |
| **Scripts** | Full support | Full support |
| **Assertions/Tests** | Full support | Full support |
| **Environment Variables** | Select from dropdown | Pass via `--env` flag |
| **Best For** | Building and debugging requests | Running tests in pipelines |

## Prerequisites

- **Node.js**: The Bruno CLI is a Node.js package. Ensure you have Node.js installed (version 18 or higher is recommended). You can download it from [Node.js](https://nodejs.org/).

Verify Node.js is installed:
```bash
node --version
# Expected: v18.x.x or higher
```

## Installation

You can install the CLI globally using npm:

```bash
npm install -g @usebruno/cli
```

{{< callout type="sparkles" >}}
  **Tip**: If you don't want to install globally, you can use `npx` to run the CLI without permanent installation: `npx @usebruno/cli run --env Local`
{{< /callout >}}

## Verification

Verify the installation by checking the version:

```bash
bru --version
```

You should see the version number printed in the terminal. You are now ready to run your collections!

## Troubleshooting

| Issue | Solution |
|:------|:---------|
| `bru: command not found` | Ensure npm global bin is in your PATH: `npm config get prefix` |
| Permission errors on install | Use `sudo npm install -g @usebruno/cli` or fix npm permissions |
| Node.js version too old | Upgrade Node.js to v18+ |
| npm not found | Install Node.js, which includes npm |
