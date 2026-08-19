# AI Error Parser

Parse and analyze error logs with AI - get instant explanations and fix suggestions for any error.

[![Go Version](https://img.shields.io/badge/Go-1.23%2B-00ADD8?style=flat&logo=go)](https://go.dev/)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)
[![PRs Welcome](https://img.shields.io/badge/PRs-welcome-brightgreen.svg)](http://makeapullrequest.com)
[![CI](https://github.com/Qyroxen/ai-error-parser/actions/workflows/ci.yml/badge.svg)](https://github.com/Qyroxen/ai-error-parser/actions/workflows/ci.yml)

> Parse and analyze error logs with AI - get instant explanations and fix suggestions for any error.

## What is it?

AI Error Parser is a command-line tool built with Go that helps developers parse and analyze error logs with ai - get instant explanations and fix suggestions for any error. It's designed to be fast, reliable, and easy to use.

## Why?

Every developer needs ai error parser — but existing tools are either too complex, too slow, or require cloud dependencies. We built AI Error Parser to be:
- **Fast** — Written in Go for maximum performance
- **Offline** — No cloud dependencies, your data stays on your machine
- **Simple** — Clean CLI interface with sensible defaults
- **Extensible** — Easy to customize and integrate into your workflow

## Features

- **Parse stack traces from any language** — Parse stack traces from any language
- **AI-powered error explanations** — AI-powered error explanations
- **Fix suggestions with code examples** — Fix suggestions with code examples
- **Pattern detection across log files** — Pattern detection across log files
- **Integration with popular logging frameworks** — Integration with popular logging frameworks
- **Export analysis to JSON/HTML** — Export analysis to JSON/HTML

## Quick Start

### Prerequisites

- Go 1.23 or later

### Install

```bash
# Install with go install
go install github.com/Qyroxen/ai-error-parser@latest

# Or build from source
git clone https://github.com/Qyroxen/ai-error-parser.git
cd ai-error-parser
go build -o ai-error-parser .
```

### Usage

```bash
# Basic usage
.ai-error-parser --help

# Example
./ai-error-parser parse --input error.log --verbose
```

## Output

```
AI Error Parser v1.0.0

Scanning...

✓ Analysis complete
✓ Results ready

{
  "status": "success",
  "results": [...]
}
```

## Configuration

Create a `.config.yaml` file in your project root:

```yaml
# Configuration options
verbose: true
output: json
timeout: 30s
```

## CLI Flags

```
ai error parser [command]

Flags:
  --path string      Target path (default ".")
  --format string    Output format: json, text (default "text")
  --verbose          Enable verbose output
  --config string    Config file path
  --output string    Output file path
```

## Examples

### Basic Example

```bash
.ai-error-parser --path ./src
```

### Advanced Example

```bash
.ai-error-parser --path ./src --format json --output report.json --verbose
```

### CI/CD Integration

```yaml
# .github/workflows/ci.yml
- name: Run AI Error Parser
  run: |
    go install github.com/Qyroxen/ai-error-parser@latest
    ai-error-parser --path . --format json --output report.json
```

## Documentation

- [Getting Started](docs/getting-started.md)
- [Configuration](docs/configuration.md)
- [API Reference](docs/api-reference.md)
- [Examples](examples/)
- [Contributing](CONTRIBUTING.md)

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

1. Fork the repository
2. Create your feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add some amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## Author

**Qyroxen** - [GitHub](https://github.com/Qyroxen)

---

**Found this useful?** Give it a ⭐ on GitHub!
