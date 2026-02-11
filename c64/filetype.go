package c64

import (
	"fmt"
	"path/filepath"
	"strings"
)

// FileType represents C64 file types
type FileType byte

const (
	FileTypeSEQ FileType = 1 // Sequential file
	FileTypePRG FileType = 2 // Program file
	FileTypeUSR FileType = 3 // User file
	FileTypeREL FileType = 4 // Relative file
)

// String returns the file type as a string
func (ft FileType) String() string {
	switch ft {
	case FileTypeSEQ:
		return "SEQ"
	case FileTypePRG:
		return "PRG"
	case FileTypeUSR:
		return "USR"
	case FileTypeREL:
		return "REL"
	default:
		return "UNKNOWN"
	}
}

// Extension returns the file extension for this file type
func (ft FileType) Extension() string {
	return "." + strings.ToLower(ft.String())
}

// FileTypeBlock represents the 8-byte C64 filetype block
// Format:
//   Byte 0: File type (1=SEQ, 2=PRG, 3=USR, 4=REL)
//   Bytes 1-7: Filename (up to 7 chars, PETSCII, space-padded)
// Note: Some implementations use up to 16 bytes for filename,
// but the standard Punter protocol uses 8 bytes total (1 type + 7 name)
type FileTypeBlock struct {
	Type     FileType
	Filename string // ASCII converted from PETSCII
}

// ParseFileTypeBlock parses an 8-byte filetype block
func ParseFileTypeBlock(data []byte) (*FileTypeBlock, error) {
	if len(data) < 8 {
		return nil, fmt.Errorf("filetype block too short: %d bytes", len(data))
	}

	fileType := FileType(data[0])
	if fileType < FileTypeSEQ || fileType > FileTypeREL {
		return nil, fmt.Errorf("invalid file type: %d", fileType)
	}

	// Extract filename (bytes 1-7) and convert from PETSCII to ASCII
	filenameBytes := data[1:8]
	filename := petsciiToASCII(filenameBytes)

	// Trim trailing spaces
	filename = strings.TrimRight(filename, " ")

	return &FileTypeBlock{
		Type:     fileType,
		Filename: filename,
	}, nil
}

// EncodeFileTypeBlock creates an 8-byte filetype block
func (ftb *FileTypeBlock) EncodeFileTypeBlock() []byte {
	block := make([]byte, 8)
	block[0] = byte(ftb.Type)

	// Convert filename to PETSCII and pad/truncate to 7 bytes
	filenameBytes := asciiToPETSCII(ftb.Filename)
	if len(filenameBytes) > 7 {
		filenameBytes = filenameBytes[:7]
	}
	copy(block[1:], filenameBytes)

	// Pad with spaces if needed
	for i := len(filenameBytes) + 1; i < 8; i++ {
		block[i] = 0x20 // Space in PETSCII
	}

	return block
}

// FullFilename returns the filename with appropriate extension
func (ftb *FileTypeBlock) FullFilename() string {
	if ftb.Filename == "" {
		return "unnamed" + ftb.Type.Extension()
	}
	// Check if filename already has correct extension
	ext := filepath.Ext(ftb.Filename)
	if strings.EqualFold(ext, ftb.Type.Extension()) {
		return ftb.Filename
	}
	return ftb.Filename + ftb.Type.Extension()
}

// DetectFileType attempts to detect file type from filename extension
func DetectFileType(filename string) FileType {
	ext := strings.ToLower(filepath.Ext(filename))
	switch ext {
	case ".seq":
		return FileTypeSEQ
	case ".prg":
		return FileTypePRG
	case ".usr":
		return FileTypeUSR
	case ".rel":
		return FileTypeREL
	default:
		return FileTypePRG // Default to PRG
	}
}

// NewFileTypeBlock creates a filetype block from filename
func NewFileTypeBlock(filename string) *FileTypeBlock {
	fileType := DetectFileType(filename)

	// Extract base name without extension
	baseName := strings.TrimSuffix(filename, filepath.Ext(filename))
	if len(baseName) > 16 {
		baseName = baseName[:16] // Truncate to 16 chars max
	}

	return &FileTypeBlock{
		Type:     fileType,
		Filename: baseName,
	}
}

// petsciiToASCII converts PETSCII bytes to ASCII string
// PETSCII (PET Standard Code of Information Interchange) is the character set
// used by Commodore computers. It's mostly compatible with ASCII for printable
// characters (0x20-0x5F), but differs in other ranges.
func petsciiToASCII(petscii []byte) string {
	ascii := make([]byte, len(petscii))
	for i, b := range petscii {
		// Basic conversion - printable ASCII range is mostly compatible
		if b >= 0x20 && b <= 0x5F {
			ascii[i] = b
		} else if b >= 0xC0 && b <= 0xDF {
			// PETSCII uppercase letters (0xC1-0xDA map to ASCII 0x41-0x5A)
			ascii[i] = b - 0x80
		} else if b >= 0x41 && b <= 0x5A {
			// PETSCII lowercase letters (displayed as uppercase)
			ascii[i] = b
		} else if b == 0x00 {
			// Null terminator
			break
		} else {
			// Unprintable or unknown - use underscore
			ascii[i] = '_'
		}
	}
	return string(ascii)
}

// asciiToPETSCII converts ASCII string to PETSCII bytes
func asciiToPETSCII(ascii string) []byte {
	petscii := make([]byte, len(ascii))
	for i := 0; i < len(ascii); i++ {
		b := ascii[i]
		// Basic conversion - printable ASCII range is mostly compatible
		if b >= 0x20 && b <= 0x5F {
			petscii[i] = b
		} else if b >= 0x61 && b <= 0x7A {
			// ASCII lowercase to PETSCII lowercase (shown as uppercase on C64)
			petscii[i] = b - 0x20 // Convert to uppercase
		} else {
			// Unsupported character - use space
			petscii[i] = 0x20
		}
	}
	return petscii
}
