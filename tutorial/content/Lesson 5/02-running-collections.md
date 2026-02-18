---
title: "2. Running Collections"
weight: 2
type: docs
---

{{< callout type="info" >}}
  **What You'll Learn**: How to run Bruno collections from the command line, interpret the output, and use CLI flags to control execution.
{{< /callout >}}

Once the CLI is installed, you can run your collections directly from the terminal. This is done using the `bru run` command.

## Basic Usage

Navigate to the directory containing your collection, for example:

```bash
cd Collections/DoggyDaycare
```

To run the entire collection, with the Local Environment selected, simply execute:

```bash
bru run --env Local
```

This will execute all requests in the collection in the order of their `seq` attribute which can be seen in the respective yml file. All pre-request scripts, post-response scripts, assertions, and tests will run exactly as they do in the GUI.

{{< callout type="warning" >}}
  **Note**: 
  This may fail if certain requests depend on variables that are set by other requests that haven't run yet. The `seq` ordering is important — make sure your Create requests run before Update/Delete requests that depend on their IDs.
{{< /callout >}}

## Running a Single Request

One of the most powerful features of the CLI is that it maintains the **runtime state** of your variables, just like the desktop app. This means request chaining works exactly the same way.

For example, consider our Doggy Daycare workflow:

{{% steps %}}

### Create Dog
**Create Dog**: We send a POST request to create a dog. In the *Post Response* script, we capture the ID:
    ```javascript
    bru.setVar("newDogId", res.body.id);
    ```

Let's do this by running the following:
```bash
bru run Dogs/'Create Dog.yml' --env Local
```
### Viewing the Results
The results will be displayed in the terminal, for example:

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

{{% /steps %}}

## Understanding the Output

When the run completes, you will see a summary table in your terminal. Here is how to interpret it:

-   **Requests**: Tracks the HTTP status of the calls.
    -   *Passed*: The request received a response (usually 2xx/3xx depending on configuration) and no network error occurred.
    -   *Failed*: The request could not be sent or the server returned a hard error code (if configured to fail on error).
-   **Tests**: Counts the results of your JavaScript tests written in the `Tests` tab (e.g., `expect(res.status).to.equal(200)`).
-   **Assertions**: Counts the results of the declarative assertions configured in the `Assertions` tab (e.g., `res.body.id : eq : 1`).
-   **Duration**: The total execution time for all requests and scripts.

## Running a Folder

You can run all requests within a specific folder:

```bash
bru run Dogs --env Local
```

This executes only the requests in the `Dogs` folder, in sequence order. This is useful when you want to test a specific domain without running the entire collection.

## Useful Flags

| Flag | Description | Example |
|:-----|:-----------|:--------|
| `--env [name]` | Specify the environment to use | `bru run --env Local` |
| `--output [path]` | Export the results to a file | `bru run --output results.json` |
| `--format [format]` | Specify the output format | `bru run --format junit` |
| `--insecure` | Allow insecure HTTPS connections | `bru run --insecure` |
| `--bail` | Stop execution on first failure | `bru run --bail` |
| `--reporter-html` | Export HTML report | `bru run --reporter-html results.html` |

{{< callout type="sparkles" >}}
  **Tip**: Combine `--bail` with `--env CI` in your CI/CD pipelines to fail fast on the first broken test, saving build time.
{{< /callout >}}
