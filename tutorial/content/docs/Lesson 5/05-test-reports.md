---
title: "Generating Test Reports"
weight: 5
description: "How to generate JUnit/HTML test reports with Bruno CLI."
---

# Generating Test Reports

When running tests in CI/CD, it's crucial to have readable reports. The Bruno CLI can export results in various formats.

## JSON Format

To get a raw JSON dump of the test run:

```bash
bru run --output results.json
```

### JSON Specification

TODO

## JUnit XML Format

JUnit XML is a standard format supported by most CI/CD platforms (Jenkins, GitLab, GitHub Actions, etc.) to visualize test results.

```bash
bru run --format junit --output results.xml
```

## Using Reports in CI

TODO
