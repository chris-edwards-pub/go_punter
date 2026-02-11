package protocol

import (
	"fmt"
	"io"
	"time"
)

// Handshake sequences
const (
	HandshakeGOO = "GOO"
	HandshakeACK = "ACK"
	HandshakeBAD = "BAD"
	HandshakeSB  = "S/B"
	HandshakeSYN = "SYN"
)

// HandshakeConfig contains configuration for handshake operations
type HandshakeConfig struct {
	Timeout    time.Duration // Timeout for reading bytes
	MaxRetries int           // Maximum retry attempts
}

// DefaultHandshakeConfig returns default handshake configuration
func DefaultHandshakeConfig() *HandshakeConfig {
	return &HandshakeConfig{
		Timeout:    1000 * time.Millisecond,
		MaxRetries: 10,
	}
}

// Handshaker manages handshake operations over an I/O stream
type Handshaker struct {
	rw     io.ReadWriter
	config *HandshakeConfig
}

// NewHandshaker creates a new handshaker
func NewHandshaker(rw io.ReadWriter, config *HandshakeConfig) *Handshaker {
	if config == nil {
		config = DefaultHandshakeConfig()
	}
	return &Handshaker{
		rw:     rw,
		config: config,
	}
}

// SendString sends a string (typically a 3-character handshake)
func (h *Handshaker) SendString(s string) error {
	_, err := h.rw.Write([]byte(s))
	return err
}

// ReceiveString reads exactly n bytes and returns as string
func (h *Handshaker) ReceiveString(n int) (string, error) {
	buf := make([]byte, n)
	_, err := io.ReadFull(h.rw, buf)
	if err != nil {
		return "", err
	}
	return string(buf), nil
}

// Exchange sends a string and expects a specific response
// Returns error if response doesn't match expected
func (h *Handshaker) Exchange(send, expect string) error {
	for retry := 0; retry < h.config.MaxRetries; retry++ {
		// Send
		if err := h.SendString(send); err != nil {
			return fmt.Errorf("send %q: %w", send, err)
		}

		// Receive
		received, err := h.ReceiveString(len(expect))
		if err != nil {
			if retry < h.config.MaxRetries-1 {
				continue // Retry
			}
			return fmt.Errorf("receive after %q: %w", send, err)
		}

		// Check for lost sync patterns
		if isLostSync(received) {
			return fmt.Errorf("lost sync: received %q", received)
		}

		// Verify response
		if received == expect {
			return nil
		}

		// Wrong response, retry
		if retry < h.config.MaxRetries-1 {
			continue
		}

		return fmt.Errorf("exchange %q→%q: got %q", send, expect, received)
	}

	return fmt.Errorf("exchange %q→%q: max retries exceeded", send, expect)
}

// ExpectSend expects to receive a string, then sends a response
// Returns error if received string doesn't match expected
func (h *Handshaker) ExpectSend(expect, send string) error {
	for retry := 0; retry < h.config.MaxRetries; retry++ {
		// Receive
		received, err := h.ReceiveString(len(expect))
		if err != nil {
			if retry < h.config.MaxRetries-1 {
				continue // Retry
			}
			return fmt.Errorf("receive expecting %q: %w", expect, err)
		}

		// Check for lost sync patterns
		if isLostSync(received) {
			return fmt.Errorf("lost sync: received %q", received)
		}

		// Verify received
		if received != expect {
			if retry < h.config.MaxRetries-1 {
				continue // Retry
			}
			return fmt.Errorf("expect %q, got %q", expect, received)
		}

		// Send response
		if err := h.SendString(send); err != nil {
			return fmt.Errorf("send %q: %w", send, err)
		}

		return nil
	}

	return fmt.Errorf("expect-send %q←%q: max retries exceeded", expect, send)
}

// GoodAck performs a GOO→ACK handshake (used by sender)
func (h *Handshaker) GoodAck() error {
	return h.Exchange(HandshakeGOO, HandshakeACK)
}

// ExpectGoodAck expects GOO and responds with ACK (used by receiver)
func (h *Handshaker) ExpectGoodAck() error {
	return h.ExpectSend(HandshakeGOO, HandshakeACK)
}

// BadAck performs a BAD→ACK handshake (error signal)
func (h *Handshaker) BadAck() error {
	return h.Exchange(HandshakeBAD, HandshakeACK)
}

// ExpectBadAck expects BAD and responds with ACK
func (h *Handshaker) ExpectBadAck() error {
	return h.ExpectSend(HandshakeBAD, HandshakeACK)
}

// StartSync performs S/B→SYN handshake
func (h *Handshaker) StartSync() error {
	return h.Exchange(HandshakeSB, HandshakeSYN)
}

// ExpectStartSync expects S/B and responds with SYN
func (h *Handshaker) ExpectStartSync() error {
	return h.ExpectSend(HandshakeSB, HandshakeSYN)
}

// SyncStart performs SYN→S/B handshake
func (h *Handshaker) SyncStart() error {
	return h.Exchange(HandshakeSYN, HandshakeSB)
}

// ExpectSyncStart expects SYN and responds with S/B
func (h *Handshaker) ExpectSyncStart() error {
	return h.ExpectSend(HandshakeSYN, HandshakeSB)
}

// isLostSync checks for patterns indicating lost synchronization
func isLostSync(s string) bool {
	// Check for echo/repeat patterns that indicate sync loss
	lostSyncPatterns := []string{"ACKACK", "CKACKA", "KACKAC"}
	for _, pattern := range lostSyncPatterns {
		if len(s) >= len(pattern) {
			for i := 0; i <= len(s)-len(pattern); i++ {
				if s[i:i+len(pattern)] == pattern {
					return true
				}
			}
		}
	}
	return false
}
