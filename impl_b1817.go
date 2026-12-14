package chio

import (
	"bytes"
	"io"

	"github.com/Lekuruu/chio-go/internal"
)

// b1817 adds the ability to send multiplayer match invites to other users.

func b1817_Init() {
	c := GetClient(1800).clone(1817)
	c.readers[OsuInvite] = readBanchoInt
	c.writers[BanchoInvite] = writerFor(b1817_WriteInvite)
	RegisterClient(1817, c)
}

func b1817_WriteInvite(c *Client, w io.Writer, message Message) error {
	var buf bytes.Buffer
	internal.WriteString(&buf, message.Sender())
	internal.WriteString(&buf, message.Content())
	internal.WriteString(&buf, message.Target())
	return c.packetWriter(c, w, BanchoInvite, buf.Bytes())
}
