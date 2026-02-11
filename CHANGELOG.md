# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [1.0.0] - 2026-02-11

### Added
- Initial release of Punter protocol implementation
- Support for upload (C64 → BBS) transfers
- Support for download (BBS → C64) transfers
- C64 file type handling (PRG, SEQ, USR, REL)
- PETSCII to ASCII filename conversion
- Dual checksum verification (Sum + CLC algorithms)
- Configurable timeout and retry settings
- Verbose mode for debugging
- Protocol logging to file
- Complete handshake implementation
- Error recovery with automatic retry
- Synchronet BBS integration support
- Comprehensive test suite
- Detailed documentation

### Technical Details
- Implements classic Punter protocol as used by CGTerm and CCGMS
- Block-based transfer with 128-byte blocks
- Robust error handling and timeout management
- Unix terminal raw mode support
- Clean separation of concerns (protocol/io/c64)

### Compatibility
- Go 1.21 or later
- Linux (x86_64, ARM64, 386)
- Synchronet BBS 3.19+
- C64/C128 terminal programs: CGTerm, CCGMS, Novaterm, DesTerm

[1.0.0]: https://github.com/yourusername/punter/releases/tag/v1.0.0
