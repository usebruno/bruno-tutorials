---
title: "3.GitHub Actions Integration"
weight: 3
type: docs
---

Integrating Bruno into GitHub Actions allows you to run your API tests automatically on every push or pull request.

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
**Checkout Code**: Checks out your repository so the CLI can access the collection files.
### Setup Node.js
**Setup Node.js**: Ensures Node.js (v18+) is installed.
### Install CLI
**Install CLI**: Installs the global `bru` package.
### Run Tests
**Run Tests**: Executes the collection. The `--env CI` flag assumes you have a `CI` environment configured in Bruno with necessary variables (like base URLs or tokens).

{{% /steps %}}
