package chio

import (
	"bytes"
	"io"

	"github.com/Lekuruu/chio-go/internal"
)

// b452 adds friend management & user permissions to the user's stats.

func init() {
	c := GetClient(425).clone(452)
	c.readers[OsuFriendsAdd] = b282_ReadBanchoInt
	c.readers[OsuFriendsRemove] = b282_ReadBanchoInt
	c.writers[BanchoUserPresence] = writerFor(b452_WriteUserPresence)
	c.writers[BanchoFriendsList] = writerFor(b452_WriteFriendsList)
	RegisterClient(452, c)
}

/* Writers */

func b452_WriteUserPresence(c *Client, w io.Writer, info UserInfo) error {
	if info.IsIrc() {
		return writeStringPacket(c, w, BanchoHandleIrcJoin, info.Name())
	}

	var buf bytes.Buffer
	internal.WriteUint32(&buf, uint32(info.Id()))
	internal.WriteUint8(&buf, CompletenessFull)
	if err := b338_WriteStatus(&buf, info); err != nil {
		return err
	}
	internal.WriteUint64(&buf, info.RankedScore())
	internal.WriteFloat32(&buf, float32(info.Accuracy()))
	internal.WriteUint32(&buf, uint32(info.Playcount()))
	internal.WriteUint64(&buf, min(info.TotalScore(), b365_MaxTotalScore))
	internal.WriteUint16(&buf, uint16(info.Rank()))
	internal.WriteString(&buf, info.Name())
	internal.WriteString(&buf, formatAvatarFilename(info))
	internal.WriteUint8(&buf, uint8(info.Timezone()+24))
	internal.WriteString(&buf, presenceLocation(info))
	internal.WriteUint8(&buf, info.Permissions())
	return c.packetWriter(c, w, BanchoHandleOsuUpdate, buf.Bytes())
}

func b452_WriteFriendsList(c *Client, w io.Writer, userIds []int32) error {
	var buf bytes.Buffer
	if err := internal.WriteIntList32(&buf, userIds); err != nil {
		return err
	}
	return c.packetWriter(c, w, BanchoFriendsList, buf.Bytes())
}
