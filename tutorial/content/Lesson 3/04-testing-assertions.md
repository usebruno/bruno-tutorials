---
title: 4. Assertions & Tests
type: docs
weight: 4
---

{{< callout type="info" >}}
  **What You'll Learn**: How to verify API responses using Bruno's no-code assertion builder and JavaScript test runner, and how to combine chaining and testing to build integration test suites.
{{< /callout >}}

Sending requests is only half the battle. To ensure your API is working correctly, you need to verify the responses. Bruno provides two approaches: **declarative assertions** (no code) and **JavaScript tests** (full flexibility).

## Quick Assertions (No Code)

For simple checks, use the **Assert** tab. This allows you to verify values without writing JavaScript — ideal for quick validations like checking status codes or field values.

{{% steps %}}

### Open Request
Open your **Get Dog** request.
### Navigate to Assert Tab
Go to the **Assert** tab.
### Add Status Assertion
Add a new Assertion:
-   **Expr**: `res.status`
-   **Operator**: `eq` (equals)
-   **Value**: `200`
### Add Body Assertion
Add another one to verify the body structure:
-   **Expr**: `res.body.id`
-   **Operator**: `eq`
-   **Value**: `{{newDogId}}` (Yes, you can use variables here!)

{{% /steps %}}

Hit **Send**. You will see a **Tests** tab appear in the response pane with green checks indicating success.

![Viewing Tests](/images/viewing-tests.png)

### Available Assertion Operators

| Operator | Description | Example |
|:---------|:-----------|:--------|
| `eq` | Equals | `res.status eq 200` |
| `neq` | Not equals | `res.status neq 500` |
| `gt` | Greater than | `res.body.length gt 0` |
| `gte` | Greater than or equal | `res.status gte 200` |
| `lt` | Less than | `res.body.length lt 100` |
| `lte` | Less than or equal | `res.status lte 299` |
| `contains` | String contains | `res.body.name contains "Sparky"` |
| `matches` | Regex match | `res.body.id matches "[a-f0-9-]+"` |
| `isJson` | Is valid JSON | `res.body isJson` |

## Advanced Tests (JavaScript)

For complex logic, use the **Tests** tab. This allows you to write standard JavaScript assertions using `expect` (similar to Chai/Jest assertions). This gives you full programmatic control over your validations.

{{% steps %}}

### Navigate to Tests Tab
Go to the **Tests** tab.
### Add Code
Add the following code:

{{% /steps %}}

```javascript
test("should return 200 OK", function() {
  expect(res.getStatus()).to.equal(200);
});

test("should return correct content type", function() {
  expect(res.getHeader('content-type')).to.include('application/json');
});

test("should have valid dog fields", function() {
  const dog = res.getBody();
  expect(dog).to.have.property('name');
  expect(dog).to.have.property('breed');
  expect(dog.breed).to.be.a('string');
});
```

Hit **Send**. The results will be displayed in the **Tests** tab of the response.

![Viewing Tests](/images/viewing-tests-2.png)

### More Assertion Examples

Here are additional test patterns you'll commonly need:

```javascript
// Check array length
test("should return a list of dogs", function() {
  const dogs = res.getBody();
  expect(dogs).to.be.an('array');
  expect(dogs.length).to.be.greaterThan(0);
});

// Check nested object properties
test("should have valid timestamps", function() {
  const dog = res.getBody();
  expect(dog).to.have.property('created_at');
  expect(dog).to.have.property('updated_at');
});

// Check response time
test("should respond within 500ms", function() {
  expect(res.getResponseTime()).to.be.below(500);
});

// Check specific field values
test("should match expected breed", function() {
  const dog = res.getBody();
  expect(dog.breed).to.equal("Dalmatian");
});

// Negative testing
test("should not contain sensitive data", function() {
  const body = JSON.stringify(res.getBody());
  expect(body).to.not.include('password');
  expect(body).to.not.include('secret');
});
```

## Combining Everything (Example)

By combining **Chaining** and **Testing**, you can create robust integration tests that validate entire workflows:

{{% steps %}}

### Create Dog
**Create Dog**: Post-response script saves ID. Test asserts `201 Created` and validates the response body has all required fields.
### Get Dog
**Get Dog**: Uses `{{newDogId}}`. Test asserts `200 OK`, verifies the name matches what was sent, and checks that timestamps are present.
### Delete Dog
**Delete Dog**: Uses `{{newDogId}}`. Test asserts `204 No Content`. A follow-up GET verifies the dog is truly gone with a `404`.

{{% /steps %}}

This pattern — **create, verify, clean up** — is the foundation of reliable API testing. When you run this sequence via the CLI (Lesson 5), you get a fully automated integration test suite.

{{< callout type="sparkles" >}}
  **Best Practice**: Always clean up after your tests. If you create a resource for testing, delete it at the end. This ensures your tests are repeatable and don't leave stale data in the system.
{{< /callout >}}

---

## What's Next?

In **[Lesson 4: Protocol Deep Dives]({{< ref "/Lesson 4" >}})**, you'll go beyond REST and learn how to use Bruno to interact with WebSocket connections for real-time data, gRPC services for high-performance RPC calls, and GraphQL endpoints for flexible data querying.
