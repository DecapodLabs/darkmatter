package terminal

import (
	"bufio"
	"crypto/sha1"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"sync"
)

const (
	wsGUID            = "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"
	wsMaxClientFrame  = 64 * 1024
	wsOpcodeContinue  = 0x0
	wsOpcodeText      = 0x1
	wsOpcodeBinary    = 0x2
	wsOpcodeClose     = 0x8
	wsOpcodePing      = 0x9
	wsOpcodePong      = 0xA
)

// WSConn is a minimal, zero-dependency RFC 6455 WebSocket server connection.
type WSConn struct {
	conn    net.Conn
	rw      *bufio.ReadWriter
	writeMu sync.Mutex
	closed  bool
}

// UpgradeWebSocket performs a strict RFC 6455 server handshake over an already
// origin- and token-authenticated loopback HTTP request.
func UpgradeWebSocket(w http.ResponseWriter, r *http.Request) (*WSConn, error) {
	if r.Method != http.MethodGet {
		return nil, errors.New("websocket upgrade requires GET")
	}
	if !headerContainsToken(r.Header.Get("Connection"), "upgrade") ||
		!strings.EqualFold(strings.TrimSpace(r.Header.Get("Upgrade")), "websocket") {
		return nil, errors.New("missing websocket upgrade headers")
	}
	if strings.TrimSpace(r.Header.Get("Sec-WebSocket-Version")) != "13" {
		return nil, errors.New("unsupported websocket version")
	}
	key := strings.TrimSpace(r.Header.Get("Sec-WebSocket-Key"))
	if key == "" || len(key) > 64 {
		return nil, errors.New("invalid Sec-WebSocket-Key")
	}

	hj, ok := w.(http.Hijacker)
	if !ok {
		return nil, errors.New("response writer does not support hijack")
	}

	sum := sha1.Sum([]byte(key + wsGUID))
	accept := base64.StdEncoding.EncodeToString(sum[:])

	conn, rw, err := hj.Hijack()
	if err != nil {
		return nil, fmt.Errorf("hijack failed: %w", err)
	}

	resp := "HTTP/1.1 101 Switching Protocols\r\n" +
		"Upgrade: websocket\r\n" +
		"Connection: Upgrade\r\n" +
		"Sec-WebSocket-Accept: " + accept + "\r\n\r\n"
	if _, err := rw.WriteString(resp); err != nil {
		_ = conn.Close()
		return nil, err
	}
	if err := rw.Flush(); err != nil {
		_ = conn.Close()
		return nil, err
	}

	return &WSConn{conn: conn, rw: rw}, nil
}

func headerContainsToken(hdr, token string) bool {
	for _, part := range strings.Split(hdr, ",") {
		if strings.EqualFold(strings.TrimSpace(part), token) {
			return true
		}
	}
	return false
}

// ReadMessage reads a complete client-to-server WebSocket message (must be masked per RFC 6455).
func (c *WSConn) ReadMessage() (opcode byte, payload []byte, err error) {
	for {
		var hdr [2]byte
		if _, err := io.ReadFull(c.rw, hdr[:]); err != nil {
			return 0, nil, err
		}
		fin := (hdr[0] & 0x80) != 0
		op := hdr[0] & 0x0f
		masked := (hdr[1] & 0x80) != 0
		length := uint64(hdr[1] & 0x7f)

		if !masked {
			return 0, nil, errors.New("client websocket frames must be masked")
		}
		switch length {
		case 126:
			var ext [2]byte
			if _, err := io.ReadFull(c.rw, ext[:]); err != nil {
				return 0, nil, err
			}
			length = uint64(binary.BigEndian.Uint16(ext[:]))
		case 127:
			var ext [8]byte
			if _, err := io.ReadFull(c.rw, ext[:]); err != nil {
				return 0, nil, err
			}
			length = binary.BigEndian.Uint64(ext[:])
		}
		if length > wsMaxClientFrame {
			return 0, nil, errors.New("websocket frame exceeds maximum size")
		}

		var mask [4]byte
		if _, err := io.ReadFull(c.rw, mask[:]); err != nil {
			return 0, nil, err
		}
		buf := make([]byte, int(length))
		if length > 0 {
			if _, err := io.ReadFull(c.rw, buf); err != nil {
				return 0, nil, err
			}
			for i := range buf {
				buf[i] ^= mask[i%4]
			}
		}

		switch op {
		case wsOpcodePing:
			_ = c.WriteFrame(wsOpcodePong, buf)
			continue
		case wsOpcodePong:
			continue
		case wsOpcodeClose:
			_ = c.WriteFrame(wsOpcodeClose, nil)
			return wsOpcodeClose, buf, io.EOF
		case wsOpcodeText, wsOpcodeBinary, wsOpcodeContinue:
			if op != wsOpcodeContinue {
				opcode = op
			}
			payload = append(payload, buf...)
			if len(payload) > wsMaxClientFrame {
				return 0, nil, errors.New("fragmented websocket message exceeds maximum size")
			}
			if fin {
				return opcode, payload, nil
			}
		default:
			return 0, nil, fmt.Errorf("unsupported websocket opcode %d", op)
		}
	}
}

// WriteFrame writes an unmasked server-to-client WebSocket frame safely under mutex.
func (c *WSConn) WriteFrame(opcode byte, data []byte) error {
	c.writeMu.Lock()
	defer c.writeMu.Unlock()
	if c.closed {
		return net.ErrClosed
	}

	var hdr [10]byte
	hdr[0] = 0x80 | (opcode & 0x0f)
	n := len(data)
	hdrLen := 2
	switch {
	case n < 126:
		hdr[1] = byte(n)
	case n <= 65535:
		hdr[1] = 126
		binary.BigEndian.PutUint16(hdr[2:4], uint16(n))
		hdrLen = 4
	default:
		hdr[1] = 127
		binary.BigEndian.PutUint64(hdr[2:10], uint64(n))
		hdrLen = 10
	}

	if _, err := c.rw.Write(hdr[:hdrLen]); err != nil {
		return err
	}
	if n > 0 {
		if _, err := c.rw.Write(data); err != nil {
			return err
		}
	}
	return c.rw.Flush()
}

func (c *WSConn) WriteBinary(data []byte) error {
	return c.WriteFrame(wsOpcodeBinary, data)
}

func (c *WSConn) WriteText(text []byte) error {
	return c.WriteFrame(wsOpcodeText, text)
}

func (c *WSConn) Close() error {
	c.writeMu.Lock()
	if c.closed {
		c.writeMu.Unlock()
		return nil
	}
	c.closed = true
	c.writeMu.Unlock()
	return c.conn.Close()
}
