package c64

import (
	"bytes"
	"strings"
	"testing"
)

func TestFileTypeString(t *testing.T) {
	tests := []struct {
		ft   FileType
		want string
	}{
		{FileTypeSEQ, "SEQ"},
		{FileTypePRG, "PRG"},
		{FileTypeUSR, "USR"},
		{FileTypeREL, "REL"},
		{FileType(99), "UNKNOWN"},
	}

	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			if got := tt.ft.String(); got != tt.want {
				t.Errorf("FileType.String() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestFileTypeExtension(t *testing.T) {
	tests := []struct {
		ft   FileType
		want string
	}{
		{FileTypeSEQ, ".seq"},
		{FileTypePRG, ".prg"},
		{FileTypeUSR, ".usr"},
		{FileTypeREL, ".rel"},
	}

	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			if got := tt.ft.Extension(); got != tt.want {
				t.Errorf("FileType.Extension() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestParseFileTypeBlock(t *testing.T) {
	tests := []struct {
		name        string
		data        []byte
		wantType    FileType
		wantName    string
		wantErr     bool
		wantErrText string
	}{
		{
			name:     "PRG file",
			data:     []byte{0x02, 'G', 'A', 'M', 'E', ' ', ' ', ' '},
			wantType: FileTypePRG,
			wantName: "GAME",
			wantErr:  false,
		},
		{
			name:     "SEQ file",
			data:     []byte{0x01, 'D', 'A', 'T', 'A', ' ', ' ', ' '},
			wantType: FileTypeSEQ,
			wantName: "DATA",
			wantErr:  false,
		},
		{
			name:     "short name",
			data:     []byte{0x02, 'H', 'I', ' ', ' ', ' ', ' ', ' '},
			wantType: FileTypePRG,
			wantName: "HI",
			wantErr:  false,
		},
		{
			name:     "full name",
			data:     []byte{0x02, 'M', 'Y', 'P', 'R', 'O', 'G', 'M'},
			wantType: FileTypePRG,
			wantName: "MYPROGM",
			wantErr:  false,
		},
		{
			name:        "too short",
			data:        []byte{0x02, 'X'},
			wantErr:     true,
			wantErrText: "too short",
		},
		{
			name:        "invalid type",
			data:        []byte{0x99, 'X', ' ', ' ', ' ', ' ', ' ', ' '},
			wantErr:     true,
			wantErrText: "invalid file type",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseFileTypeBlock(tt.data)

			if (err != nil) != tt.wantErr {
				t.Errorf("ParseFileTypeBlock() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if tt.wantErr {
				if tt.wantErrText != "" && !contains(err.Error(), tt.wantErrText) {
					t.Errorf("error = %v, want substring %q", err, tt.wantErrText)
				}
				return
			}

			if got.Type != tt.wantType {
				t.Errorf("Type = %v, want %v", got.Type, tt.wantType)
			}

			if got.Filename != tt.wantName {
				t.Errorf("Filename = %q, want %q", got.Filename, tt.wantName)
			}
		})
	}
}

func TestEncodeFileTypeBlock(t *testing.T) {
	tests := []struct {
		name     string
		ftb      *FileTypeBlock
		wantData []byte
	}{
		{
			name: "PRG file",
			ftb: &FileTypeBlock{
				Type:     FileTypePRG,
				Filename: "GAME",
			},
			wantData: []byte{0x02, 'G', 'A', 'M', 'E', ' ', ' ', ' '},
		},
		{
			name: "short name",
			ftb: &FileTypeBlock{
				Type:     FileTypeSEQ,
				Filename: "X",
			},
			wantData: []byte{0x01, 'X', ' ', ' ', ' ', ' ', ' ', ' '},
		},
		{
			name: "long name truncated",
			ftb: &FileTypeBlock{
				Type:     FileTypePRG,
				Filename: "VERYLONGNAME",
			},
			wantData: []byte{0x02, 'V', 'E', 'R', 'Y', 'L', 'O', 'N'},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.ftb.EncodeFileTypeBlock()

			if !bytes.Equal(got, tt.wantData) {
				t.Errorf("EncodeFileTypeBlock() = %v, want %v", got, tt.wantData)
			}

			// Verify round-trip
			parsed, err := ParseFileTypeBlock(got)
			if err != nil {
				t.Errorf("round-trip parse error: %v", err)
			}
			if parsed.Type != tt.ftb.Type {
				t.Errorf("round-trip type = %v, want %v", parsed.Type, tt.ftb.Type)
			}
		})
	}
}

func TestFullFilename(t *testing.T) {
	tests := []struct {
		name string
		ftb  *FileTypeBlock
		want string
	}{
		{
			name: "name without extension",
			ftb: &FileTypeBlock{
				Type:     FileTypePRG,
				Filename: "GAME",
			},
			want: "GAME.prg",
		},
		{
			name: "name with correct extension",
			ftb: &FileTypeBlock{
				Type:     FileTypePRG,
				Filename: "GAME.prg",
			},
			want: "GAME.prg",
		},
		{
			name: "name with wrong extension",
			ftb: &FileTypeBlock{
				Type:     FileTypePRG,
				Filename: "GAME.seq",
			},
			want: "GAME.seq.prg",
		},
		{
			name: "empty name",
			ftb: &FileTypeBlock{
				Type:     FileTypeSEQ,
				Filename: "",
			},
			want: "unnamed.seq",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.ftb.FullFilename(); got != tt.want {
				t.Errorf("FullFilename() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestDetectFileType(t *testing.T) {
	tests := []struct {
		filename string
		want     FileType
	}{
		{"game.prg", FileTypePRG},
		{"data.seq", FileTypeSEQ},
		{"stuff.usr", FileTypeUSR},
		{"file.rel", FileTypeREL},
		{"GAME.PRG", FileTypePRG},
		{"unknown.txt", FileTypePRG}, // Default to PRG
		{"noext", FileTypePRG},       // Default to PRG
	}

	for _, tt := range tests {
		t.Run(tt.filename, func(t *testing.T) {
			if got := DetectFileType(tt.filename); got != tt.want {
				t.Errorf("DetectFileType(%q) = %v, want %v", tt.filename, got, tt.want)
			}
		})
	}
}

func TestNewFileTypeBlock(t *testing.T) {
	tests := []struct {
		filename string
		wantType FileType
		wantName string
	}{
		{
			filename: "game.prg",
			wantType: FileTypePRG,
			wantName: "game",
		},
		{
			filename: "data.seq",
			wantType: FileTypeSEQ,
			wantName: "data",
		},
		{
			filename: "verylongfilenamethatexceedslimit.prg",
			wantType: FileTypePRG,
			wantName: "verylongfilename", // Truncated to 16
		},
	}

	for _, tt := range tests {
		t.Run(tt.filename, func(t *testing.T) {
			got := NewFileTypeBlock(tt.filename)

			if got.Type != tt.wantType {
				t.Errorf("Type = %v, want %v", got.Type, tt.wantType)
			}

			if got.Filename != tt.wantName {
				t.Errorf("Filename = %q, want %q", got.Filename, tt.wantName)
			}
		})
	}
}

func TestPETSCIIConversion(t *testing.T) {
	tests := []struct {
		name   string
		ascii  string
		petscii []byte
	}{
		{
			name:   "uppercase letters",
			ascii:  "HELLO",
			petscii: []byte{'H', 'E', 'L', 'L', 'O'},
		},
		{
			name:   "lowercase converted to uppercase",
			ascii:  "hello",
			petscii: []byte{'H', 'E', 'L', 'L', 'O'},
		},
		{
			name:   "mixed case",
			ascii:  "Game",
			petscii: []byte{'G', 'A', 'M', 'E'},
		},
		{
			name:   "with spaces",
			ascii:  "MY GAME",
			petscii: []byte{'M', 'Y', ' ', 'G', 'A', 'M', 'E'},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Test ASCII to PETSCII
			gotPETSCII := asciiToPETSCII(tt.ascii)
			if !bytes.Equal(gotPETSCII, tt.petscii) {
				t.Errorf("asciiToPETSCII(%q) = %v, want %v", tt.ascii, gotPETSCII, tt.petscii)
			}

			// Test PETSCII to ASCII
			gotASCII := petsciiToASCII(tt.petscii)
			// Note: lowercase is converted to uppercase, so compare uppercase
			if gotASCII != strings.ToUpper(tt.ascii) {
				t.Errorf("petsciiToASCII(%v) = %q, want %q", tt.petscii, gotASCII, strings.ToUpper(tt.ascii))
			}
		})
	}
}

// Helper function
func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(substr) == 0 ||
		(len(s) > 0 && len(substr) > 0 && findSubstring(s, substr)))
}

func findSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
