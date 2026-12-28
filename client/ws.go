package main

// A WebSocket client of RFC 6455's least: the opening handshake, masked binary frames out, and
// frames in, a fragmented message joined, a ping answered. It is the ws load's, which needs no
// more, and keeps the client on Go's standard library.

import (
	"bufio"
	"crypto/rand"
	"crypto/sha1"
	"crypto/tls"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
)

const wsGUID = "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"

type wsConn struct {
	conn net.Conn
	rd   *bufio.Reader
	out  []byte // the frame being written, reused
}

// wsDial opens a socket to BASE's PATH: ws for an http BASE, wss over TLS with tlsc for https.
func wsDial(base, path string, tlsc *tls.Config) (*wsConn, error) {
	u, err := url.Parse(base)
	if err != nil {
		return nil, err
	}
	var c net.Conn
	if u.Scheme == "https" {
		c, err = tls.Dial("tcp", u.Host, tlsc)
	} else {
		c, err = net.Dial("tcp", u.Host)
	}
	if err != nil {
		return nil, err
	}
	var nonce [16]byte
	rand.Read(nonce[:])
	key := base64.StdEncoding.EncodeToString(nonce[:])
	req := fmt.Sprintf("GET %s HTTP/1.1\r\nHost: %s\r\nUpgrade: websocket\r\nConnection: Upgrade\r\n"+
		"Sec-WebSocket-Key: %s\r\nSec-WebSocket-Version: 13\r\n\r\n", path, u.Host, key)
	if _, err := io.WriteString(c, req); err != nil {
		c.Close()
		return nil, err
	}
	rd := bufio.NewReaderSize(c, 64<<10)
	resp, err := http.ReadResponse(rd, nil)
	if err != nil {
		c.Close()
		return nil, err
	}
	resp.Body.Close()
	sum := sha1.Sum([]byte(key + wsGUID))
	if resp.StatusCode != http.StatusSwitchingProtocols ||
		resp.Header.Get("Sec-WebSocket-Accept") != base64.StdEncoding.EncodeToString(sum[:]) {
		c.Close()
		return nil, fmt.Errorf("websocket handshake: status %d", resp.StatusCode)
	}
	return &wsConn{conn: c, rd: rd}, nil
}

// frame writes one masked frame of opcode op.
func (w *wsConn) frame(op byte, payload []byte) error {
	b := w.out[:0]
	b = append(b, 0x80|op)
	switch n := len(payload); {
	case n < 126:
		b = append(b, 0x80|byte(n))
	case n < 1<<16:
		b = append(b, 0x80|126, byte(n>>8), byte(n))
	default:
		b = append(b, 0x80|127)
		b = binary.BigEndian.AppendUint64(b, uint64(n))
	}
	var mask [4]byte
	rand.Read(mask[:])
	b = append(b, mask[:]...)
	at := len(b)
	b = append(b, payload...)
	for i := range payload {
		b[at+i] ^= mask[i&3]
	}
	w.out = b
	_, err := w.conn.Write(b)
	return err
}

// send writes msg as one binary message.
func (w *wsConn) send(msg []byte) error {
	return w.frame(2, msg)
}

// receive reads the next whole message into buf, answering pings on the way.
func (w *wsConn) receive(buf []byte) ([]byte, error) {
	msg := buf[:0]
	for {
		var head [2]byte
		if _, err := io.ReadFull(w.rd, head[:]); err != nil {
			return nil, err
		}
		fin, op := head[0]&0x80 != 0, head[0]&0x0f
		if head[1]&0x80 != 0 {
			return nil, errors.New("websocket: a masked frame from the server")
		}
		n := uint64(head[1] & 0x7f)
		switch n {
		case 126:
			var ext [2]byte
			if _, err := io.ReadFull(w.rd, ext[:]); err != nil {
				return nil, err
			}
			n = uint64(binary.BigEndian.Uint16(ext[:]))
		case 127:
			var ext [8]byte
			if _, err := io.ReadFull(w.rd, ext[:]); err != nil {
				return nil, err
			}
			n = binary.BigEndian.Uint64(ext[:])
		}
		if n > 1<<30 {
			return nil, errors.New("websocket: a frame over 1 GiB")
		}
		switch op {
		case 0, 1, 2: // continuation, text, binary
			at := len(msg)
			msg = append(msg, make([]byte, n)...)
			if _, err := io.ReadFull(w.rd, msg[at:]); err != nil {
				return nil, err
			}
			if fin {
				return msg, nil
			}
		case 8:
			return nil, errors.New("websocket: closed by the server")
		case 9: // ping: its payload back as a pong
			p := make([]byte, n)
			if _, err := io.ReadFull(w.rd, p); err != nil {
				return nil, err
			}
			if err := w.frame(10, p); err != nil {
				return nil, err
			}
		default: // a pong, or a control frame this client does not use
			if _, err := w.rd.Discard(int(n)); err != nil {
				return nil, err
			}
		}
	}
}

// close sends a close frame, code 1000, and closes the connection without waiting.
func (w *wsConn) close() {
	w.frame(8, []byte{0x03, 0xe8})
	w.conn.Close()
}
