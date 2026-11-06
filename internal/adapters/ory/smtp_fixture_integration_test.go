//go:build integration

package ory_test

import (
	"bytes"
	"io"
	"mime"
	"mime/multipart"
	"net"
	"net/mail"
	"net/textproto"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const fixtureSMTPTimeout = 10 * time.Second
const fixtureSMTPMaxBytes = 64 << 10

func listenRecoverySMTP(t *testing.T) *net.TCPListener {
	t.Helper()

	var config net.ListenConfig

	listener, err := config.Listen(t.Context(), "tcp4", "127.0.0.1:0")
	require.NoError(t, err)
	t.Cleanup(func() { assert.NoError(t, listener.Close()) })

	tcp, ok := listener.(*net.TCPListener)
	require.True(t, ok)

	return tcp
}

func receiveRecoveryCode(t *testing.T, listener *net.TCPListener, recipient string) string {
	t.Helper()

	require.NoError(t, listener.SetDeadline(time.Now().Add(fixtureSMTPTimeout)))
	socket, err := listener.AcceptTCP()
	require.NoError(t, err, "Kratos courier must connect to the loopback SMTP sink")
	t.Cleanup(func() { assert.NoError(t, socket.Close()) })
	require.NoError(t, socket.SetDeadline(time.Now().Add(fixtureSMTPTimeout)))

	wire := textproto.NewConn(socket)
	require.NoError(t, wire.PrintfLine("220 localhost"))
	expectSMTP(t, wire, "EHLO ")
	require.NoError(t, wire.PrintfLine("250 localhost"))
	expectSMTP(t, wire, "MAIL FROM:<noreply@example.test>")
	require.NoError(t, wire.PrintfLine("250 sender accepted"))
	expectSMTP(t, wire, "RCPT TO:<"+recipient+">")
	require.NoError(t, wire.PrintfLine("250 recipient accepted"))
	expectSMTP(t, wire, "DATA")
	require.NoError(t, wire.PrintfLine("354 end with dot"))

	body := readRecoveryMail(t, wire)
	require.NoError(t, wire.PrintfLine("250 accepted"))
	expectSMTP(t, wire, "QUIT")
	require.NoError(t, wire.PrintfLine("221 closing"))

	code := recoveryDigits.FindString(body)
	require.NotEmpty(t, code, "delivered email must contain the recovery code")

	return code
}

func expectSMTP(t *testing.T, wire *textproto.Conn, command string) {
	t.Helper()

	line, err := wire.ReadLine()
	require.NoError(t, err)

	matched := line == command || (command == "EHLO " && strings.HasPrefix(line, command))
	require.True(t, matched, "SMTP command sequence must match the envelope")
}

func readRecoveryMail(t *testing.T, wire *textproto.Conn) string {
	t.Helper()

	payload, err := io.ReadAll(io.LimitReader(wire.DotReader(), fixtureSMTPMaxBytes+1))
	require.NoError(t, err)
	require.LessOrEqual(t, len(payload), fixtureSMTPMaxBytes)

	message, err := mail.ReadMessage(bytes.NewReader(payload))
	if err != nil {
		t.Fatal("Kratos must deliver a valid mail message")
	}

	mediaType, parameters, err := mime.ParseMediaType(message.Header.Get("Content-Type"))
	if err != nil {
		t.Fatal("recovery message must have a valid MIME content type")
	}

	require.Equal(t, "multipart/alternative", mediaType)

	parts := multipart.NewReader(message.Body, parameters["boundary"])

	for {
		part, partErr := parts.NextPart()
		if partErr != nil {
			t.Fatal("recovery message must include a plain text alternative")
		}

		partType, _, typeErr := mime.ParseMediaType(part.Header.Get("Content-Type"))
		if typeErr != nil {
			t.Fatal("recovery MIME part must have a valid content type")
		}

		if partType == "text/plain" {
			content, readErr := io.ReadAll(part)
			if readErr != nil {
				t.Fatal("recovery text alternative must decode")
			}

			return string(content)
		}
	}
}
