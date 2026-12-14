package chio

import (
	"bytes"
	"io"

	"github.com/Lekuruu/chio-go/internal"
)

// b1797 adds the rank field to re-enable user rank sorting.

func b1797_Init() {
	c := GetClient(1796).clone(1797)
	c.ProtocolVersion = 7
	c.writers[BanchoUserPresence] = writerFor(b1797_WriteUserPresence)
	RegisterClient(1797, c)
}

func b1797_WriteUserPresence(c *Client, w io.Writer, info UserInfo) error {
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
	return c.packetWriter(c, w, BanchoUserPresence, buf.Bytes())
}
