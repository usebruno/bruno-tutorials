---
title: "4. GitLab CI/CD Integration"
weight: 4
type: docs
---

{{< callout type="info" >}}
  **What You'll Learn**: How to configure GitLab CI/CD to run Bruno API tests as part of your pipeline, and how to leverage GitLab-specific features like artifacts and merge request integration.
{{< /callout >}}

If you use GitLab, you can configure your `.gitlab-ci.yml` file to run Bruno tests as part of your pipeline. The setup is similar to GitHub Actions but uses GitLab's pipeline syntax.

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
**Image**: Uses the official `node:18` Docker image, which comes with npm pre-installed. This ensures a consistent Node.js environment across all pipeline runs.
### Script
**Script**:
   - Installs the Bruno CLI globally in the container.
   - Runs the collection using the `CI` environment, executing all requests, scripts, assertions, and tests.
   
{{% /steps %}}

Ensure your collection files are checked into the repository so GitLab Runner can access them.

## GitLab-Specific Features

### Test Reports in Merge Requests

GitLab can parse JUnit XML reports and display test results directly in merge requests. This provides an at-a-glance view of which tests passed or failed without leaving the MR page.

```yaml
api_tests:
  stage: test
  script:
    - npm install -g @usebruno/cli
    - bru run path/to/collection --env CI --format junit --output results.xml
  artifacts:
    when: always
    paths:
      - results.xml
    reports:
      junit: results.xml
```

The `artifacts:reports:junit` key tells GitLab to parse the XML file and display results in the pipeline UI and merge request view.

### Saving Artifacts

You can save the full JSON results as a downloadable artifact for detailed analysis:

```yaml
api_tests:
  stage: test
  script:
    - npm install -g @usebruno/cli
    - bru run path/to/collection --env CI --output results.json
  artifacts:
    when: always
    paths:
      - results.json
    expire_in: 30 days
```

{{< callout type="sparkles" >}}
  **Tip**: Use `when: always` on your artifacts configuration to ensure reports are saved even when tests fail. This is critical for debugging failed pipeline runs.
{{< /callout >}}

### Pipeline Variables

You can pass environment-specific values via GitLab CI/CD variables:

```yaml
api_tests:
  stage: test
  variables:
    BASE_URL: "http://api-server:8080"
    AUTH_TOKEN: $CI_AUTH_TOKEN  # From GitLab CI/CD Settings
  script:
    - npm install -g @usebruno/cli
    - bru run path/to/collection --env CI
```

Configure sensitive variables like `CI_AUTH_TOKEN` in **Settings → CI/CD → Variables** to keep them out of your repository.
