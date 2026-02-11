package protocol

import "testing"

func TestSumChecksum(t *testing.T) {
	tests := []struct {
		name string
		data []byte
		want uint16
	}{
		{
			name: "empty",
			data: []byte{},
			want: 0,
		},
		{
			name: "single byte",
			data: []byte{0x42},
			want: 0x42,
		},
		{
			name: "multiple bytes",
			data: []byte{0x01, 0x02, 0x03, 0x04},
			want: 0x0A, // 1+2+3+4 = 10
		},
		{
			name: "overflow",
			data: []byte{0xFF, 0xFF},
			want: 0x01FE, // 255+255 = 510 = 0x01FE
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := SumChecksum(tt.data); got != tt.want {
				t.Errorf("SumChecksum() = 0x%04X, want 0x%04X", got, tt.want)
			}
		})
	}
}

func TestCLCChecksum(t *testing.T) {
	tests := []struct {
		name string
		data []byte
		want uint16
	}{
		{
			name: "empty",
			data: []byte{},
			want: 0,
		},
		{
			name: "single byte",
			data: []byte{0x42},
			want: 0x84, // 0x42 rotated left = 0x84
		},
		{
			name: "multiple bytes",
			data: []byte{0x01, 0x02},
			want: 0x0000, // (0^1)<<1 = 2, (2^2)<<1 = 0
		},
		{
			name: "rotation wrap",
			data: []byte{0x80, 0x00}, // Test high bit rotation
			want: 0x0200,             // 0x80->0x100->0x200 after two rotations
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := CLCChecksum(tt.data); got != tt.want {
				t.Errorf("CLCChecksum() = 0x%04X, want 0x%04X", got, tt.want)
			}
		})
	}
}

// TestChecksumConsistency verifies that checksums are deterministic
func TestChecksumConsistency(t *testing.T) {
	data := []byte("Hello, World!")

	sum1 := SumChecksum(data)
	sum2 := SumChecksum(data)
	if sum1 != sum2 {
		t.Errorf("SumChecksum not consistent: %d != %d", sum1, sum2)
	}

	clc1 := CLCChecksum(data)
	clc2 := CLCChecksum(data)
	if clc1 != clc2 {
		t.Errorf("CLCChecksum not consistent: %d != %d", clc1, clc2)
	}
}
