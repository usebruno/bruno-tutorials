---
title: "2.Running Collections"
weight: 2
type: docs
---

Once the CLI is installed, you can run your collections directly from the terminal. This is done using the `bru run` command.

## Basic Usage

Navigate to the directory containing your collection. For our **Doggy Daycare** project, this would be:

```bash
cd bruno-tutorial/DoggyDaycare
```

To run the entire collection, with the Local Environment selected, simply execute:

```bash
bru run --env Local
```

This will execute all requests in the collection in the order they appear (alphabetical by folder/file unless a sequence is defined in `bruno.json`).

{{< callout type="warning" >}}
  **Note**: 
  That this may fail because the certain requests depend on variables that are set in other requests.
{{< /callout >}}

## Handling Variables (e.g. {{newDogId}})

One of the most powerful features of the CLI is that it maintains the **runtime state** of your variables, just like the desktop app.

For example, consider our Doggy Daycare workflow:

{{% steps %}}

### Create Dog
**Create Dog**: We send a POST request to create a dog. In the *Post Response* script, we capture the ID:
    ```javascript
    bru.setVar("newDogId", res.body.id);
    ```

Let's do this by running the following:
```bash
bru run Dogs/Create Dog.yml --env Local
```

which results in:

```bash
📊 Execution Summary
┌───────────────┬──────────────┐
│ Metric        │    Result    │
├───────────────┼──────────────┤
│ Status        │    ✓ PASS    │
├───────────────┼──────────────┤
│ Requests      │ 1 (1 Passed) │
├───────────────┼──────────────┤
│ Tests         │     0/0      │
├───────────────┼──────────────┤
│ Assertions    │     0/0      │
├───────────────┼──────────────┤
│ Duration (ms) │      46      │
└───────────────┴──────────────┘
```

### Get Dog

Questions:

1. When running create dog, how do I get the actual response?
2. How can I get the newDogId variable?
3. Do sequences need to be set manually?

**Get Dog**: In a subsequent request, we use that variable to fetch any details or verify the creation:
    ```http
    GET /api/dogs/{{newDogId}}
    ```

Now let's run **Get Dog**
```bash
#TODO: Not working, how can I get the newDogId variable?
bru run Dogs/Get Dog.yml --env Local
```

When you run `bru run`, Bruno executes the "Create Dog" request first, sets the `newDogId` variable, and then correctly substitutes `{{newDogId}}` in the "Get Dog" request. You don't need to do anything special; the context is preserved automatically for the duration of the run.

{{% /steps %}}

## Understanding the Output

When the run completes, you will see a summary table in your terminal. Here is how to interpret it:

-   **Requests**: Tracks the HTTP status of the calls.
    -   *Passed*: The request received a response (usually 2xx/3xx depending on configuration) and no network error occurred.
    -   *Failed*: The request could not be sent or the server returned a hard error code (if configured to fail on error).
-   **Tests**: Counts the results of your JavaScript tests written in the `Tests` tab (e.g., `expect(res.status).to.equal(200)`).
-   **Assertions**: Counts the results of the declarative assertions configured in the `Assertions` tab (e.g., `res.body.id : eq : 1`).
-   **Duration**: The total execution time for all requests and scripts.

## Useful Flags

-   `--env [name]`: Specify the environment to use (e.g., `Local`).
-   `--output [path]`: Export the results to a file.
-   `--format [json|junit]`: Specify the output format for reports.
