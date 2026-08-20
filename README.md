# AI Error Parser

![CI](https://github.com/Qyroxen/AI-Error-Parser/actions/workflows/ci.yml/badge.svg) ![Go](https://img.shields.io/badge/Go-1.23+-00ADD8?style=flat&logo=go) ![License](https://img.shields.io/badge/License-MIT-yellow.svg) ![Stars](https://img.shields.io/github/stars/Qyroxen/AI-Error-Parser?style=social)

> Parse and understand error messages with AI - never Google error messages again

[![Star Badge](https://img.shields.io/github/stars/Qyroxen/AI-Error-Parser?style=social)](https://github.com/Qyroxen/AI-Error-Parser/stargazers)

## What is it?

AI Error Parser takes cryptic error messages and explains them in plain English with fix suggestions.

## Why should you care?

Error messages are often cryptic and unhelpful. This tool makes them understandable.

## Demo

```bash
./ai-error-parser parse "fatal error: all goroutines are asleep - deadlock!"
```

**Output:**
```
Error Explanation:
  Type: Runtime Error
  Cause: All goroutines are blocked, creating a deadlock
  Fix: Ensure at least one goroutine can proceed (check channel operations)
```

## Features

- Parse any error message
- Plain English explanations
- Fix suggestions
- Works with any programming language
- CLI and library usage

## Quick Start

```bash
# Install
git clone https://github.com/Qyroxen/AI-Error-Parser.git
cd AI-Error-Parser
go build -o ai-error-parser .

# Run
./ai-error-parser "error message here"
```

## CLI Flags

| Flag | Description | Default |
|------|-------------|---------|
| `--error` | Error message to parse | (required) |
| `--context` | Additional context | `none` |
| `--lang` | Programming language | `auto` |
| `--fix` | Suggest fixes | `true` |

## Examples

# Parse a Go error
./ai-error-parser parse "concurrent map read and map write"

# Parse with context
./ai-error-parser parse "undefined reference" --context "compiling main.go"

# Parse Python error
./ai-error-parser parse "TypeError: argument of type 'int' is not iterable" --lang python

## Contributing

Contributions are welcome! Please see [CONTRIBUTING.md](CONTRIBUTING.md) for details.

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

---

<p align="center">
  <a href="https://github.com/Qyroxen/AI-Error-Parser/stargazers">
    <img src="https://img.shields.io/github/stars/Qyroxen/AI-Error-Parser?style=social" alt="Star this repo">
  </a>
  <a href="https://github.com/Qyroxen/AI-Error-Parser/network/members">
    <img src="https://img.shields.io/github/forks/Qyroxen/AI-Error-Parser?style=social" alt="Fork this repo">
  </a>
  <a href="https://github.com/Qyroxen/AI-Error-Parser/issues">
    <img src="https://img.shields.io/github/issues/Qyroxen/AI-Error-Parser" alt="Issues">
  </a>
</p>
