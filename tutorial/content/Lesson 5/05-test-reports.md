---
title: "5.Generating Test Reports"
weight: 5
type: docs
---

When running tests in CI/CD, it's crucial to have readable reports. The Bruno CLI can export results in various formats.

## JSON Format

To get a raw JSON dump of the test run:

```bash
bru run --output results.json
```

### JSON Specification

The JSON output provides a detailed breakdown of the test run, including request/response data and assertion results.

```json
[
  {
    "iterationIndex": 0,
    "summary": {
      "totalRequests": 2,
      "passedRequests": 0,
      "failedRequests": 0,
      "totalAssertions": 0,
      "passedAssertions": 0,
      "failedAssertions": 0,
      "totalTests": 0,
      "passedTests": 0,
      "failedTests": 0
    },
    "results": [
      {
        "test": { "filename": "create_dog.bru" },
        "request": {
          "method": "POST",
          "url": "http://localhost:8080/dogs",
          "data": { "name": "Rocket" }
        },
        "response": { "status": 201, "responseTime": 45 },
        "status": "pass",
        "assertionResults": [
          { "lhs": 201, "rhs": 201, "status": "pass" }
        ]
      }
    ]
  }
]
```

Key fields:
- **summary**: High-level statistics of the run (passed/failed requests, assertions, tests).
- **results**: Array containing detailed info for each request, including:
  - **request**: The actual request sent (method, URL, body).
  - **response**: The response received (status, time).
  - **assertionResults**: List of assertions checked and their status.

## JUnit XML Format

JUnit XML is a standard format supported by most CI/CD platforms (Jenkins, GitLab, GitHub Actions, etc.) to visualize test results.

```bash
bru run --format junit --output results.xml
```

## Using Reports in CI

To view test reports, you need to configure your CI pipeline to save the output files as artifacts.

### GitHub Actions

Use the `actions/upload-artifact` action to save the report.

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

### GitLab CI/CD

Use the `artifacts` keyword in your job configuration.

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

For JUnit XML reports in GitLab, using `artifacts:reports:junit` allows GitLab to parse the XML and display a nice summary in the UI.
