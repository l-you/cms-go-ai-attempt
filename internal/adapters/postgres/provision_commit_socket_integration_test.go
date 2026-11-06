//go:build integration

package postgres_test

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"sync"
	"sync/atomic"
)

type commitFaultMode uint8

const (
	cutBeforeCommit         commitFaultMode = 1
	cutCommitAcknowledgment commitFaultMode = 2
	passCommit              commitFaultMode = 3
)

var errCommitFrame = errors.New("unexpected owned commit protocol frame")

// This test-only socket delegates to real TCP. It never invents SQL results or commit success.
type commitFaultConnection struct {
	net.Conn

	mode            commitFaultMode
	reader          sync.Mutex
	pending         []byte
	requested       atomic.Bool
	serverCommitted atomic.Bool
	cut             atomic.Bool
}

func (*commitFaultConnection) String() string              { return "[owned commit fault connection]" }
func (connection *commitFaultConnection) GoString() string { return connection.String() }

func (connection *commitFaultConnection) Write(input []byte) (int, error) {
	if isCommitQuery(input) {
		connection.requested.Store(true)

		if connection.mode == cutBeforeCommit {
			connection.cut.Store(true)

			err := connection.Close()
			if err != nil {
				return 0, fmt.Errorf("close before commit: %w", err)
			}
		}
	}

	written, err := connection.Conn.Write(input)
	if err != nil {
		return written, fmt.Errorf("write owned commit connection: %w", err)
	}

	return written, nil
}

func isCommitQuery(input []byte) bool {
	const headerLength, queryLength, messageLength = 5, 7, 11

	return len(input) == headerLength+queryLength && input[0] == 'Q' &&
		binary.BigEndian.Uint32(input[1:headerLength]) == messageLength &&
		bytes.EqualFold(input[headerLength:], []byte("commit\x00"))
}

func (connection *commitFaultConnection) Read(output []byte) (int, error) {
	if len(output) == 0 {
		return 0, nil
	}

	connection.reader.Lock()
	defer connection.reader.Unlock()

	for len(connection.pending) == 0 {
		frame, err := readCommitFrame(connection.Conn)
		if err != nil {
			return 0, err
		}

		if connection.requested.Load() && isCommitComplete(frame) {
			connection.serverCommitted.Store(true)

			if connection.mode == cutCommitAcknowledgment {
				continue
			}
		}

		if connection.dropCommitIdle(frame) {
			connection.cut.Store(true)

			err = connection.Close()
			if err != nil {
				return 0, fmt.Errorf("close after commit: %w", err)
			}

			return 0, io.EOF
		}

		connection.pending = frame
	}

	read := copy(output, connection.pending)
	connection.pending = connection.pending[read:]

	return read, nil
}

func (connection *commitFaultConnection) dropCommitIdle(frame []byte) bool {
	const readyLength = 6

	return connection.mode == cutCommitAcknowledgment && connection.serverCommitted.Load() &&
		len(frame) == readyLength && frame[0] == 'Z' && frame[readyLength-1] == 'I'
}

func isCommitComplete(frame []byte) bool {
	const headerLength = 5

	return len(frame) > headerLength && frame[0] == 'C' && bytes.Equal(frame[headerLength:], []byte("COMMIT\x00"))
}

func readCommitFrame(connection net.Conn) ([]byte, error) {
	const headerLength, lengthSize, maximumLength = 5, 4, 64 << 10

	var header [headerLength]byte

	_, err := io.ReadFull(connection, header[:])
	if err != nil {
		return nil, fmt.Errorf("read owned commit header: %w", err)
	}

	length := binary.BigEndian.Uint32(header[1:])
	if length < lengthSize || length > maximumLength {
		return nil, errCommitFrame
	}

	frame := make([]byte, int(length)+1)
	copy(frame, header[:])

	_, err = io.ReadFull(connection, frame[headerLength:])
	if err != nil {
		return nil, fmt.Errorf("read owned commit body: %w", err)
	}

	return frame, nil
}
