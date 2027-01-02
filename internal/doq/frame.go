// Package doq implements one length-prefixed DNS message per QUIC stream direction.
package doq

import (
	"encoding/binary"
	"errors"
	"io"

	"github.com/miekg/dns"
)

const Protocol = "doq"

var ErrFrame = errors.New("invalid DoQ frame")

func Read(r io.Reader) (*dns.Msg, error) {
	var length [2]byte
	if _, err := io.ReadFull(r, length[:]); err != nil {
		return nil, err
	}
	n := int(binary.BigEndian.Uint16(length[:]))
	if n < 12 {
		return nil, ErrFrame
	}
	body := make([]byte, n)
	if _, err := io.ReadFull(r, body); err != nil {
		return nil, err
	}
	// FIN must immediately follow the message. Reject extra records.
	if _, err := io.ReadFull(r, length[:1]); err != io.EOF {
		return nil, ErrFrame
	}
	m := new(dns.Msg)
	if m.Unpack(body) != nil || m.Id != 0 {
		return nil, ErrFrame
	}
	return m, nil
}

func Write(w io.Writer, m *dns.Msg) error {
	body, err := m.Pack()
	if err != nil || len(body) > dns.MaxMsgSize || m.Id != 0 {
		return ErrFrame
	}
	n, err := w.Write(append(binary.BigEndian.AppendUint16(nil, uint16(len(body))), body...))
	if err == nil && n != len(body)+2 {
		return io.ErrShortWrite
	}
	return err
}
