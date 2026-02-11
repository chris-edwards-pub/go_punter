# Contributing to Punter

Thank you for considering contributing to Punter! This document provides guidelines for contributing to the project.

## Code of Conduct

Be respectful and constructive. This is a community project supporting vintage computing enthusiasts.

## How to Contribute

### Reporting Bugs

If you find a bug, please open an issue with:

1. **Description**: Clear description of the problem
2. **Steps to Reproduce**: Exact steps to reproduce the issue
3. **Expected Behavior**: What you expected to happen
4. **Actual Behavior**: What actually happened
5. **Environment**:
   - Go version (`go version`)
   - OS and architecture (`uname -a`)
   - Synchronet version (if applicable)
   - C64 terminal program and version
   - Connection type (serial, WiFi modem, etc.)
6. **Logs**: Include relevant portions of `punter.log`
7. **Verbose Output**: Run with `-verbose` flag if possible

### Suggesting Features

Feature requests are welcome! Please:

1. Check existing issues to avoid duplicates
2. Explain the use case
3. Consider impact on existing functionality
4. Be aware that protocol changes must maintain C64 compatibility

### Pull Requests

We welcome pull requests! Here's the process:

1. **Fork the Repository**
   ```bash
   git clone https://github.com/yourusername/punter.git
   cd punter
   ```

2. **Create a Branch**
   ```bash
   git checkout -b feature/your-feature-name
   # or
   git checkout -b fix/bug-description
   ```

3. **Make Your Changes**
   - Follow Go conventions (run `gofmt`, `go vet`)
   - Add tests for new functionality
   - Update documentation (README.md, code comments)
   - Keep commits focused and atomic

4. **Test Your Changes**
   ```bash
   # Run all tests
   TMPDIR=/tmp go test ./... -v

   # Run with race detector
   TMPDIR=/tmp go test ./... -race

   # Check formatting
   go fmt ./...

   # Run linter
   go vet ./...
   ```

5. **Commit Your Changes**

   Follow conventional commits format:
   ```
   <type>: <subject>

   <body>

   <footer>
   ```

   Types: `feat`, `fix`, `docs`, `test`, `refactor`, `perf`, `chore`

   Example:
   ```
   fix: correct checksum calculation for large files

   The CLC checksum was overflowing on files larger than 32KB.
   Changed to use proper 16-bit rotation.

   Fixes #42
   ```

6. **Push to Your Fork**
   ```bash
   git push origin feature/your-feature-name
   ```

7. **Open a Pull Request**
   - Provide clear description of changes
   - Reference any related issues
   - Include test results
   - Update CHANGELOG.md if appropriate

## Development Setup

### Prerequisites

- Go 1.21 or later
- Linux system (for terminal control)
- Git
- Text editor or IDE

### Building

```bash
cd punter
go build -o punter
```

### Testing

```bash
# Run all tests
TMPDIR=/tmp go test ./... -v

# Test specific package
TMPDIR=/tmp go test ./protocol -v

# Run with coverage
TMPDIR=/tmp go test ./... -cover -coverprofile=coverage.out
go tool cover -html=coverage.out
```

### Testing with Hardware

If you have C64 hardware:

1. Build the binary
2. Set up on a Synchronet BBS test instance
3. Connect with real C64/128 and compatible terminal
4. Test both upload and download
5. Verify file integrity after transfer

### Testing with VICE Emulator

For testing without real hardware:

1. Install VICE C64 emulator
2. Configure serial port redirection
3. Use CGTerm or CCGMS in emulator
4. Connect to test BBS

## Code Style

### Go Conventions

- Run `gofmt` on all code
- Follow [Effective Go](https://golang.org/doc/effective_go.html)
- Follow [Go Code Review Comments](https://github.com/golang/go/wiki/CodeReviewComments)

### Specific Guidelines

- **Error Handling**: Always return errors, never panic
- **Naming**: Use descriptive names, avoid abbreviations
- **Comments**: Comment exported functions, types, and constants
- **Simplicity**: Prefer clear code over clever code
- **Dependencies**: Avoid adding new dependencies unless necessary

### Example

```go
// GoodExample demonstrates proper style
func GoodExample(data []byte) error {
    if len(data) == 0 {
        return fmt.Errorf("data cannot be empty")
    }

    // Process data with clear logic
    result := processData(data)
    if result == nil {
        return fmt.Errorf("processing failed")
    }

    return nil
}
```

## Testing Guidelines

### Unit Tests

- Test all public functions
- Test edge cases and error conditions
- Use table-driven tests for multiple cases
- Keep tests independent and deterministic

Example:
```go
func TestChecksum(t *testing.T) {
    tests := []struct {
        name string
        data []byte
        want uint16
    }{
        {"empty", []byte{}, 0},
        {"single byte", []byte{0x42}, 0x42},
        {"multiple bytes", []byte{0x01, 0x02}, 0x03},
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            got := Checksum(tt.data)
            if got != tt.want {
                t.Errorf("Checksum() = %v, want %v", got, tt.want)
            }
        })
    }
}
```

### Integration Tests

If adding integration tests:
- Document setup requirements
- Make them optional (build tags)
- Include instructions in test file

## Documentation

### Code Documentation

- Comment all exported functions, types, and constants
- Use godoc format
- Include examples where helpful
- Explain non-obvious implementation details

### User Documentation

Update README.md when:
- Adding new flags or options
- Changing behavior
- Adding new features
- Fixing user-visible bugs

### Developer Documentation

Update CLAUDE.md when:
- Changing architecture
- Adding new packages
- Changing development workflow
- Adding new conventions

## Protocol Compatibility

**Critical**: The Punter protocol implementation must remain compatible with C64 terminals.

Before changing protocol behavior:
1. Consult the CGTerm reference implementation
2. Test with multiple terminal programs
3. Document any deviations from standard
4. Consider making changes optional (flags)

## Review Process

Pull requests are reviewed for:

1. **Correctness**: Does it work as intended?
2. **Testing**: Are there adequate tests?
3. **Style**: Does it follow Go conventions?
4. **Documentation**: Are changes documented?
5. **Compatibility**: Does it maintain backwards compatibility?
6. **Performance**: Is performance acceptable?

Reviews may take a few days. Be patient and responsive to feedback.

## Release Process

For maintainers:

1. Update version in `main.go`
2. Update `CHANGELOG.md`
3. Commit: `git commit -m "Release vX.Y.Z"`
4. Tag: `git tag -a vX.Y.Z -m "Release vX.Y.Z"`
5. Push: `git push origin main --tags`
6. Build binaries for all platforms
7. Create GitHub release with binaries
8. Announce release

## Questions?

- Open an issue for questions
- Check existing issues and documentation first
- Be specific and provide context

## License

By contributing, you agree to release your contributions into the public domain under the project's license (Unlicense).

---

Thank you for contributing to Punter! Your efforts help keep vintage computing alive.
