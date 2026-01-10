---
title: Storing Config and Collaborating with Git
type: docs
weight: 6
---

# Collaboration with Git

One of Bruno's strongest features is that it saves collections as files directly on your filesystem. This means we can use Git related workflows without any proprietary sync mechanisms.

## The `OpenCollection (YAML)` File Format

Navigate to the folder where you created your `Doggy Daycare` collection using your file explorer or terminal.

```bash
cd ~/Documents/Bruno/DoggyDaycare
ls -R
```

You will see a structure like this:
```text
opencollection.yml
Dogs/
  Get All Dogs.yml
  folder.yml
environments/
  Local.yml
```

Open `Dogs/Get All Dogs.yml` in a text editor. You'll see something like:

```text
http:
  method: GET
  url: "{{baseUrl}}/dogs"
  auth: inherit

settings:
  encodeUrl: true
  timeout: 0
  followRedirects: true
  maxRedirects: 5
```

Open `Dogs/folder.yml` in a text editor. You'll see something like:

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
1.  Push this repository to GitHub/GitLab.
2.  Your teammate clones the repo.
3.  They open the folder in Bruno (`Open Collection`).
4.  They make changes (e.g., add a new request).
5.  They commit and push.
6.  You pull the changes.

## Ignoring Secrets with `.gitignore`

Bruno automatically handles secrets correctly if you checked the **Secret** box in the Environment manager. However, it is also good practice to ensure you don't commit any temporary files.

Create a `.gitignore` in your collection root:

```text
.DS_Store
*.log
.env
```

*Note: Bruno stores environment variables in `.yml` files inside `environments/`. The "Secret" variables are NOT written to these files, so it is safe to commit `environments/Local.yml` without leaking your API keys.* 
