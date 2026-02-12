---
title: "5.Generating Test Reports"
weight: 5
type: docs
---

When running tests in CI/CD, it's crucial to have readable reports. The Bruno CLI can export results in various formats.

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
          "data": [
            {
              "id": "77aba376-d22f-4271-91c7-a7b9f4b40981",
              "name": "Rover",
              "breed": "Bulldog",
              "owner_id": "owner-1",
              "birthdate": "",
              "notes": "",
              "created_at": "2026-02-12T12:25:28.416910545-06:00",
              "updated_at": "2026-02-12T12:25:28.416910545-06:00"
            },
            {
              "id": "0eb0e3e3-4bf3-4c5e-9a34-6816d1022f30",
              "name": "Spot",
              "breed": "Bulldog",
              "owner_id": "owner-1",
              "birthdate": "",
              "notes": "",
              "created_at": "2026-02-12T12:23:28.414813284-06:00",
              "updated_at": "2026-02-12T12:23:28.414813284-06:00"
            },
            {
              "id": "30db1f3d-e7ed-47b3-9374-728343be7657",
              "name": "Spot",
              "breed": "Bulldog",
              "owner_id": "owner-1",
              "birthdate": "",
              "notes": "",
              "created_at": "2026-02-11T20:54:08.94282116-06:00",
              "updated_at": "2026-02-11T20:54:08.94282116-06:00"
            },
            {
              "id": "8cff7ae2-7054-409c-99c6-b9cd8125be15",
              "name": "Buddy",
              "breed": "Bulldog",
              "owner_id": "owner-1",
              "birthdate": "",
              "notes": "",
              "created_at": "2026-02-10T10:05:17.651463668-06:00",
              "updated_at": "2026-02-10T10:05:17.651463668-06:00"
            },
            {
              "id": "babc75a6-e35b-4f5d-a28a-deaf00d80bc6",
              "name": "Spot",
              "breed": "Bulldog",
              "owner_id": "owner-1",
              "birthdate": "",
              "notes": "",
              "created_at": "2026-02-10T10:00:15.404126488-06:00",
              "updated_at": "2026-02-10T10:00:15.404126488-06:00"
            },
            {
              "id": "bedd4644-cfc6-403d-9db1-cd796831aaa2",
              "name": "Rex",
              "breed": "Bulldog",
              "owner_id": "owner-1",
              "birthdate": "",
              "notes": "",
              "created_at": "2026-02-10T09:57:20.56635436-06:00",
              "updated_at": "2026-02-10T09:57:20.56635436-06:00"
            },
            {
              "id": "9dab21b7-e916-40b9-81d2-645884d3624b",
              "name": "Spot",
              "breed": "Bulldog",
              "owner_id": "owner-1",
              "birthdate": "",
              "notes": "",
              "created_at": "2026-02-10T09:57:18.904404801-06:00",
              "updated_at": "2026-02-10T09:57:18.904404801-06:00"
            },
            {
              "id": "e8e0e024-8240-4a70-9022-5d4741cd452b",
              "name": "Sparky",
              "breed": "Dalmatian",
              "owner_id": "owner-2",
              "birthdate": "2021-05-15",
              "notes": "Very energetic",
              "created_at": "2026-02-09T21:39:47.420595462-06:00",
              "updated_at": "2026-02-09T21:39:47.420595462-06:00"
            },
            {
              "id": "0f91c1b0-4439-403f-9c50-d6d3a1bc5a26",
              "name": "FriendDog",
              "breed": "Poodle",
              "owner_id": "user2",
              "birthdate": "2021-01-01",
              "notes": "Friendly",
              "created_at": "2026-02-07T17:48:00.69549235-06:00",
              "updated_at": "2026-02-07T17:48:00.69549235-06:00"
            },
            {
              "id": "8291d650-69b4-4946-8253-5583f59311f5",
              "name": "Bruno",
              "breed": "Golden Retriever",
              "owner_id": "user1",
              "birthdate": "2020-01-01",
              "notes": "Good boy",
              "created_at": "2026-02-07T17:48:00.059531049-06:00",
              "updated_at": "2026-02-07T17:48:00.059531049-06:00"
            }
          ],
          "url": "http://localhost/dogs",
          "responseTime": 29
        },
        "error": null,
        "status": "pass",
        "assertionResults": [],
        "testResults": [],
        "preRequestTestResults": [],
        "postResponseTestResults": [],
        "shouldStopRunnerExecution": false,
        "runDuration": 0.060156973,
        "name": "Get All Dogs",
        "path": "Dogs/Get All Dogs.yml",
        "iterationIndex": 0
      },
      {
        "test": {
          "filename": "Dogs/Create Dog.yml"
        },
        "request": {
          "method": "POST",
          "url": "http://localhost:8080/dogs",
          "headers": {
            "Authorization": "Bearer ********",
            "content-type": "application/json"
          },
          "data": "{\n  \"name\": \"Duke\",\n  \"breed\": \"Bulldog\",\n  \"owner_id\": \"owner-1\"\n}"
        },
        "response": {
          "status": 201,
          "statusText": "Created",
          "headers": {
            "content-type": "application/json",
            "vary": "Origin",
            "date": "Thu, 12 Feb 2026 18:29:34 GMT",
            "content-length": "227"
          },
          "data": {
            "id": "1eb616b1-71c8-42ff-8789-90709a995cc1",
            "name": "Duke",
            "breed": "Bulldog",
            "owner_id": "owner-1",
            "birthdate": "",
            "notes": "",
            "created_at": "2026-02-12T12:29:34.956084127-06:00",
            "updated_at": "2026-02-12T12:29:34.956084127-06:00"
          },
          "url": "http://localhost/dogs",
          "responseTime": 10
        },
        "error": null,
        "status": "pass",
        "assertionResults": [],
        "testResults": [],
        "preRequestTestResults": [],
        "postResponseTestResults": [],
        "shouldStopRunnerExecution": false,
        "runDuration": 0.255490051,
        "name": "Create Dog",
        "path": "Dogs/Create Dog.yml",
        "iterationIndex": 0
      },
      {
        "test": {
          "filename": "Dogs/Update Dog.yml"
        },
        "request": {
          "method": "PATCH",
          "url": "http://localhost:8080/dogs/764384a3-42b7-4421-b0a4-982d50623517",
          "headers": {
            "Authorization": "Bearer ********",
            "content-type": "application/json"
          },
          "data": "{\n  \"notes\": \" Energetic and loves playing fetch\"\n}"
        },
        "response": {
          "status": 500,
          "statusText": "Internal Server Error",
          "headers": {
            "content-type": "text/plain; charset=utf-8",
            "vary": "Origin",
            "x-content-type-options": "nosniff",
            "date": "Thu, 12 Feb 2026 18:29:35 GMT",
            "content-length": "14"
          },
          "data": "dog not found\n",
          "url": "http://localhost/dogs/764384a3-42b7-4421-b0a4-982d50623517",
          "responseTime": 3
        },
        "error": null,
        "status": "pass",
        "assertionResults": [],
        "testResults": [],
        "preRequestTestResults": [],
        "postResponseTestResults": [],
        "shouldStopRunnerExecution": false,
        "runDuration": 0.006269047,
        "name": "Update Dog",
        "path": "Dogs/Update Dog.yml",
        "iterationIndex": 0
      },
      {
        "test": {
          "filename": "Dogs/Delete Dog.yml"
        },
        "request": {
          "method": "DELETE",
          "url": "http://localhost:8080/dogs/764384a3-42b7-4421-b0a4-982d50623517",
          "headers": {
            "Authorization": "Bearer ********"
          }
        },
        "response": {
          "status": 204,
          "statusText": "No Content",
          "headers": {
            "vary": "Origin",
            "date": "Thu, 12 Feb 2026 18:29:35 GMT"
          },
          "data": "",
          "url": "http://localhost/dogs/764384a3-42b7-4421-b0a4-982d50623517",
          "responseTime": 1
        },
        "error": null,
        "status": "pass",
        "assertionResults": [],
        "testResults": [],
        "preRequestTestResults": [],
        "postResponseTestResults": [],
        "shouldStopRunnerExecution": false,
        "runDuration": 0.003019263,
        "name": "Delete Dog",
        "path": "Dogs/Delete Dog.yml",
        "iterationIndex": 0
      },
      {
        "test": {
          "filename": "Dogs/Get Dog.yml"
        },
        "request": {
          "method": "GET",
          "url": "http://localhost:8080/dogs/1eb616b1-71c8-42ff-8789-90709a995cc1",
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
            "date": "Thu, 12 Feb 2026 18:29:35 GMT",
            "content-length": "227"
          },
          "data": {
            "id": "1eb616b1-71c8-42ff-8789-90709a995cc1",
            "name": "Duke",
            "breed": "Bulldog",
            "owner_id": "owner-1",
            "birthdate": "",
            "notes": "",
            "created_at": "2026-02-12T12:29:34.956084127-06:00",
            "updated_at": "2026-02-12T12:29:34.956084127-06:00"
          },
          "url": "http://localhost/dogs/1eb616b1-71c8-42ff-8789-90709a995cc1",
          "responseTime": 2
        },
        "error": null,
        "status": "pass",
        "assertionResults": [
          {
            "uid": "_f1RoJDKY2y_SpneKExGH",
            "lhsExpr": "res.status",
            "rhsExpr": "eq 200",
            "rhsOperand": "200",
            "operator": "eq",
            "status": "pass"
          },
          {
            "uid": "T4hnITDGmZ0Ufs6cWnKHC",
            "lhsExpr": "res.body.id",
            "rhsExpr": "eq {{newDogId}}",
            "rhsOperand": "{{newDogId}}",
            "operator": "eq",
            "status": "pass"
          }
        ],
        "testResults": [
          {
            "description": "should return 200 OK",
            "status": "pass",
            "uid": "9ej0zXXE6t9SyaFQKO96F"
          },
          {
            "description": "should return correct content type",
            "status": "pass",
            "uid": "o5yj40SbGKhVwQxcODeuJ"
          },
          {
            "description": "should have valid dog fields",
            "status": "pass",
            "uid": "wvtWPAEuT6COxio81ebUg"
          }
        ],
        "preRequestTestResults": [],
        "postResponseTestResults": [],
        "shouldStopRunnerExecution": false,
        "runDuration": 0.113896151,
        "name": "Get Dog",
        "path": "Dogs/Get Dog.yml",
        "iterationIndex": 0
      }
    ],
    "summary": {
      "totalRequests": 5,
      "passedRequests": 5,
      "failedRequests": 0,
      "errorRequests": 0,
      "skippedRequests": 0,
      "totalAssertions": 2,
      "passedAssertions": 2,
      "failedAssertions": 0,
      "totalTests": 3,
      "passedTests": 3,
      "failedTests": 0,
      "totalPreRequestTests": 0,
      "passedPreRequestTests": 0,
      "failedPreRequestTests": 0,
      "totalPostResponseTests": 0,
      "passedPostResponseTests": 0,
      "failedPostResponseTests": 0
    }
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
