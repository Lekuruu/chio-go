package chio

import (
	"bytes"
	"io"

	"github.com/Lekuruu/chio-go/internal"
)

// b1183 adds the longitude and latitude fields to user presence.

func b1183_Init() {
	c := GetClient(695).clone(1183)
	c.ProtocolVersion = 5
	c.writers[BanchoUserPresence] = writerFor(b1183_WriteUserPresence)
	RegisterClient(1183, c)
}

/* Writers */

func b1183_WriteUserPresence(c *Client, w io.Writer, info UserInfo) error {
	if info.IsIrc() {
		return writeStringPacket(c, w, BanchoHandleIrcJoin, info.Name())
	}

	var buf bytes.Buffer
	internal.WriteUint32(&buf, uint32(info.Id()))
	internal.WriteUint8(&buf, CompletenessFull)
	if err := b490_WriteStatus(&buf, info); err != nil {
		return err
	}
	internal.WriteUint64(&buf, info.RankedScore())
	internal.WriteFloat32(&buf, float32(info.Accuracy()))
	internal.WriteUint32(&buf, uint32(info.Playcount()))
	internal.WriteUint64(&buf, info.TotalScore())
	internal.WriteInt32(&buf, info.Rank())
	internal.WriteString(&buf, info.Name())
	internal.WriteString(&buf, formatAvatarFilename(info))
	internal.WriteUint8(&buf, uint8(info.Timezone()+24))
	internal.WriteString(&buf, presenceLocation(info))
	internal.WriteUint8(&buf, info.Permissions())
	if c.ProtocolVersion >= 5 {
		internal.WriteFloat32(&buf, info.Longitude())
		internal.WriteFloat32(&buf, info.Latitude())
	}
	return c.packetWriter(c, w, BanchoHandleOsuUpdate, buf.Bytes())
}
