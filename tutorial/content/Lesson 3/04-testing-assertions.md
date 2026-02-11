---
title: 4. Assertions & Tests
type: docs
weight: 4
---

Sending requests is only half the battle. To ensure your API is working correctly, you need to verify the responses. Bruno provides a simple yet powerful testing interface.

## Quick Assertions (No Code)

For simple checks, use the **Assert** tab. This allows you to verify values without writing JavaScript.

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

Hit **Send**. You will sees a **Tests** tab appear in the response pane with green checks indicating success.

![Viewing Tests](/images/viewing-tests.png)

## Advanced Tests (JavaScript)

For complex logic, use the **Tests** tab. This allows you to write standard JavaScript assertions using `bru.expect` (similar to Chai assertions).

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

## Combining Everything (Example)

By combining **Chaining** and **Testing**, you can create robust integration tests:

{{% steps %}}

### Create Dog
**Create Dog**: Script saves ID. Test asserts 201 Created.
### Get Dog
**Get Dog**: Uses ID. Test asserts 200 OK and name matches.
### Delete Dog
**Delete Dog**: Uses ID. Test asserts 204 No Content.

{{% /steps %}}
