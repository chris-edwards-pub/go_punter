package protocol

// SumChecksum calculates a simple 16-bit sum checksum
// by adding all bytes in the data.
func SumChecksum(data []byte) uint16 {
	var sum uint16
	for _, b := range data {
		sum += uint16(b)
	}
	return sum
}

// CLCChecksum calculates a 16-bit CLC (cyclic rotate-left XOR) checksum.
// It XORs each byte with the accumulator and then rotates left by 1 bit.
func CLCChecksum(data []byte) uint16 {
	var clc uint16
	for _, b := range data {
		clc ^= uint16(b)
		// Rotate left: move high bit to low position
		clc = (clc << 1) | (clc >> 15)
	}
	return clc
}
