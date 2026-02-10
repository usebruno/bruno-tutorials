---
title: 4. Collaboration & Git
type: docs
weight: 4
---

One of Bruno's strongest features is that it saves collections as files directly on your filesystem. This means we can use Git related workflows without any proprietary sync mechanisms.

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

Open `Doggy Daycare/Dogs/Get All Dogs.yml` in a text editor. You'll see something like:

```text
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

```text
info:
  name: Dogs
  type: folder
  seq: 1

request:
  auth: inherit
```

Open `environments/Local.yml` in a text editor. You'll see something like:

```text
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
They open the folder in Bruno (`Open Collection`).
### Make Changes
They make changes (e.g., add a new request).
### Commit and Push
They commit and push.
### Pull Changes
You pull the changes.

{{% /steps %}}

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
  Bruno stores environment variables in `.yml` files inside `environments/`. The "Secret" variables are NOT written to these files, so it is safe to commit `environments/Local.yml` without leaking your API keys.
{{< /callout >}}

## Git Changes via UI

Bruno also provides a UI for managing Git changes. You can see the Git status of your collection in the bottom right corner of the window.

