# Punter - Commodore 64/128 File Transfer Protocol for Synchronet BBS

[![Tests](https://github.com/yourusername/punter/workflows/Tests/badge.svg)](https://github.com/yourusername/punter/actions)
[![Go Report Card](https://goreportcard.com/badge/github.com/yourusername/punter)](https://goreportcard.com/report/github.com/yourusername/punter)
[![License](https://img.shields.io/badge/license-Unlicense-blue.svg)](LICENSE)
[![Go Version](https://img.shields.io/github/go-mod/go-version/yourusername/punter)](go.mod)
[![Release](https://img.shields.io/github/v/release/yourusername/punter)](https://github.com/yourusername/punter/releases)

Punter is an external program for Synchronet BBS that implements the classic Commodore 64/128 Punter file transfer protocol. It enables vintage Commodore users to upload and download files using the Punter protocol from terminal programs like CGTerm, CCGMS, or Novaterm.

## Quick Start

```bash
# Download latest release
wget https://github.com/yourusername/punter/releases/latest/download/punter-linux-amd64
chmod +x punter-linux-amd64
sudo mv punter-linux-amd64 /sbbs/xtrn/punter/punter

# Upload from C64
punter upload /sbbs/uploads

# Download to C64
punter download /sbbs/files/game.prg
```

## Features

- **Bidirectional Transfer**: Support for both uploads (C64→BBS) and downloads (BBS→C64)
- **C64 Filetype Support**: Handles C64-specific file metadata (PRG, SEQ, USR, REL)
- **PETSCII Conversion**: Automatic conversion between PETSCII and ASCII filenames
- **Error Recovery**: Checksum verification with automatic retry on errors
- **Timeout Handling**: Configurable timeouts for robust operation
- **Verbose Mode**: Optional status messages for debugging
- **Protocol Logging**: Detailed protocol trace logging for troubleshooting

## Building

### Prerequisites

- Go 1.21 or later
- Linux system (uses unix terminal control)

### Compile

```bash
cd punter
go build -o punter
```

This creates the `punter` executable.

### Cross-compilation

To build for a different architecture:

```bash
# For ARM64
GOARCH=arm64 go build -o punter-arm64

# For x86_64
GOARCH=amd64 go build -o punter-amd64
```

## Usage

### Command Line

```bash
punter <mode> <filepath> [options]
```

**Modes:**
- `upload` - Receive file from C64/128 to specified directory
- `download` - Send file to C64/128 from specified path

**Options:**
- `-timeout <ms>` - Byte timeout in milliseconds (default: 1000)
- `-retries <n>` - Maximum retry attempts (default: 10)
- `-verbose` - Display status messages during transfer
- `-log <file>` - Log file path (default: punter.log)
- `-help` - Show help message
- `-version` - Show version

### Examples

```bash
# Upload (receive from C64)
punter upload /sbbs/uploads

# Download (send to C64)
punter download /sbbs/files/game.prg

# Verbose mode with custom timeout
punter upload /sbbs/uploads -verbose -timeout 2000

# Custom log file
punter download /sbbs/files/demo.prg -log /var/log/punter.log
```

## Synchronet BBS Integration

### Configuration Steps

1. Copy the compiled `punter` binary to a location accessible by Synchronet (e.g., `/sbbs/xtrn/punter/`)

2. Run Synchronet Configuration (`scfg`) from your Synchronet directory:
   ```bash
   cd /sbbs
   ./scfg
   ```

3. Navigate to: **File Options → Extractable File Types → Transfer Protocols**

4. Add Punter Upload protocol:
   - Press **INS** to insert new protocol
   - **Name**: `Punter Upload`
   - **Command Line**: `/sbbs/xtrn/punter/punter upload /sbbs/uploads`
   - **Access Requirements**: (leave default or set as needed)
   - **Upload/Download**: Select **Upload**
   - **Native Executable**: Select **Yes** (or 32-bit/64-bit as appropriate)
   - Save changes

5. Add Punter Download protocol:
   - Press **INS** to insert another protocol
   - **Name**: `Punter Download`
   - **Command Line**: `/sbbs/xtrn/punter/punter download %f`
   - **Access Requirements**: (leave default or set as needed)
   - **Upload/Download**: Select **Download**
   - **Native Executable**: Select **Yes**
   - Save changes

6. Save all changes and exit SCFG

7. Restart Synchronet if needed

### Synchronet Codes

- `%f` - Full path and filename of file to download
- `%d` - File description
- `%z` - File size in bytes

### Directory Permissions

Ensure the upload directory has proper permissions:

```bash
mkdir -p /sbbs/uploads
chown sbbs:sbbs /sbbs/uploads
chmod 755 /sbbs/uploads
```

## C64/128 Terminal Setup

### Compatible Terminal Programs

- **CGTerm** - Modern open-source terminal (recommended)
- **CCGMS** - Classic terminal program
- **Novaterm** - Popular terminal with Punter support
- **DesTerm** - Supports Punter protocol

### Using CGTerm

1. Connect to your BBS with CGTerm
2. Select **File Transfer** menu
3. Choose **Punter** protocol
4. For upload: Select file to send
5. For download: File will be received automatically

### Transfer Settings

- **Baud Rate**: Match your modem/WiFi adapter settings
- **Handshake**: Hardware (RTS/CTS) or Software (XON/XOFF)
- **Protocol**: Punter or Punter (original)

## Protocol Details

### Punter Protocol Overview

The Punter protocol uses:
- Two checksums per block (sum and CLC)
- Handshake sequences for synchronization
- Block-based transfer with retry on error
- File metadata in PETSCII format

### Packet Structure

```
Bytes 0-1: Sum checksum (16-bit, little-endian)
Bytes 2-3: CLC checksum (16-bit, little-endian)
Byte 4:    Reserved (padding)
Bytes 5-6: Block number (16-bit, little-endian)
Bytes 7+:  Data payload (variable length, typically 128 bytes)
```

### Checksum Algorithms

**Sum Checksum**: Simple 16-bit addition of all data bytes
```
sum = 0
for each byte: sum += byte
```

**CLC Checksum**: XOR with rotate-left
```
clc = 0
for each byte:
    clc ^= byte
    clc = (clc << 1) | (clc >> 15)  // Rotate left 1 bit
```

### Transfer Flow

**Upload (BBS receives):**
1. Send GOO → expect ACK
2. Receive 8-byte filetype block
3. Send GOO → expect ACK
4. Send S/B → expect SYN
5. Send SYN → expect S/B
6. Send GOO → expect ACK
7. Receive data blocks with checksum verification
8. Send GOO/ACK (good) or BAD/ACK (retry) for each block
9. Continue until terminator block (block# ≥ 0xff00)
10. Send S/B → expect SYN
11. Send SYN → expect S/B

**Download (BBS sends):**
1. Expect GOO → send ACK
2. Send 8-byte filetype block
3. Expect GOO → send ACK
4. Expect S/B → send SYN
5. Expect SYN → send S/B
6. Expect GOO → send ACK
7. Send data blocks with checksums
8. Wait for GOO/ACK or BAD/ACK after each block
9. Retry block on BAD/ACK
10. Send terminator block
11. Expect S/B → send SYN
12. Expect SYN → send S/B

## Troubleshooting

### Transfer Timeouts

If transfers are timing out:
- Increase timeout: `punter upload /sbbs/uploads -timeout 2000`
- Check connection quality
- Verify baud rate settings match on both ends

### Checksum Errors

Frequent checksum errors indicate:
- Noisy connection
- Incorrect terminal settings (check data bits, parity, stop bits)
- Incompatible Punter variant (some implementations differ slightly)

### Lost Sync

If "lost sync" errors occur:
- Restart transfer
- Check for echo settings in terminal (should be disabled)
- Verify flow control settings

### File Not Received

If upload completes but file isn't found:
- Check upload directory permissions
- Verify directory path in configuration
- Check log file for errors: `tail -f punter.log`

### Verbose Mode

Enable verbose mode to see detailed status:
```bash
punter upload /sbbs/uploads -verbose
```

Output goes to stderr, so it won't interfere with protocol on stdout.

### Log File

Check the log file for detailed protocol trace:
```bash
tail -f punter.log
```

The log shows:
- Handshake sequences
- Block numbers and sizes
- Checksum values
- Error messages
- Transfer statistics

## Testing

### Unit Tests

Run the test suite:
```bash
# Test all packages
TMPDIR=/tmp go test ./... -v

# Test specific package
TMPDIR=/tmp go test ./protocol -v
TMPDIR=/tmp go test ./c64 -v
```

### Manual Testing with Netcat

You can test basic functionality using netcat:

Terminal 1 (simulated BBS):
```bash
nc -l 1234 | ./punter upload /tmp/test
```

Terminal 2 (simulated C64):
```bash
cat testfile.prg | nc localhost 1234
```

## File Types

### Commodore File Types

- **PRG** (Program): Executable programs
- **SEQ** (Sequential): Text files, data files
- **USR** (User): User-defined format
- **REL** (Relative): Record-oriented files

### File Naming

- C64 filenames are converted from PETSCII to ASCII
- Maximum filename length: 16 characters
- File extension is added automatically based on type
- Conflicting filenames get .1, .2, etc. appended

## Performance

- Default block size: 128 bytes
- Typical transfer rate: 100-1000 bytes/second (depends on baud rate)
- At 2400 baud: ~240 bytes/second theoretical, ~150 bytes/second practical
- At 9600 baud: ~960 bytes/second theoretical, ~600 bytes/second practical

## License

This is free and unencumbered software released into the public domain.

## References

- Original Punter Protocol: [CGTerm punter.c](https://github.com/MagerValp/CGTerm/blob/master/punter.c)
- Commodore 64 Programming: https://www.c64-wiki.com/
- PETSCII Character Set: https://en.wikipedia.org/wiki/PETSCII
- Synchronet BBS: https://www.synchro.net/

## Author

Created for Synchronet BBS sysops who want to support vintage Commodore users.

## Support

For issues, questions, or contributions:
- Check the log file: `punter.log`
- Run with `-verbose` flag for detailed output
- Test with a Commodore emulator (VICE) before trying real hardware
- Verify Synchronet configuration is correct

---

**Happy retro-computing!** 🖥️💾
