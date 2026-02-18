---
title: "5. Generating Test Reports"
weight: 5
type: docs
---

{{< callout type="info" >}}
  **What You'll Learn**: How to generate and interpret test reports in JSON and JUnit XML formats, and how to integrate them into your CI/CD pipelines for visibility.
{{< /callout >}}

When running tests in CI/CD, it's crucial to have readable reports that help you quickly identify what passed, what failed, and why. The Bruno CLI can export results in various formats.

## JSON Format

Within your collection, you can get a raw JSON dump of the test run:

```bash
bru run Dogs --output results.json --env Local
```

### JSON Specification

The JSON output provides a detailed breakdown of the test run, including request/response data and assertion results.

```json
[
  {
    "iterationIndex": 0,
    "results": [
      {
        "test": {
          "filename": "Dogs/Get All Dogs.yml"
        },
        "request": {
          "method": "GET",
          "url": "http://localhost:8080/dogs",
          "headers": {
            "Authorization": "Bearer ********"
          }
        },
        "response": {
          "status": 200,
          "statusText": "OK",
          "headers": {
            "content-type": "application/json",
            "vary": "Origin",
            "date": "Thu, 12 Feb 2026 18:29:34 GMT",
            "transfer-encoding": "chunked"
          },
          "data": [ "..." ],
          "url": "http://localhost/dogs",
          "responseTime": 29
        },
        "error": null,
        "status": "pass",
        "assertionResults": [],
        "testResults": [],
        "runDuration": 0.060156973,
        "name": "Get All Dogs",
        "path": "Dogs/Get All Dogs.yml",
        "iterationIndex": 0
      }
    ],
    "summary": {
      "totalRequests": 5,
      "passedRequests": 5,
      "failedRequests": 0,
      "errorRequests": 0,
      "totalAssertions": 2,
      "passedAssertions": 2,
      "failedAssertions": 0,
      "totalTests": 3,
      "passedTests": 3,
      "failedTests": 0
    }
  }
]
```

### Key Fields

| Field | Description |
|:------|:-----------|
| `summary` | High-level statistics: passed/failed requests, assertions, tests |
| `results` | Array of detailed results for each request |
| `results[].request` | The actual request sent (method, URL, headers, body) |
| `results[].response` | The response received (status, headers, data, response time) |
| `results[].assertionResults` | List of declarative assertions and their pass/fail status |
| `results[].testResults` | List of JavaScript test results and their pass/fail status |
| `results[].error` | Error message if the request failed to send |
| `results[].runDuration` | Time taken for the entire request lifecycle (including scripts) |

## JUnit XML Format

JUnit XML is a standard format supported by most CI/CD platforms (Jenkins, GitLab, GitHub Actions, etc.) to visualize test results natively within their UI.

```bash
bru run --format junit --output results.xml
```

JUnit XML is the preferred format for CI/CD integration because:
- CI platforms can **parse it automatically** and display results in their UI
- GitLab shows test results **directly in merge requests**
- Jenkins has **built-in JUnit report visualization**
- GitHub Actions can display results via **third-party actions**

## Using Reports in CI

To view test reports, you need to configure your CI pipeline to save the output files as artifacts.

### GitHub Actions

Use the `actions/upload-artifact` action to save the report:

```yaml
- name: Run Bruno Tests
  run: bru run tests/collection --output results.json --format json

- name: Upload Test Report
  uses: actions/upload-artifact@v4
  if: always() # Run even if tests fail
  with:
    name: bruno-test-report
    path: results.json
```

{{< callout type="info" >}}
  **Note**: The `if: always()` condition ensures the artifact is uploaded even when tests fail — this is essential for debugging failures.
{{< /callout >}}

### GitLab CI/CD

Use the `artifacts` keyword in your job configuration:

```yaml
test_job:
  script:
    - bru run tests/collection --output results.xml --format junit
  artifacts:
    when: always
    paths:
      - results.xml
    reports:
      junit: results.xml
```

For JUnit XML reports in GitLab, using `artifacts:reports:junit` allows GitLab to parse the XML and display a summary directly in the pipeline and merge request UI, showing which tests passed or failed at a glance.

---

## 🎉 Congratulations!

You've completed the **Mastering Bruno** tutorial! Here's a recap of everything you've learned across all five lessons:

| Lesson | Topics Covered |
|:-------|:--------------|
| **Lesson 1** | Bruno fundamentals, installation, first GET request, collections, environments |
| **Lesson 2** | POST/PATCH/DELETE methods, request bodies, authentication, Git collaboration |
| **Lesson 3** | OpenCollection YAML, pre/post scripts, request chaining, assertions & tests |
| **Lesson 4** | WebSockets, gRPC (unary & streaming), GraphQL (queries & mutations) |
| **Lesson 5** | Bruno CLI, running collections, GitHub Actions, GitLab CI/CD, test reports |

### What to Do Next

- **Build your own collection**: Take a real API you work with and create a Bruno collection for it
- **Add tests**: Write assertions and JavaScript tests for your most critical API endpoints
- **Set up CI/CD**: Integrate Bruno into your team's pipeline to catch API regressions automatically
- **Explore the community**: Visit [Bruno's GitHub repository](https://github.com/usebruno/bruno) for documentation, issues, and discussions
- **Share with your team**: Bruno's file-based approach makes it easy — just commit your collection and share the repo

{{< callout type="sparkles" >}}
  **Thank you** for completing this tutorial! If you found it helpful, consider giving the [Bruno project](https://github.com/usebruno/bruno) a ⭐ on GitHub.
{{< /callout >}}

---

**[← Back to Tutorial Home]({{< ref "/" >}})**
