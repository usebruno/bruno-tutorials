---
title: 3. Installing and Configuring Bruno
type: docs
weight: 3
---

{{< callout type="info" >}}
  **What You'll Learn**: How to install the Bruno desktop application and CLI on your operating system, and verify that everything is working.
{{< /callout >}}

## System Requirements

Before installing, ensure your system meets these minimum requirements:

- **Operating System**: macOS 10.15+, Windows 10+, or a modern Linux distribution
- **Disk Space**: ~200 MB for the desktop application
- **Node.js** (optional, for CLI): Version 18 or higher

## Installation

Bruno is available for macOS, Windows, and Linux. Detailed download links can be found on the [official downloads page](https://www.usebruno.com/downloads).

### macOS

**Via Homebrew:**
```bash
brew install --cask bruno
```

**Via DMG:**
[Download](https://www.usebruno.com/downloads) the `.dmg` file for Apple Silicon or Intel from the website and drag it to Applications.

### Windows

**Via Chocolatey:**
```powershell
choco install bruno
```

**Via Scoop:**
```powershell
scoop bucket add extras
scoop install bruno
```

**Via Exe:**
[Download](https://www.usebruno.com/downloads) the setup `.exe` from the website and run it.

### Linux

**Via Snap:**
```bash
snap install bruno
```

**Via Apt (Debian/Ubuntu):**
```bash
# Create keyrings directory 
sudo mkdir -p /etc/apt/keyrings 

# Update and install GPG and curl 
sudo apt update && sudo apt install gpg curl 

# List existing keys (optional) 
sudo gpg --list-keys 

# Add the Bruno repository key 
curl -fsSL "https://keyserver.ubuntu.com/pks/lookup?op=get&search=0x9FA6017ECABE0266" | gpg --dearmor | sudo tee /etc/apt/keyrings/bruno.gpg > /dev/null 

# Set permissions for the GPG key file 
sudo chmod 644 /etc/apt/keyrings/bruno.gpg 

# Add the Bruno repository 
echo "deb [arch=amd64 signed-by=/etc/apt/keyrings/bruno.gpg] http://debian.usebruno.com/ bruno stable" | sudo tee /etc/apt/sources.list.d/bruno.list 

# Update and install Bruno 
sudo apt update && sudo apt install bruno
```

**Via AppImage or Deb/Rpm:**
[Download](https://www.usebruno.com/downloads) the appropriate package from the website.

## First Launch

After installation, launch Bruno from your applications menu or dock. You should see a clean, minimal interface with:

- A **sidebar** on the left for managing collections
- A **main pane** where you'll build and view requests
- A **preference bar** along the bottom with settings, theme toggle, and version info

Don't worry about the details of the interface yet — we'll explore it thoroughly in the next section when we make our first request.

## CLI Installation (Optional)

Bruno also has a CLI runner called `bru` that allows you to run collections from the terminal. This is powerful for CI/CD pipelines and automated testing, which we'll cover in detail in **Lesson 5**.

**Using NPM:**
```bash
npm install -g @usebruno/cli
```

Verify the installation:
```bash
bru --version
```

{{< callout type="info" >}}
  **Note**: 
  The CLI is optional for now. If you don't have Node.js installed, you can skip this step and come back to it in Lesson 5 when we cover CI/CD integration.
{{< /callout >}}

## Troubleshooting

| Issue | Solution |
|:------|:---------|
| Bruno won't launch | Try running as administrator / with `sudo` |
| `bru: command not found` | Ensure Node.js `bin` directory is in your `PATH` |
| Permission denied (Linux) | Make the AppImage executable: `chmod +x Bruno-*.AppImage` |
| Homebrew install fails | Run `brew update` first, then retry |