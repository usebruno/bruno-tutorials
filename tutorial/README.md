# Bruno Tutorials Site

This directory contains the source for the Bruno Tutorials website, built with [Hugo](https://gohugo.io/) and the [Hextra](https://imfing.github.io/hextra/) theme.

## Prerequisites

### Install Hugo

You need **Hugo Extended** version to run this site.

**macOS** (Homebrew):
```bash
brew install hugo
```

**Windows** (Chocolatey):
```bash
choco install hugo-extended
```

**Linux** (Snap):
```bash
snap install hugo
```

Or download the **extended** version from [GitHub Releases](https://github.com/gohugoio/hugo/releases).

## Development

### Run Locally

1. Install Go module dependencies:
   ```bash
   hugo mod tidy
   ```

2. Start the development server:
   ```bash
   hugo server
   ```

3. Open [http://localhost:1313](http://localhost:1313) in your browser.

## Theme

This site uses the **Hextra** theme, a modern, fast, and battery-included Hugo theme for creating documentation sites.

- **Documentation**: [Hextra Docs](https://imfing.github.io/hextra/)
- **Repository**: [GitHub](https://github.com/imfing/hextra)

Key features include:
- Responsive design
- Dark mode support
- Built-in search
- Syntax highlighting
- Shortcodes for alerts, tabs, and more