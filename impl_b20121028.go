package chio

import (
	"bytes"
	"io"

	"github.com/Lekuruu/chio-go/internal"
)

// b20121028 adds the osu! mania ranking field to the beatmap info packet.

func b20121028_Init() {
	c := GetClient(20121023).clone(20121028)
	c.ProtocolVersion = 12
	c.writers[BanchoBeatmapInfoReply] = writerFor(b20121028_WriteBeatmapInfoReply)
	RegisterClient(20121028, c)
}

func b20121028_WriteBeatmapInfoReply(c *Client, w io.Writer, reply BeatmapInfoReply) error {
	var buf bytes.Buffer
	count := reply.BeatmapCount()
	internal.WriteUint32(&buf, uint32(count))
	for i := range count {
		info := reply.Beatmap(i)
		internal.WriteInt16(&buf, info.Index())
		internal.WriteInt32(&buf, info.BeatmapId())
		internal.WriteInt32(&buf, info.BeatmapSetId())
		internal.WriteInt32(&buf, info.ThreadId())
		internal.WriteInt8(&buf, c.convertRankedStatus(info.RankedStatus()))
		internal.WriteInt8(&buf, info.OsuRank())
		internal.WriteInt8(&buf, info.FruitsRank())
		internal.WriteInt8(&buf, info.TaikoRank())
		if c.ProtocolVersion >= 12 {
			internal.WriteInt8(&buf, info.ManiaRank())
		}
		internal.WriteString(&buf, info.Checksum())
	}
	return c.packetWriter(c, w, BanchoBeatmapInfoReply, buf.Bytes())
}
