package io

import (
	"fmt"
	"io"
	"os"
	"time"

	"golang.org/x/sys/unix"
)

// Terminal represents a raw-mode terminal interface for binary I/O
type Terminal struct {
	input       *os.File
	output      *os.File
	timeout     time.Duration
	oldState    *unix.Termios
	rawMode     bool
	verbose     bool
	verboseOut  io.Writer
	logFile     io.Writer
}

// NewTerminal creates a new terminal interface
func NewTerminal(input, output *os.File, timeout time.Duration) (*Terminal, error) {
	return &Terminal{
		input:   input,
		output:  output,
		timeout: timeout,
		rawMode: false,
	}, nil
}

// SetVerbose enables verbose output to stderr
func (t *Terminal) SetVerbose(verbose bool, out io.Writer) {
	t.verbose = verbose
	t.verboseOut = out
}

// SetLogFile sets a log file for protocol tracing
func (t *Terminal) SetLogFile(log io.Writer) {
	t.logFile = log
}

// log writes to the log file if configured
func (t *Terminal) log(format string, args ...interface{}) {
	if t.logFile != nil {
		fmt.Fprintf(t.logFile, format+"\n", args...)
	}
}

// status writes status messages if verbose mode is enabled
func (t *Terminal) status(format string, args ...interface{}) {
	if t.verbose && t.verboseOut != nil {
		fmt.Fprintf(t.verboseOut, format+"\n", args...)
	}
}

// EnableRawMode puts the terminal into raw mode (no buffering, no echo)
func (t *Terminal) EnableRawMode() error {
	if t.rawMode {
		return nil // Already in raw mode
	}

	// Check if input is a terminal
	if !isTerminal(t.input) {
		t.log("Input is not a terminal, skipping raw mode")
		return nil // Not a terminal, nothing to do
	}

	// Get current terminal state
	oldState, err := unix.IoctlGetTermios(int(t.input.Fd()), ioctlGetTermios)
	if err != nil {
		return fmt.Errorf("get terminal state: %w", err)
	}
	t.oldState = oldState

	// Create new state for raw mode
	newState := *oldState

	// Disable canonical mode, echo, signals
	newState.Lflag &^= unix.ICANON | unix.ECHO | unix.ISIG | unix.IEXTEN
	// Disable input processing
	newState.Iflag &^= unix.BRKINT | unix.ICRNL | unix.INPCK | unix.ISTRIP | unix.IXON
	// Disable output processing
	newState.Oflag &^= unix.OPOST
	// Set character size to 8 bits
	newState.Cflag &^= unix.CSIZE | unix.PARENB
	newState.Cflag |= unix.CS8

	// Set read timeout (VMIN=0, VTIME=timeout in deciseconds)
	newState.Cc[unix.VMIN] = 0
	newState.Cc[unix.VTIME] = 0 // We'll handle timeouts ourselves

	// Apply new state
	if err := unix.IoctlSetTermios(int(t.input.Fd()), ioctlSetTermios, &newState); err != nil {
		return fmt.Errorf("set terminal state: %w", err)
	}

	t.rawMode = true
	t.log("Raw mode enabled")
	return nil
}

// DisableRawMode restores the terminal to its original state
func (t *Terminal) DisableRawMode() error {
	if !t.rawMode || t.oldState == nil {
		return nil
	}

	if !isTerminal(t.input) {
		return nil // Not a terminal
	}

	if err := unix.IoctlSetTermios(int(t.input.Fd()), ioctlSetTermios, t.oldState); err != nil {
		return fmt.Errorf("restore terminal state: %w", err)
	}

	t.rawMode = false
	t.log("Raw mode disabled")
	return nil
}

// Read reads data from the terminal with timeout
func (t *Terminal) Read(p []byte) (n int, err error) {
	if t.timeout == 0 {
		// No timeout, use normal read
		return t.input.Read(p)
	}

	// Set read deadline
	deadline := time.Now().Add(t.timeout)
	if err := t.input.SetReadDeadline(deadline); err != nil {
		// If setting deadline fails, try without timeout
		t.log("Warning: failed to set read deadline: %v", err)
		return t.input.Read(p)
	}

	n, err = t.input.Read(p)
	if err != nil {
		if os.IsTimeout(err) {
			t.log("Read timeout after %v", t.timeout)
		}
	}
	return n, err
}

// Write writes data to the terminal
func (t *Terminal) Write(p []byte) (n int, err error) {
	return t.output.Write(p)
}

// Close cleans up the terminal
func (t *Terminal) Close() error {
	return t.DisableRawMode()
}

// isTerminal checks if a file descriptor is a terminal
func isTerminal(f *os.File) bool {
	_, err := unix.IoctlGetTermios(int(f.Fd()), ioctlGetTermios)
	return err == nil
}

// ReadByte reads a single byte with timeout
func (t *Terminal) ReadByte() (byte, error) {
	buf := make([]byte, 1)
	n, err := t.Read(buf)
	if err != nil {
		return 0, err
	}
	if n == 0 {
		return 0, io.EOF
	}
	return buf[0], nil
}

// ReadFull reads exactly len(p) bytes
func (t *Terminal) ReadFull(p []byte) (n int, err error) {
	return io.ReadFull(t, p)
}
