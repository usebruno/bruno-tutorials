---
title: 4. Collaboration & Git
type: docs
weight: 4
---

{{< callout type="info" >}}
  **What You'll Learn**: How Bruno's filesystem-based storage enables seamless Git workflows, including version control, code reviews, branching, and team collaboration.
{{< /callout >}}

One of Bruno's strongest features is that it saves collections as files directly on your filesystem. This means we can use Git-based workflows without any proprietary sync mechanisms — a fundamental advantage over cloud-based API tools.

## The `OpenCollection (YAML)` File Format

Navigate to the folder where you created your `Doggy Daycare` collection using your file explorer or terminal.

```bash
cd ~/Documents/Bruno-Collections/
ls -R
```

You will see a structure like this:
```text
workspace.yml
'Doggy Daycare'/
  opencollection.yml
  Dogs/
    'Create Dog.yml'  'Delete Dog.yml'  'Get All Dogs.yml'  'Get Dog.yml'  'Update Dog.yml'   folder.yml
  Attendance/
    CheckIn.yml  folder.yml
  environments/
    Local.yml
```

Every request, folder, and environment is a separate file. This means:
- **Each change is trackable**: Adding a request = adding a file. Modifying a request = modifying a file.
- **Diffs are meaningful**: Because YAML is text-based, `git diff` shows you exactly what changed in a request.
- **Merge conflicts are manageable**: Unlike binary database files, YAML files can be merged using standard Git tools.

Open `Doggy Daycare/Dogs/Get All Dogs.yml` in a text editor. You'll see something like:

```yaml
info:
  name: Get All Dogs
  type: http
  seq: 1

http:
  method: GET
  url: "{{baseURL}}/dogs"
  auth: inherit

settings:
  encodeUrl: true
  timeout: 0
  followRedirects: true
  maxRedirects: 5
```

Open `Doggy Daycare/Dogs/folder.yml` in a text editor. You'll see something like:

```yaml
info:
  name: Dogs
  type: folder
  seq: 1

request:
  auth: inherit
```

Open `environments/Local.yml` in a text editor. You'll see something like:

```yaml
info:
  name: Local
  type: environment
  seq: 1

variables:
  baseUrl: http://localhost:8080
```

## Initializing Git

Since this folder is just files, we can turn it into a git repository.

```bash
git init
git add .
git commit -m "Initial commit for Doggy Daycare collection"
```

## Collaborating

To collaborate with teammates:

{{% steps %}}

### Push Repository
Push this repository to GitHub/GitLab.
### Clone Repository
Your teammate clones the repo.
### Open in Bruno
They open the folder in Bruno (`Open Collection`). Bruno automatically discovers the collection structure from the files on disk.
### Make Changes
They make changes (e.g., add a new request, update an environment variable).
### Commit and Push
They commit and push. Because each request is a separate YAML file, the diff clearly shows what changed.
### Pull Changes
You pull the changes. Bruno automatically reflects the updated files — no restart or re-import needed.

{{% /steps %}}

### Branching Workflow

For teams, we recommend a branching workflow:

1. **Create a feature branch**: `git checkout -b add-attendance-tests`
2. **Add your requests** in Bruno — new files appear on disk automatically
3. **Commit and push** the branch
4. **Open a Pull Request** — reviewers can see exactly which requests were added or modified in the diff
5. **Merge** — the new requests are available to everyone after pulling

This is the same workflow developers use for code, applied to API collections. No proprietary sync, no conflicts about who has the latest version.

## Ignoring Secrets with `.gitignore`

Bruno automatically handles secrets correctly if you checked the **Secret** box in the Environment manager. However, it is also good practice to ensure you don't commit any temporary files.

Create a `.gitignore` in your collection root:

```text
.DS_Store
*.log
.env
```

{{< callout type="info" >}}
  **Note**: 
  Bruno stores environment variables in `.yml` files inside `environments/`. The "Secret" variables are NOT written to these files, so it is safe to commit `environments/Local.yml` without leaking your API keys. Secret values are stored separately on each team member's machine.
{{< /callout >}}

## Git Changes via UI

Bruno also provides a built-in UI for managing Git changes. You can see the Git status of your collection by clicking the **Branch Icon** in the top right of the collection view. This shows:

- Modified files
- Untracked (new) files
- The current branch name

While the built-in Git view is convenient for quick checks, we recommend using your preferred Git client (terminal, VS Code, GitKraken, etc.) for more complex operations like rebasing or resolving merge conflicts.

---

## What's Next?

In **[Lesson 3: Scripting & Automation]({{< ref "/Lesson 3" >}})**, you'll learn how to supercharge your workflow with JavaScript scripting. We'll cover pre-request scripts for generating dynamic data, post-response scripts for capturing values, request chaining to automate multi-step workflows, and writing automated tests.
