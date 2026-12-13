package chio

import (
	"bytes"
	"io"

	"github.com/Lekuruu/chio-go/internal"
)

// b320 adds partial support for multiple channels.

func b320_Init() {
	c := GetClient(312).clone(320)
	c.readers[OsuSendIrcMessage] = b320_ReadMessage
	c.readers[OsuSendIrcMessagePrivate] = b320_ReadMessage
	c.writers[BanchoSendMessage] = writerFor(b320_WriteMessage)
	RegisterClient(320, c)
}

/* Readers */

func b320_ReadMessage(_ *Client, r io.Reader) (any, error) {
	sender, err := internal.ReadString(r)
	if err != nil {
		return nil, err
	}
	content, err := internal.ReadString(r)
	if err != nil {
		return nil, err
	}
	target, err := internal.ReadString(r)
	if err != nil {
		return nil, err
	}
	return &message{sender: sender, content: content, target: target}, nil
}

/* Writers */

func b320_WriteMessage(c *Client, w io.Writer, message Message) error {
	var buf bytes.Buffer
	internal.WriteString(&buf, message.Sender())
	internal.WriteString(&buf, message.Content())
	internal.WriteString(&buf, message.Target())
	return c.packetWriter(c, w, BanchoSendMessage, buf.Bytes())
}
