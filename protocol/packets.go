package protocol

import (
	"encoding/binary"
	"fmt"
)

// Packet represents a Punter protocol data packet
type Packet struct {
	BlockNum uint16 // Block number (offset 5-6 in wire format)
	Data     []byte // Payload data (starts at offset 7)
}

// EncodePacket creates a wire-format packet with checksums
// Wire format:
//   Bytes 0-1: Sum checksum (little-endian)
//   Bytes 2-3: CLC checksum (little-endian)
//   Byte 4: Reserved/padding
//   Bytes 5-6: Block number (little-endian)
//   Bytes 7+: Data payload
func EncodePacket(p *Packet) []byte {
	// Build the checksummed portion: block number + data
	dataToChecksum := make([]byte, 2+len(p.Data))
	binary.LittleEndian.PutUint16(dataToChecksum[0:2], p.BlockNum)
	copy(dataToChecksum[2:], p.Data)

	// Calculate checksums
	sumCksum := SumChecksum(dataToChecksum)
	clcCksum := CLCChecksum(dataToChecksum)

	// Build complete packet
	packet := make([]byte, 7+len(p.Data))
	binary.LittleEndian.PutUint16(packet[0:2], sumCksum)
	binary.LittleEndian.PutUint16(packet[2:4], clcCksum)
	packet[4] = 0 // Reserved byte
	binary.LittleEndian.PutUint16(packet[5:7], p.BlockNum)
	copy(packet[7:], p.Data)

	return packet
}

// DecodePacket parses a wire-format packet and verifies checksums
// Returns the packet and an error if checksums don't match
func DecodePacket(data []byte) (*Packet, error) {
	if len(data) < 7 {
		return nil, fmt.Errorf("packet too short: %d bytes", len(data))
	}

	// Extract checksums from packet
	receivedSum := binary.LittleEndian.Uint16(data[0:2])
	receivedCLC := binary.LittleEndian.Uint16(data[2:4])

	// Extract block number and data
	blockNum := binary.LittleEndian.Uint16(data[5:7])
	payload := data[7:]

	// Recalculate checksums on block number + data
	dataToChecksum := make([]byte, 2+len(payload))
	binary.LittleEndian.PutUint16(dataToChecksum[0:2], blockNum)
	copy(dataToChecksum[2:], payload)

	calculatedSum := SumChecksum(dataToChecksum)
	calculatedCLC := CLCChecksum(dataToChecksum)

	// Verify checksums
	if receivedSum != calculatedSum {
		return nil, fmt.Errorf("sum checksum mismatch: got 0x%04X, expected 0x%04X",
			receivedSum, calculatedSum)
	}
	if receivedCLC != calculatedCLC {
		return nil, fmt.Errorf("CLC checksum mismatch: got 0x%04X, expected 0x%04X",
			receivedCLC, calculatedCLC)
	}

	return &Packet{
		BlockNum: blockNum,
		Data:     payload,
	}, nil
}

// IsTerminator returns true if this is a terminator block (block# >= 0xff00)
func (p *Packet) IsTerminator() bool {
	return p.BlockNum >= 0xff00
}
