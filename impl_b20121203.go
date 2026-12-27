package chio

import (
	"bytes"
	"io"

	"github.com/Lekuruu/chio-go/internal"
)

// b20121203 optimizes the way how the user presence is sent to the client.

func b20121203_Init() {
	c := GetClient(20121028).clone(20121203)
	c.ProtocolVersion = 13
	c.writers[BanchoUserPresence] = writerFor(b20121203_WriteUserPresence)
	RegisterClient(20121203, c)
}

func b20121203_WriteUserPresence(c *Client, w io.Writer, info UserInfo) error {
	var buf bytes.Buffer
	internal.WriteInt32(&buf, convertUserId(info))
	internal.WriteString(&buf, info.Name())
	internal.WriteUint8(&buf, uint8(info.Timezone()+24))
	internal.WriteUint8(&buf, info.CountryIndex())
	internal.WriteUint8(&buf, (info.Permissions()&0x1f)|((info.Mode()&0x07)<<5))
	internal.WriteFloat32(&buf, info.Longitude())
	internal.WriteFloat32(&buf, info.Latitude())
	internal.WriteInt32(&buf, info.Rank())
	// og bancho still sends the mode like this, but it's not required
	// internal.WriteUint8(&buf, info.Mode())
	return c.packetWriter(c, w, BanchoUserPresence, buf.Bytes())
}
