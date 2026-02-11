package main

import (
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/yourusername/punter/io"
	"github.com/yourusername/punter/protocol"
)

const version = "1.0.0"

func main() {
	// Define flags
	var (
		timeout    = flag.Int("timeout", 1000, "byte timeout in milliseconds")
		retries    = flag.Int("retries", 10, "maximum retry attempts")
		verbose    = flag.Bool("verbose", false, "enable verbose output")
		logFile    = flag.String("log", "punter.log", "log file path")
		showHelp   = flag.Bool("help", false, "show help message")
		showVer    = flag.Bool("version", false, "show version")
	)

	flag.Usage = usage
	flag.Parse()

	if *showHelp {
		usage()
		os.Exit(0)
	}

	if *showVer {
		fmt.Printf("punter version %s\n", version)
		os.Exit(0)
	}

	// Parse arguments
	args := flag.Args()
	if len(args) < 2 {
		fmt.Fprintf(os.Stderr, "Error: missing required arguments\n\n")
		usage()
		os.Exit(1)
	}

	mode := args[0]
	filepath := args[1]

	// Validate mode
	if mode != "upload" && mode != "download" {
		fmt.Fprintf(os.Stderr, "Error: invalid mode %q (must be 'upload' or 'download')\n", mode)
		os.Exit(1)
	}

	// Open log file
	log, err := os.OpenFile(*logFile, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Warning: failed to open log file: %v\n", err)
		log = nil
	}
	defer func() {
		if log != nil {
			log.Close()
		}
	}()

	// Create terminal interface
	term, err := io.NewTerminal(os.Stdin, os.Stdout, time.Duration(*timeout)*time.Millisecond)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: failed to create terminal: %v\n", err)
		os.Exit(1)
	}
	defer term.Close()

	// Configure terminal
	term.SetVerbose(*verbose, os.Stderr)
	if log != nil {
		term.SetLogFile(log)
	}

	// Enable raw mode
	if err := term.EnableRawMode(); err != nil {
		fmt.Fprintf(os.Stderr, "Warning: failed to enable raw mode: %v\n", err)
		// Continue anyway - might not be a TTY
	}

	// Create protocol handler
	punterConfig := &protocol.PunterConfig{
		Handshake: &protocol.HandshakeConfig{
			Timeout:    time.Duration(*timeout) * time.Millisecond,
			MaxRetries: *retries,
		},
		Verbose: *verbose,
		LogFile: log,
	}
	punter := protocol.NewPunter(term, punterConfig)

	// Execute transfer
	var transferErr error
	if mode == "upload" {
		// filepath is the destination directory
		term.SetVerbose(true, os.Stderr) // Always show result for upload
		savedPath, err := punter.ReceiveFile(filepath)
		if err != nil {
			transferErr = err
		} else {
			if *verbose {
				fmt.Fprintf(os.Stderr, "Transfer complete: %s\n", savedPath)
			}
		}
	} else { // download
		// filepath is the source file
		if err := punter.SendFile(filepath); err != nil {
			transferErr = err
		} else {
			if *verbose {
				fmt.Fprintf(os.Stderr, "Transfer complete\n")
			}
		}
	}

	if transferErr != nil {
		fmt.Fprintf(os.Stderr, "Transfer failed: %v\n", transferErr)
		os.Exit(1)
	}
}

func usage() {
	fmt.Fprintf(os.Stderr, `punter - Commodore Punter Protocol File Transfer

Usage:
  punter <mode> <filepath> [options]

Modes:
  upload      Receive file from C64/128 to specified directory
  download    Send file to C64/128 from specified path

Arguments:
  filepath    For upload: destination directory
              For download: source file path

Options:
  -timeout <ms>     Byte timeout in milliseconds (default: 1000)
  -retries <n>      Maximum retry attempts (default: 10)
  -verbose          Display status messages during transfer
  -log <file>       Log file path (default: punter.log)
  -help             Show this help message
  -version          Show version information

Examples:
  # Upload (receive from C64)
  punter upload /sbbs/uploads

  # Download (send to C64)
  punter download /sbbs/files/game.prg

  # Verbose mode with custom timeout
  punter upload /sbbs/uploads -verbose -timeout 2000

For Synchronet BBS integration:
  1. Run 'scfg' from Synchronet directory
  2. Navigate to: File Options → Transfer Protocols
  3. Add protocol:
     - Name: Punter Upload
     - Command: /path/to/punter upload /sbbs/uploads
     - Type: Upload
  4. Add protocol:
     - Name: Punter Download
     - Command: /path/to/punter download %%f
     - Type: Download

`)
}
