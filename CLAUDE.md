# Claude Development Guide

This document provides guidelines for maintaining and developing the Punter project. It's intended for both human developers and AI assistants working on this codebase.

## Project Overview

Punter is a Go implementation of the Commodore 64/128 Punter file transfer protocol for Synchronet BBS systems. The project prioritizes compatibility with vintage hardware and reliability over performance.

## Branching Strategy

All work must be done in a feature branch. Never commit directly to `master`. Create a descriptive branch name (e.g., `fix/checksum-rotation`, `feat/rel-file-support`) and submit changes via pull request.

## Release Semantics

This project follows [Semantic Versioning 2.0.0](https://semver.org/):

### Version Format: MAJOR.MINOR.PATCH

- **MAJOR**: Incompatible API changes or protocol breaking changes
  - Example: Changing command-line arguments, protocol implementation changes that break C64 compatibility
  - Current: v1.x.x

- **MINOR**: New functionality in a backwards-compatible manner
  - Example: Adding new flags, supporting new file types, new features
  - Increment when: New protocol features, new command options, new transfer modes

- **PATCH**: Backwards-compatible bug fixes
  - Example: Fixing checksum calculations, fixing timeout issues, fixing file handling bugs
  - Increment when: Bug fixes, documentation updates, minor improvements

### Version Locations

Update version in these locations:
1. `main.go` - `const version = "x.y.z"`
2. Git tags - `git tag vx.y.z`

### Release Process

1. **Update Version Number**
   ```bash
   # Edit main.go and update the version constant
   vim main.go  # Change: const version = "x.y.z"
   ```

2. **Update CHANGELOG.md** (if exists, otherwise update README.md)
   - List all changes since last release
   - Categorize: Added, Changed, Fixed, Removed

3. **Commit Changes**
   ```bash
   git add main.go CHANGELOG.md
   git commit -m "Release vx.y.z"
   ```

4. **Create Git Tag**
   ```bash
   git tag -a vx.y.z -m "Release vx.y.z"
   git push origin main --tags
   ```

5. **Build Release Binaries**
   ```bash
   # Linux x86_64
   GOOS=linux GOARCH=amd64 go build -o punter-linux-amd64 -ldflags="-s -w"

   # Linux ARM64
   GOOS=linux GOARCH=arm64 go build -o punter-linux-arm64 -ldflags="-s -w"

   # Linux 386
   GOOS=linux GOARCH=386 go build -o punter-linux-386 -ldflags="-s -w"
   ```

6. **Create GitHub Release**
   - Go to GitHub Releases page
   - Click "Draft a new release"
   - Select the tag created above
   - Upload compiled binaries
   - Add release notes from CHANGELOG

## Project Structure

```
punter/
├── main.go              # Entry point, CLI argument parsing
├── go.mod               # Go module definition
├── go.sum               # Dependency checksums
├── README.md            # User documentation
├── CLAUDE.md            # This file - development guide
├── LICENSE              # Public domain license
├── .gitignore           # Git ignore rules
├── c64/                 # Commodore 64 specific code
│   ├── filetype.go      # C64 file type handling, PETSCII conversion
│   └── filetype_test.go # Tests for file type handling
├── io/                  # I/O primitives
│   └── terminal.go      # Terminal I/O, raw mode, logging
└── protocol/            # Punter protocol implementation
    ├── checksum.go      # Checksum algorithms (Sum, CLC)
    ├── checksum_test.go # Checksum tests
    ├── handshake.go     # Protocol handshake logic
    ├── handshake_test.go# Handshake tests
    ├── packets.go       # Packet encoding/decoding
    ├── packets_test.go  # Packet tests
    └── punter.go        # Main protocol state machine
```

## Code Organization

### Package Responsibilities

- **main**: CLI interface, configuration, error handling
- **c64**: Commodore-specific file format and character encoding
- **io**: Low-level terminal I/O, logging, raw mode
- **protocol**: Punter protocol state machine and packet handling

### Design Principles

1. **Separation of Concerns**: Protocol logic is independent of I/O
2. **Testability**: All protocol logic has unit tests
3. **Explicit Error Handling**: No panics in normal operation
4. **Minimal Dependencies**: Only golang.org/x/sys for terminal control
5. **Unix Philosophy**: Do one thing well, use stdin/stdout

## Development Guidelines

### Adding New Features

1. **Protocol Changes**: Must maintain compatibility with C64 terminals
2. **New Flags**: Add to both `main.go` and README.md usage section
3. **New File Types**: Add to `c64/filetype.go` with appropriate tests
4. **Error Handling**: Always return errors, don't panic

### Code Style

- Follow standard Go conventions (gofmt, golint)
- Use descriptive variable names
- Comment exported functions and types
- Keep functions small and focused
- Prefer explicit code over clever code

### Testing

```bash
# Run all tests
TMPDIR=/tmp go test ./... -v

# Run specific package tests
TMPDIR=/tmp go test ./protocol -v
TMPDIR=/tmp go test ./c64 -v

# Run with race detector
TMPDIR=/tmp go test ./... -race

# Run with coverage
TMPDIR=/tmp go test ./... -cover
```

### Performance Considerations

- Protocol is designed for 300-9600 baud connections
- Optimize for reliability over speed
- Timeout values should be generous (defaults: 1000ms)
- Retry logic is critical for noisy connections

## Common Tasks

### Adding a New Protocol Command

1. Add constant to `protocol/packets.go`
2. Update handshake logic in `protocol/handshake.go`
3. Add tests for new command
4. Update protocol documentation in README.md

### Adding a New File Type

1. Add constant to `c64/filetype.go`
2. Update file extension mapping
3. Add tests for new type
4. Document in README.md File Types section

### Fixing a Bug

1. Write a failing test that reproduces the bug
2. Fix the bug
3. Verify test passes
4. Add regression test if needed
5. Update PATCH version

## Dependencies

### Current Dependencies

- `golang.org/x/sys` - Unix terminal control (termios)

### Adding Dependencies

Only add dependencies if absolutely necessary. Consider:
- Is it in the standard library?
- Can we implement it ourselves in <100 lines?
- Does it have good maintenance history?
- Is it compatible with old Linux kernels?

## Compatibility

### Go Version

- Minimum: Go 1.21
- Current development: Go 1.25+
- Keep backwards compatible with older Go versions when possible

### Operating System

- Primary: Linux (x86_64, ARM64)
- Uses Unix-specific terminal control
- No Windows support (serial I/O differences)

### Hardware Compatibility

- Tested with: Commodore 64, 128
- Terminal programs: CGTerm, CCGMS, Novaterm, DesTerm
- Modem: Any UP9600 compatible, WiFi modems (WiModem, WiFi232)

## Debugging

### Enable Verbose Mode

```bash
punter upload /tmp -verbose
```

### Check Log File

```bash
tail -f punter.log
```

### Common Issues

- **Checksum errors**: Connection noise, baud rate mismatch
- **Timeouts**: Increase `-timeout` flag
- **Lost sync**: Terminal echo enabled, flow control issues
- **File not saved**: Permission issues, invalid path

## Release Checklist

- [ ] All tests pass: `TMPDIR=/tmp go test ./... -v`
- [ ] Version updated in `main.go`
- [ ] CHANGELOG.md updated (or README.md)
- [ ] README.md reflects new features/changes
- [ ] Code formatted: `go fmt ./...`
- [ ] No linting issues: `go vet ./...`
- [ ] Git tag created: `git tag vX.Y.Z`
- [ ] Binaries built for Linux amd64, arm64, 386
- [ ] GitHub release created with binaries
- [ ] Release notes published

## Communication

### Commit Messages

Follow conventional commits format:

```
<type>: <subject>

<body>

<footer>
```

Types:
- `feat`: New feature
- `fix`: Bug fix
- `docs`: Documentation only
- `test`: Adding or updating tests
- `refactor`: Code change that neither fixes a bug nor adds a feature
- `perf`: Performance improvement
- `chore`: Maintenance tasks

Examples:
```
feat: add support for REL file type

Implement proper handling of Commodore REL (relative) files
with record structure preservation.

Closes #42

fix: correct CLC checksum rotation

The rotate-left operation was incorrectly implemented, causing
checksum mismatches on certain block sequences.

Fixes #38
```

## Documentation

### User-Facing Documentation

- README.md: Installation, usage, troubleshooting
- Help text in `main.go`: Quick reference
- Protocol details: README.md Protocol Details section

### Developer Documentation

- This file (CLAUDE.md): Development guidelines
- Code comments: Implementation details
- Test files: Usage examples

## Testing Strategy

### Unit Tests

- All protocol logic in `protocol/` package
- All C64 file handling in `c64/` package
- Checksum algorithms thoroughly tested
- PETSCII conversion tested with known values

### Integration Tests

- Manual testing with real C64 hardware
- Testing with VICE emulator
- Testing with Synchronet BBS

### Test Coverage Goals

- Protocol package: >90%
- C64 package: >90%
- Main: Not tested (thin CLI wrapper)

## Security Considerations

- Input validation on filenames (path traversal prevention)
- File permission checks before writing
- No arbitrary code execution
- Safe handling of untrusted input from serial connection

## Future Enhancements

Ideas for future development:

1. **Compression Support**: Optional compression for faster transfers
2. **Progress Reporting**: Better progress indicators for users
3. **Multi-file Transfer**: Batch file transfer support
4. **Protocol Variants**: Support for Punter+ or other variants
5. **Error Statistics**: Detailed error reporting and statistics

## Contributing

This is an open source project. Contributions welcome:

1. Fork the repository
2. Create a feature branch
3. Make your changes with tests
4. Submit a pull request

## License

This project is released into the public domain. See LICENSE file.

## Resources

- [Semantic Versioning](https://semver.org/)
- [Conventional Commits](https://www.conventionalcommits.org/)
- [Go Code Review Comments](https://github.com/golang/go/wiki/CodeReviewComments)
- [Effective Go](https://golang.org/doc/effective_go.html)
- [CGTerm Reference Implementation](https://github.com/MagerValp/CGTerm)

## Maintenance Notes

### Long-term Stability

This project implements a 1980s protocol. Changes should be rare and conservative:
- Protocol implementation should not change unless fixing bugs
- Command-line interface should remain stable
- Focus on reliability and bug fixes over new features

### Deprecation Policy

If breaking changes are necessary:
1. Announce deprecation in release notes
2. Provide migration guide
3. Support old behavior for at least 2 minor versions
4. Remove in next major version

---

Last updated: 2026-02-11
