---
title: "4.GitLab CI/CD Integration"
weight: 4
description: "How to integrate Bruno tests into GitLab CI/CD."
---

If you use GitLab, you can configure your `.gitlab-ci.yml` file to run Bruno tests as part of your pipeline.

## Example Configuration

Add the following to your `.gitlab-ci.yml`:

```yaml
image: node:18

stages:
  - test

api_tests:
  stage: test
  script:
    - npm install -g @usebruno/cli
    - bru run path/to/collection --env CI
```

## Explanation

{{% steps %}}

### Image
**Image**: Uses the official `node:18` Docker image, which comes with npm pre-installed.
### Script
**Script**:
   - Installs the Bruno CLI.
   - Runs the collection using the `CI` environment.
   
{{% /steps %}}

Ensure your collection files are checked into the repository so GitLab Runner can access them.
