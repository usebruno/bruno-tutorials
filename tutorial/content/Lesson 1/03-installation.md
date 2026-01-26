---
title: 3. Installing and Configuring Bruno
type: docs
weight: 3
---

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

## Initial Configuration

Once installed, launch Bruno.

### 1. Main Interface
You’ll be greeted by a clean interface.
- **Sidebar**: Where your collections will live.
- **Main Pane**: Where you edit requests and see responses.

### 2. Preference Bar
System preferences are available in the bottom left of the interface.
- **Gear Icon**: Accesses Preferences via the menu.
- **License**: Allows you to enter your license key if you have one.
- **Themes**: Toggle between Light and Dark mode.
- **Notifications**: See notifications.
- **GitHub Repository**: Loads Bruno's GitHub repository.

TODO: Include a screenshot of the UI with outlines of each component.

### 3. CLI Installation (Optional for now)
Bruno also has a CLI runner called `bru`.

**Using NPM:**
```bash
npm install -g @usebruno/cli
```

Verify the installation:
```bash
bru --version
```

We will use the CLI in later lessons to showcase how Bruno can be used for automated testing.
