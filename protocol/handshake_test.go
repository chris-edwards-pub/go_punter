package protocol

import (
	"bytes"
	"io"
	"testing"
)

// mockReadWriter is a simple mock for testing handshakes
type mockReadWriter struct {
	readBuf  *bytes.Buffer
	writeBuf *bytes.Buffer
}

func newMockReadWriter(initialData string) *mockReadWriter {
	return &mockReadWriter{
		readBuf:  bytes.NewBufferString(initialData),
		writeBuf: &bytes.Buffer{},
	}
}

func (m *mockReadWriter) Read(p []byte) (n int, err error) {
	return m.readBuf.Read(p)
}

func (m *mockReadWriter) Write(p []byte) (n int, err error) {
	return m.writeBuf.Write(p)
}

func (m *mockReadWriter) Written() string {
	return m.writeBuf.String()
}

func TestHandshakeExchange(t *testing.T) {
	tests := []struct {
		name        string
		send        string
		expect      string
		mockData    string
		wantErr     bool
		wantWritten string
	}{
		{
			name:        "GOO→ACK success",
			send:        HandshakeGOO,
			expect:      HandshakeACK,
			mockData:    "ACK",
			wantErr:     false,
			wantWritten: "GOO",
		},
		{
			name:        "BAD→ACK success",
			send:        HandshakeBAD,
			expect:      HandshakeACK,
			mockData:    "ACK",
			wantErr:     false,
			wantWritten: "BAD",
		},
		{
			name:        "S/B→SYN success",
			send:        HandshakeSB,
			expect:      HandshakeSYN,
			mockData:    "SYN",
			wantErr:     false,
			wantWritten: "S/B",
		},
		{
			name:     "wrong response",
			send:     HandshakeGOO,
			expect:   HandshakeACK,
			mockData: "NAK",
			wantErr:  true,
		},
		{
			name:     "lost sync - ACKACK pattern in response",
			send:     HandshakeGOO,
			expect:   "ACKACK", // Expecting 6 bytes to catch the pattern
			mockData: "ACKACK",
			wantErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mock := newMockReadWriter(tt.mockData)
			h := NewHandshaker(mock, DefaultHandshakeConfig())

			err := h.Exchange(tt.send, tt.expect)

			if (err != nil) != tt.wantErr {
				t.Errorf("Exchange() error = %v, wantErr %v", err, tt.wantErr)
			}

			if !tt.wantErr && mock.Written() != tt.wantWritten {
				t.Errorf("written = %q, want %q", mock.Written(), tt.wantWritten)
			}
		})
	}
}

func TestHandshakeExpectSend(t *testing.T) {
	tests := []struct {
		name        string
		expect      string
		send        string
		mockData    string
		wantErr     bool
		wantWritten string
	}{
		{
			name:        "expect GOO, send ACK",
			expect:      HandshakeGOO,
			send:        HandshakeACK,
			mockData:    "GOO",
			wantErr:     false,
			wantWritten: "ACK",
		},
		{
			name:        "expect S/B, send SYN",
			expect:      HandshakeSB,
			send:        HandshakeSYN,
			mockData:    "S/B",
			wantErr:     false,
			wantWritten: "SYN",
		},
		{
			name:     "wrong input",
			expect:   HandshakeGOO,
			send:     HandshakeACK,
			mockData: "BAD",
			wantErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mock := newMockReadWriter(tt.mockData)
			h := NewHandshaker(mock, DefaultHandshakeConfig())

			err := h.ExpectSend(tt.expect, tt.send)

			if (err != nil) != tt.wantErr {
				t.Errorf("ExpectSend() error = %v, wantErr %v", err, tt.wantErr)
			}

			if !tt.wantErr && mock.Written() != tt.wantWritten {
				t.Errorf("written = %q, want %q", mock.Written(), tt.wantWritten)
			}
		})
	}
}

func TestHandshakeHelpers(t *testing.T) {
	tests := []struct {
		name     string
		mockData string
		fn       func(*Handshaker) error
		wantSent string
	}{
		{
			name:     "GoodAck",
			mockData: "ACK",
			fn:       func(h *Handshaker) error { return h.GoodAck() },
			wantSent: "GOO",
		},
		{
			name:     "ExpectGoodAck",
			mockData: "GOO",
			fn:       func(h *Handshaker) error { return h.ExpectGoodAck() },
			wantSent: "ACK",
		},
		{
			name:     "StartSync",
			mockData: "SYN",
			fn:       func(h *Handshaker) error { return h.StartSync() },
			wantSent: "S/B",
		},
		{
			name:     "SyncStart",
			mockData: "S/B",
			fn:       func(h *Handshaker) error { return h.SyncStart() },
			wantSent: "SYN",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mock := newMockReadWriter(tt.mockData)
			h := NewHandshaker(mock, DefaultHandshakeConfig())

			err := tt.fn(h)
			if err != nil {
				t.Errorf("function error = %v", err)
			}

			if mock.Written() != tt.wantSent {
				t.Errorf("sent = %q, want %q", mock.Written(), tt.wantSent)
			}
		})
	}
}

func TestIsLostSync(t *testing.T) {
	tests := []struct {
		input    string
		wantLost bool
	}{
		{"ACK", false},
		{"GOO", false},
		{"ACKACK", true},
		{"CKACKA", true},
		{"KACKAC", true},
		{"XACKACKX", true},
		{"NORMAL", false},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			if got := isLostSync(tt.input); got != tt.wantLost {
				t.Errorf("isLostSync(%q) = %v, want %v", tt.input, got, tt.wantLost)
			}
		})
	}
}

// Test bidirectional handshake between two endpoints
func TestBidirectionalHandshake(t *testing.T) {
	// Create a pipe to simulate bidirectional communication
	r1, w1 := io.Pipe()
	r2, w2 := io.Pipe()

	// Create two endpoints
	type readWriter struct {
		io.Reader
		io.Writer
	}
	endpoint1 := readWriter{Reader: r1, Writer: w2}
	endpoint2 := readWriter{Reader: r2, Writer: w1}

	h1 := NewHandshaker(endpoint1, DefaultHandshakeConfig())
	h2 := NewHandshaker(endpoint2, DefaultHandshakeConfig())

	// Test GOO/ACK exchange
	done := make(chan error, 2)

	go func() {
		done <- h1.GoodAck() // Endpoint 1 sends GOO, expects ACK
	}()

	go func() {
		done <- h2.ExpectGoodAck() // Endpoint 2 expects GOO, sends ACK
	}()

	// Wait for both to complete
	for i := 0; i < 2; i++ {
		if err := <-done; err != nil {
			t.Errorf("handshake error: %v", err)
		}
	}
}
