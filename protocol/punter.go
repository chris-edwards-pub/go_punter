package protocol

import (
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/yourusername/punter/c64"
)

// PunterConfig contains configuration for Punter protocol operations
type PunterConfig struct {
	Handshake *HandshakeConfig
	Verbose   bool
	LogFile   io.Writer
}

// DefaultPunterConfig returns default configuration
func DefaultPunterConfig() *PunterConfig {
	return &PunterConfig{
		Handshake: DefaultHandshakeConfig(),
		Verbose:   false,
	}
}

// Punter implements the Punter file transfer protocol
type Punter struct {
	rw        io.ReadWriter
	hs        *Handshaker
	config    *PunterConfig
	blockSize int // Default block size (can vary per block)
}

// NewPunter creates a new Punter protocol handler
func NewPunter(rw io.ReadWriter, config *PunterConfig) *Punter {
	if config == nil {
		config = DefaultPunterConfig()
	}

	return &Punter{
		rw:        rw,
		hs:        NewHandshaker(rw, config.Handshake),
		config:    config,
		blockSize: 128, // Default block size
	}
}

// log writes to the log file if configured
func (p *Punter) log(format string, args ...interface{}) {
	if p.config.LogFile != nil {
		fmt.Fprintf(p.config.LogFile, format+"\n", args...)
	}
}

// ReceiveFile implements the upload (receive) flow
// Receives a file from the remote C64 and saves it to the specified directory
func (p *Punter) ReceiveFile(destDir string) (string, error) {
	p.log("=== Starting Punter RECEIVE ===")

	// 1. GOO→ACK (countdown 5)
	p.log("Step 1: GOO→ACK (countdown 5)")
	if err := p.hs.GoodAck(); err != nil {
		return "", fmt.Errorf("handshake 1: %w", err)
	}

	// 2. Receive 8-byte filetype block
	p.log("Step 2: Receive filetype block")
	filetypeData := make([]byte, 8)
	if _, err := io.ReadFull(p.rw, filetypeData); err != nil {
		return "", fmt.Errorf("receive filetype block: %w", err)
	}

	ftb, err := c64.ParseFileTypeBlock(filetypeData)
	if err != nil {
		return "", fmt.Errorf("parse filetype block: %w", err)
	}
	p.log("Filetype: %s, Filename: %q", ftb.Type, ftb.Filename)

	// 3. GOO→ACK (countdown 4)
	p.log("Step 3: GOO→ACK (countdown 4)")
	if err := p.hs.GoodAck(); err != nil {
		return "", fmt.Errorf("handshake 3: %w", err)
	}

	// 4. S/B→SYN (countdown 3)
	p.log("Step 4: S/B→SYN (countdown 3)")
	if err := p.hs.StartSync(); err != nil {
		return "", fmt.Errorf("handshake 4: %w", err)
	}

	// 5. SYN→S/B (countdown 2)
	p.log("Step 5: SYN→S/B (countdown 2)")
	if err := p.hs.SyncStart(); err != nil {
		return "", fmt.Errorf("handshake 5: %w", err)
	}

	// 6. GOO→ACK (countdown 1)
	p.log("Step 6: GOO→ACK (countdown 1)")
	if err := p.hs.GoodAck(); err != nil {
		return "", fmt.Errorf("handshake 6: %w", err)
	}

	// 7. Receive 7-byte start block (not well documented, skipping for now)
	// Some implementations may not send this, so we'll go straight to data blocks

	// 8. Receive data blocks
	p.log("Step 8: Receiving data blocks...")
	fileData := []byte{}
	blockNum := 0

	for {
		// Read block (minimum 7 bytes header)
		// We need to read the header first to know the data size
		headerBuf := make([]byte, 7)
		if _, err := io.ReadFull(p.rw, headerBuf); err != nil {
			return "", fmt.Errorf("receive block %d header: %w", blockNum, err)
		}

		// For simplicity, assume fixed block size of 128 bytes data
		// (Real implementation might need to handle variable sizes)
		dataBuf := make([]byte, p.blockSize)
		n, err := io.ReadFull(p.rw, dataBuf)
		if err != nil && err != io.ErrUnexpectedEOF {
			// If we get unexpected EOF, it might be the last block
			if err != io.ErrUnexpectedEOF {
				return "", fmt.Errorf("receive block %d data: %w", blockNum, err)
			}
		}
		dataBuf = dataBuf[:n]

		// Combine header and data for packet decode
		fullPacket := append(headerBuf, dataBuf...)

		// Decode packet
		packet, err := DecodePacket(fullPacket)
		if err != nil {
			p.log("Block %d: checksum error, sending BAD", blockNum)
			// Send BAD→ACK to request retransmit
			if retryErr := p.hs.BadAck(); retryErr != nil {
				return "", fmt.Errorf("send BAD for block %d: %w", blockNum, retryErr)
			}
			continue // Retry reading this block
		}

		p.log("Block %d: received %d bytes", packet.BlockNum, len(packet.Data))

		// Check for terminator
		if packet.IsTerminator() {
			p.log("Terminator block received, transfer complete")
			break
		}

		// Append data
		fileData = append(fileData, packet.Data...)

		// Send GOO→ACK
		if err := p.hs.GoodAck(); err != nil {
			return "", fmt.Errorf("send GOO for block %d: %w", blockNum, err)
		}

		blockNum++
	}

	// 9. S/B→SYN
	p.log("Step 9: S/B→SYN")
	if err := p.hs.StartSync(); err != nil {
		return "", fmt.Errorf("final handshake 9: %w", err)
	}

	// 10. SYN→S/B
	p.log("Step 10: SYN→S/B")
	if err := p.hs.SyncStart(); err != nil {
		return "", fmt.Errorf("final handshake 10: %w", err)
	}

	// Save file
	filename := ftb.FullFilename()
	destPath := filepath.Join(destDir, filename)

	// Handle filename conflicts
	destPath = resolveFilenameConflict(destPath)

	if err := os.WriteFile(destPath, fileData, 0644); err != nil {
		return "", fmt.Errorf("save file: %w", err)
	}

	p.log("=== Transfer complete: %d bytes saved to %s ===", len(fileData), destPath)
	return destPath, nil
}

// SendFile implements the download (send) flow
// Sends a file to the remote C64
func (p *Punter) SendFile(srcPath string) error {
	p.log("=== Starting Punter SEND ===")

	// Read file
	fileData, err := os.ReadFile(srcPath)
	if err != nil {
		return fmt.Errorf("read file: %w", err)
	}
	p.log("File size: %d bytes", len(fileData))

	// Create filetype block
	filename := filepath.Base(srcPath)
	ftb := c64.NewFileTypeBlock(filename)
	p.log("Filetype: %s, Filename: %q", ftb.Type, ftb.Filename)

	// 1. Expect GOO→send ACK (countdown 5)
	p.log("Step 1: Expect GOO, send ACK (countdown 5)")
	if err := p.hs.ExpectGoodAck(); err != nil {
		return fmt.Errorf("handshake 1: %w", err)
	}

	// 2. Send 8-byte filetype block
	p.log("Step 2: Send filetype block")
	filetypeData := ftb.EncodeFileTypeBlock()
	if _, err := p.rw.Write(filetypeData); err != nil {
		return fmt.Errorf("send filetype block: %w", err)
	}

	// 3. Expect GOO→send ACK (countdown 4)
	p.log("Step 3: Expect GOO, send ACK (countdown 4)")
	if err := p.hs.ExpectGoodAck(); err != nil {
		return fmt.Errorf("handshake 3: %w", err)
	}

	// 4. Expect S/B→send SYN (countdown 3)
	p.log("Step 4: Expect S/B, send SYN (countdown 3)")
	if err := p.hs.ExpectStartSync(); err != nil {
		return fmt.Errorf("handshake 4: %w", err)
	}

	// 5. Expect SYN→send S/B (countdown 2)
	p.log("Step 5: Expect SYN, send S/B (countdown 2)")
	if err := p.hs.ExpectSyncStart(); err != nil {
		return fmt.Errorf("handshake 5: %w", err)
	}

	// 6. Expect GOO→send ACK (countdown 1)
	p.log("Step 6: Expect GOO, send ACK (countdown 1)")
	if err := p.hs.ExpectGoodAck(); err != nil {
		return fmt.Errorf("handshake 6: %w", err)
	}

	// 7. Send 7-byte start block (skipping for now)

	// 8. Send data blocks
	p.log("Step 8: Sending data blocks...")
	blockNum := uint16(0)
	offset := 0

	for offset < len(fileData) {
		// Determine block size (last block may be smaller)
		end := offset + p.blockSize
		if end > len(fileData) {
			end = len(fileData)
		}
		blockData := fileData[offset:end]

		// Create and encode packet
		packet := &Packet{
			BlockNum: blockNum,
			Data:     blockData,
		}
		encoded := EncodePacket(packet)

		// Send packet
		if _, err := p.rw.Write(encoded); err != nil {
			return fmt.Errorf("send block %d: %w", blockNum, err)
		}

		p.log("Block %d: sent %d bytes", blockNum, len(blockData))

		// Wait for GOO/ACK or BAD/ACK
		response, err := p.hs.ReceiveString(6) // "GOOACK" or "BADACK"
		if err != nil {
			return fmt.Errorf("receive response for block %d: %w", blockNum, err)
		}

		if response == "BADACK" {
			p.log("Block %d: BAD received, retrying", blockNum)
			continue // Resend same block
		}

		if response != "GOOACK" {
			return fmt.Errorf("unexpected response for block %d: %q", blockNum, response)
		}

		// Move to next block
		offset = end
		blockNum++
	}

	// Send terminator block
	p.log("Sending terminator block...")
	termPacket := &Packet{
		BlockNum: 0xff00,
		Data:     []byte{},
	}
	termEncoded := EncodePacket(termPacket)
	if _, err := p.rw.Write(termEncoded); err != nil {
		return fmt.Errorf("send terminator: %w", err)
	}

	// 9. Expect S/B→send SYN
	p.log("Step 9: Expect S/B, send SYN")
	if err := p.hs.ExpectStartSync(); err != nil {
		return fmt.Errorf("final handshake 9: %w", err)
	}

	// 10. Expect SYN→send S/B
	p.log("Step 10: Expect SYN, send S/B")
	if err := p.hs.ExpectSyncStart(); err != nil {
		return fmt.Errorf("final handshake 10: %w", err)
	}

	p.log("=== Transfer complete: %d bytes sent ===", len(fileData))
	return nil
}

// resolveFilenameConflict appends .1, .2, etc. if file exists
func resolveFilenameConflict(path string) string {
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return path // No conflict
	}

	ext := filepath.Ext(path)
	base := path[:len(path)-len(ext)]

	for i := 1; i < 1000; i++ {
		newPath := fmt.Sprintf("%s.%d%s", base, i, ext)
		if _, err := os.Stat(newPath); os.IsNotExist(err) {
			return newPath
		}
	}

	return path // Give up after 999 attempts
}
