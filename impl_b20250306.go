package chio

import (
	"bytes"
	"io"

	"github.com/Lekuruu/chio-go/internal"
)

// b20250306 changes the pp datatype from s16 to u16,
// due to mrekk exceeding the integer limit.
// https://osu.ppy.sh/home/changelog/stable40/20250306.2
// https://www.reddit.com/r/osugame/comments/1j3y7fh/

func b20250306_Init() {
	c := GetClient(20160404).clone(20250306)
	c.writers[BanchoHandleOsuUpdate] = writerFor(b20250306_WriteUserStats)
	RegisterClient(20250306, c)
}

func b20250306_WriteUserStats(c *Client, w io.Writer, info UserInfo) error {
	var buf bytes.Buffer
	internal.WriteInt32(&buf, info.Id())
	if err := b20120818_WriteStatus(c, &buf, info); err != nil {
		return err
	}
	internal.WriteUint64(&buf, info.RankedScore())
	internal.WriteFloat32(&buf, float32(info.Accuracy()))
	internal.WriteUint32(&buf, uint32(info.Playcount()))
	internal.WriteUint64(&buf, info.TotalScore())
	internal.WriteUint32(&buf, uint32(info.Rank()))
	internal.WriteUint16(&buf, info.PP())
	return c.packetWriter(c, w, BanchoHandleOsuUpdate, buf.Bytes())
}
