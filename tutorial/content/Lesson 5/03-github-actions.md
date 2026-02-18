---
title: "3. GitHub Actions Integration"
weight: 3
type: docs
---

{{< callout type="info" >}}
  **What You'll Learn**: How to set up a GitHub Actions workflow that automatically runs your Bruno API tests on every push or pull request.
{{< /callout >}}

Integrating Bruno into GitHub Actions allows you to run your API tests automatically on every push or pull request. This ensures that API contract changes are caught early, before they reach production.

## When to Run Tests

Consider running your Bruno tests on these events:

| Event | Use Case |
|:------|:---------|
| `push` to `main` | Validate production-ready code |
| `pull_request` | Catch regressions before merging |
| `schedule` (cron) | Regular health checks against staging/production |
| `workflow_dispatch` | Manual trigger for on-demand testing |

## Example Workflow

Create a file at `.github/workflows/bruno_tests.yml` in your repository:

```yaml
name: Run Bruno API Tests

on:
  push:
    branches: [ "main" ]
  pull_request:
    branches: [ "main" ]

jobs:
  test:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      
      - name: Setup Node.js
        uses: actions/setup-node@v4
        with:
          node-version: '18'
          
      - name: Install Bruno CLI
        run: npm install -g @usebruno/cli
        
      - name: Run API Tests
        run: |
          bru run path/to/collection --env CI
```

You can see a more complete example by looking at the `.github/workflows/bruno_tests.yml` file in this repository.

## GitHub Action Flow

{{% steps %}}

### Checkout Code
**Checkout Code**: Checks out your repository so the CLI can access the collection files on the runner.
### Setup Node.js
**Setup Node.js**: Ensures Node.js (v18+) is installed on the GitHub Actions runner.
### Install CLI
**Install CLI**: Installs the global `bru` package from npm.
### Run Tests
**Run Tests**: Executes the collection. The `--env CI` flag assumes you have a `CI` environment configured in Bruno with the necessary variables (like base URLs pointing to your test server and any required tokens).

{{% /steps %}}

## Handling Test Failures

By default, if any test or assertion fails, the `bru run` command exits with a non-zero code, which causes the GitHub Actions step to fail. This means:

- **The PR will show a red ❌** next to the check
- **Merging can be blocked** if you configure branch protection rules to require passing checks
- **The team is notified** of the failure via GitHub's notification system

{{< callout type="sparkles" >}}
  **Tip**: Set up branch protection rules in your repository settings to require the Bruno test job to pass before merging. Navigate to **Settings → Branches → Add rule** and check "Require status checks to pass before merging."
{{< /callout >}}

## Creating a CI Environment

Your CI pipeline likely needs different configuration than your local development. Create a `CI` environment in Bruno:

1. Open your collection in the Bruno GUI
2. Create a new environment called `CI`
3. Set `baseURL` to whatever URL your test server runs on in CI (e.g., `http://localhost:8080`)
4. Add any required auth tokens or API keys
5. Commit the `environments/CI.yml` file to your repository

{{< callout type="warning" >}}
  **Note**: If your CI environment needs secrets (like API keys), use GitHub Actions secrets and pass them as environment variables instead of committing them to the `CI.yml` file.
{{< /callout >}}
