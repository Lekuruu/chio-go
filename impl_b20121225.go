package chio

import (
	"bytes"
	"io"

	"github.com/Lekuruu/chio-go/internal"
)

// b20121225 adds the user ID of the message sender to the message packet, so
// that the client can request the user's presence, if it's not available.

func b20121225_Init() {
	c := GetClient(20121224).clone(20121225)
	c.ProtocolVersion = 15
	c.readers[OsuSendIrcMessage] = b20121225_ReadMessage
	c.readers[OsuSendIrcMessagePrivate] = b20121225_ReadMessage
	c.readers[OsuSetIrcAwayMessage] = b20121225_ReadMessage
	c.writers[BanchoSendMessage] = writerFor(b20121225_WriteMessage)
	c.writers[BanchoInvite] = writerFor(b20121225_WriteInvite)
	RegisterClient(20121225, c)
}

/* Readers */

func b20121225_ReadMessage(c *Client, r io.Reader) (any, error) {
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

	message := &message{
		sender:   sender,
		content:  content,
		target:   target,
		senderId: -1,
	}
	if c.ProtocolVersion >= 15 {
		if message.senderId, err = internal.ReadInt32(r); err != nil {
			return nil, err
		}
	}
	return message, nil
}

/* Writers */

func b20121225_WriteMessage(c *Client, w io.Writer, message Message) error {
	return b20121225_WriteMessagePacket(c, w, BanchoSendMessage, message)
}

func b20121225_WriteInvite(c *Client, w io.Writer, message Message) error {
	return b20121225_WriteMessagePacket(c, w, BanchoInvite, message)
}

func b20121225_WriteMessagePacket(c *Client, w io.Writer, packetId PacketId, message Message) error {
	var buf bytes.Buffer
	internal.WriteString(&buf, message.Sender())
	internal.WriteString(&buf, message.Content())
	internal.WriteString(&buf, message.Target())
	if c.ProtocolVersion >= 15 {
		internal.WriteInt32(&buf, message.SenderId())
	}
	return c.packetWriter(c, w, packetId, buf.Bytes())
}
