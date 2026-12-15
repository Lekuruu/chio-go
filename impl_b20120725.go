package chio

import (
	"bytes"
	"io"

	"github.com/Lekuruu/chio-go/internal"
)

// b20120725 now displays the topic & user count of a channel in the channel listing.

func b20120725_Init() {
	c := GetClient(20120723).clone(20120725)
	c.ProtocolVersion = 9
	c.writers[BanchoChannelAvailable] = writerFor(b20120725_WriteChannelAvailable)
	c.writers[BanchoChannelAvailableAutojoin] = writerFor(b20120725_WriteChannelAvailableAutojoin)
	RegisterClient(20120725, c)
}

func b20120725_WriteChannelAvailable(c *Client, w io.Writer, channel Channel) error {
	return b20120725_WriteChannelInfo(c, w, BanchoChannelAvailable, channel)
}

func b20120725_WriteChannelAvailableAutojoin(c *Client, w io.Writer, channel Channel) error {
	return b20120725_WriteChannelInfo(c, w, BanchoChannelAvailableAutojoin, channel)
}

func b20120725_WriteChannelInfo(c *Client, w io.Writer, packetId PacketId, channel Channel) error {
	var buf bytes.Buffer
	internal.WriteString(&buf, channel.Name())
	if c.ProtocolVersion >= 9 {
		internal.WriteString(&buf, channel.Topic())
		internal.WriteInt16(&buf, int16(channel.UserCount()))
	}
	return c.packetWriter(c, w, packetId, buf.Bytes())
}
