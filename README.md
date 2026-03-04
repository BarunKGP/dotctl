# dotctl — Dotfiles Installation & Management CLI

A modern Go-based CLI for installing and managing portable shell/editor/terminal configurations
across WSL2, macOS, and Linux.

## Installation

### Via go install (requires Go 1.22+)

```bash
go install github.com/BarunKGP/dotctl@latest
```

### Via Homebrew (macOS)

```bash
brew install BarunKGP/tap/dotctl
```

### Download binary from GitHub Releases

Visit [Releases](https://github.com/BarunKGP/dotctl/releases) and download the appropriate
binary for your OS/architecture.

## Usage

```bash
dotctl install                      # Full installation
dotctl install --minimal            # Minimal setup (shell + git only)
dotctl doctor                       # Check system health
dotctl packages install --dry-run   # Preview package installation
dotctl env render                   # Generate language environment script
```

### Available Commands

- **install** — Install and configure dotfiles
  - `--minimal` — Skip non-essential packages (nvim, tmux)
  - `--no-packages` — Skip package installation; only stow dotfiles
  - `--skip-optional` — Skip optional packages (espanso)
  - `--profile <name>` — Use a specific installation profile
  - `--dry-run` — Preview changes without making them

- **packages** — Manage package installation
  - `install [flags]` — Install packages

- **stow** — Manage dotfile symlinks
  - `apply <package>` — Apply a specific stow package
  - `remove <package>` — Remove a stow package

- **env** — Manage environment configuration
  - `render` — Generate language environment variables

- **doctor** — Diagnose system setup
  - Check for required tools
  - Validate configuration files

## For Dotfiles Integration

Clone your dotfiles repo and run:

```bash
git clone https://github.com/USERNAME/dotfiles.git ~/.dotfiles
cd ~/.dotfiles
dotctl install
```

## Development

```bash
make build      # Compile binary
make test       # Run tests
make install    # Install to $GOPATH/bin
```

## Features

- **Cross-platform**: WSL2, macOS, Linux
- **Package managers**: apt, apk, brew, dnf
- **YAML configuration**: Define profiles and packages in dotctl.yaml
- **Language detection**: Automatically detects Go, Python, Node.js installations
- **Dry-run mode**: Preview all changes before applying
- **Fallback support**: Uses packages.conf if dotctl.yaml not found

## License

This project is licensed under the GNU General Public License v3.0 — 
see the [LICENSE](LICENSE) file for details.
