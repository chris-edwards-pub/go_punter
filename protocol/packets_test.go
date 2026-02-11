package protocol

import (
	"bytes"
	"testing"
)

func TestEncodeDecodePacket(t *testing.T) {
	tests := []struct {
		name     string
		packet   *Packet
		wantLen  int
		wantTerm bool
	}{
		{
			name: "small data packet",
			packet: &Packet{
				BlockNum: 0x0001,
				Data:     []byte("Hello"),
			},
			wantLen:  12, // 7 header + 5 data
			wantTerm: false,
		},
		{
			name: "empty data packet",
			packet: &Packet{
				BlockNum: 0x0042,
				Data:     []byte{},
			},
			wantLen:  7, // 7 header + 0 data
			wantTerm: false,
		},
		{
			name: "terminator packet",
			packet: &Packet{
				BlockNum: 0xff00,
				Data:     []byte{},
			},
			wantLen:  7,
			wantTerm: true,
		},
		{
			name: "large block number",
			packet: &Packet{
				BlockNum: 0xfffe,
				Data:     []byte{0xDE, 0xAD, 0xBE, 0xEF},
			},
			wantLen:  11,
			wantTerm: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Encode
			encoded := EncodePacket(tt.packet)
			if len(encoded) != tt.wantLen {
				t.Errorf("encoded length = %d, want %d", len(encoded), tt.wantLen)
			}

			// Decode
			decoded, err := DecodePacket(encoded)
			if err != nil {
				t.Fatalf("DecodePacket() error = %v", err)
			}

			// Verify block number
			if decoded.BlockNum != tt.packet.BlockNum {
				t.Errorf("block number = 0x%04X, want 0x%04X", decoded.BlockNum, tt.packet.BlockNum)
			}

			// Verify data
			if !bytes.Equal(decoded.Data, tt.packet.Data) {
				t.Errorf("data = %v, want %v", decoded.Data, tt.packet.Data)
			}

			// Verify terminator flag
			if decoded.IsTerminator() != tt.wantTerm {
				t.Errorf("IsTerminator() = %v, want %v", decoded.IsTerminator(), tt.wantTerm)
			}
		})
	}
}

func TestDecodePacketErrors(t *testing.T) {
	tests := []struct {
		name    string
		data    []byte
		wantErr string
	}{
		{
			name:    "too short",
			data:    []byte{0x01, 0x02, 0x03},
			wantErr: "packet too short",
		},
		{
			name: "bad sum checksum",
			data: []byte{
				0xFF, 0xFF, // Wrong sum checksum
				0x00, 0x00, // CLC checksum (will be recalculated)
				0x00,       // Reserved
				0x01, 0x00, // Block 1
				0x42,       // Data
			},
			wantErr: "sum checksum mismatch",
		},
		{
			name: "bad CLC checksum",
			data: []byte{
				0x43, 0x00, // Sum checksum (correct)
				0xFF, 0xFF, // Wrong CLC checksum
				0x00,       // Reserved
				0x01, 0x00, // Block 1
				0x42,       // Data
			},
			wantErr: "CLC checksum mismatch",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := DecodePacket(tt.data)
			if err == nil {
				t.Fatal("DecodePacket() expected error, got nil")
			}
			if tt.wantErr != "" && !contains(err.Error(), tt.wantErr) {
				t.Errorf("error = %v, want substring %q", err, tt.wantErr)
			}
		})
	}
}

func TestPacketRoundTrip(t *testing.T) {
	// Test various data sizes
	sizes := []int{0, 1, 10, 100, 256, 1024}

	for _, size := range sizes {
		data := make([]byte, size)
		for i := range data {
			data[i] = byte(i & 0xFF)
		}

		original := &Packet{
			BlockNum: uint16(size),
			Data:     data,
		}

		encoded := EncodePacket(original)
		decoded, err := DecodePacket(encoded)
		if err != nil {
			t.Fatalf("size %d: DecodePacket() error = %v", size, err)
		}

		if decoded.BlockNum != original.BlockNum {
			t.Errorf("size %d: block number = %d, want %d", size, decoded.BlockNum, original.BlockNum)
		}

		if !bytes.Equal(decoded.Data, original.Data) {
			t.Errorf("size %d: data mismatch (len %d vs %d)", size, len(decoded.Data), len(original.Data))
		}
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
