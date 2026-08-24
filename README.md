# 🤖 Ai Error Parser

![Go](https://img.shields.io/badge/Go-1.21%2B-00ADD8?style=for-the-badge&logo=go&logoColor=white)
![License](https://img.shields.io/badge/License-MIT-00ADD8?style=for-the-badge)
![CI](https://img.shields.io/badge/CI-GitHub%20Actions-2088FF?style=for-the-badge&logo=githubactions&logoColor=white)
![CodeQL](https://img.shields.io/badge/CodeQL-Security-00ADD8?style=for-the-badge)
![Lint](https://img.shields.io/badge/GolangCI--Lint-Passing-00ADD8?style=for-the-badge)
![Dependabot](https://img.shields.io/badge/Dependabot-Enabled-025E9C?style=for-the-badge&logo=dependabot&logoColor=white)

> AI-Error-Parser - Open source tool by AetherCodeHQ

`ai` `cli` `developer-tools` `error-handling` `golang` `open-source`

## What is it?

**Ai Error Parser** is a ai/ml tool designed for developers who need fast, reliable, and offline-capable tools. Built with Go for maximum performance and minimal resource usage.

## Why should you care?

- 🚀 **Fast** — Compiled Go binary, no runtime dependencies
- 🔒 **Secure** — CodeQL security analysis + Dependabot
- 🌐 **Offline-first** — Works without internet connection
- 📦 **Lightweight** — Single binary, minimal footprint
- 🛠️ **Developer-friendly** — Clean CLI with helpful documentation

## Quick Start

### Prerequisites
- Go 1.21 or higher

### Install from source
```bash
git clone https://github.com/AetherCodeHQ/AI-Error-Parser.git
cd AI-Error-Parser
go build -o AI-Error-Parser .
```

### Run
```bash
./AI-Error-Parser --help
```

## Usage

```bash
# Basic usage
./AI-Error-Parser --path ./target

# With options
./AI-Error-Parser --path ./target --format json --output report.json

# Verbose mode
./AI-Error-Parser --path ./target --verbose
```

## Features

- ✅ High-performance Go implementation
- ✅ Cross-platform support (Windows, Linux, macOS)
- ✅ JSON export for CI/CD integration
- ✅ Colored terminal output
- ✅ Configurable via YAML/JSON
- ✅ Comprehensive documentation

## CLI Flags

| Flag | Description | Default |
|------|-------------|---------|
| `--path` | Target directory | `.` |
| `--format` | Output format (json, text, badge) | `text` |
| `--output` | Output filename | `stdout` |
| `--verbose` | Enable verbose output | `false` |
| `--config` | Config file path | - |

## Examples

### Basic scan
```bash
./AI-Error-Parser --path ./my-project
```

### JSON report
```bash
./AI-Error-Parser --path ./my-project --format json --output report.json
```

### CI/CD integration
```yaml
# .github/workflows/scan.yml
- name: Run Ai Error Parser
  run: ./AI-Error-Parser --path . --format json --output report.json
```

## Development

```bash
# Clone the repo
git clone https://github.com/AetherCodeHQ/AI-Error-Parser.git
cd AI-Error-Parser

# Build
go build -o AI-Error-Parser .

# Run tests
go test ./...

# Lint
golangci-lint run
```

## Contributing

Contributions are welcome! Please see [CONTRIBUTING.md](CONTRIBUTING.md) for guidelines.

## Security

If you discover a security vulnerability, please report it responsibly. See [SECURITY.md](SECURITY.md) for details.

## License

This project is licensed under the MIT License — see the [LICENSE](LICENSE) file for details.

---

<p align="center">
  Built with ❤️ by <a href="https://github.com/AetherCodeHQ">AetherCode</a> • <a href="https://github.com/AetherCode-Core">AetherCode-Core</a>
</p>


---

## What's New in v2.0.0

- Professional documentation with badges
- CI/CD pipeline with GitHub Actions
- Security analysis with CodeQL
- Dependency management with Dependabot
- Code quality with GolangCI-Lint
- Issue and PR templates
- Contributing guidelines

## Categories

| Category | Description |
|----------|-------------|
| AI & Machine Learning | This project is part of the AetherCode ecosystem |

## Related Projects

Part of [AetherCode Core](https://github.com/AetherCode-Core) ecosystem.

---
## Changelog
### v2.0.0-2208
- Auto updated
- Tag: `v2.0.0-2208`

## What's New in v2.0.0

- **Real Implementation**: All code rewritten from stubs to working tools
- **CLI Interface**: Full command-line interface with subcommands
- **Error Handling**: Comprehensive error handling throughout
- **Documentation**: Updated with usage examples

See [CHANGELOG.md](CHANGELOG.md) for full details.

![Version](https://img.shields.io/badge/Version-v2.1.0-00ADD8?style=for-the-badge)


## What's new in v2.1.0

- Clean CLI with subcommands
- Robust error handling
- Fast, standard-library-only implementation
