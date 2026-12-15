package chio

import (
	"bytes"
	"io"

	"github.com/Lekuruu/chio-go/internal"
)

// b20120806 adds the current user's mode to the presence packet.

func b20120806_Init() {
	c := GetClient(20120725).clone(20120806)
	c.ProtocolVersion = 10
	c.writers[BanchoUserPresence] = writerFor(b20120806_WriteUserPresence)
	RegisterClient(20120806, c)
}

func b20120806_WriteUserPresence(c *Client, w io.Writer, info UserInfo) error {
	var buf bytes.Buffer
	internal.WriteInt32(&buf, convertUserId(info))
	internal.WriteString(&buf, info.Name())
	internal.WriteUint8(&buf, AvatarExtensionPng)
	internal.WriteUint8(&buf, uint8(info.Timezone()+24))
	internal.WriteUint8(&buf, info.CountryIndex())
	internal.WriteString(&buf, info.City())
	internal.WriteUint8(&buf, info.Permissions())
	internal.WriteFloat32(&buf, info.Longitude())
	internal.WriteFloat32(&buf, info.Latitude())
	if c.ProtocolVersion >= 7 {
		internal.WriteInt32(&buf, info.Rank())
	}
	if c.ProtocolVersion >= 10 {
		internal.WriteUint8(&buf, info.Mode())
	}
	return c.packetWriter(c, w, BanchoUserPresence, buf.Bytes())
}
