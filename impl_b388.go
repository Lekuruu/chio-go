package chio

import (
	"bytes"
	"io"

	"github.com/Lekuruu/chio-go/internal"
)

// b388 moves from the "ranked" boolean -> status enum in beatmap info packets.

func b388_Init() {
	c := GetClient(374).clone(388)
	c.convertRankedStatus = b388_ConvertRankedStatus
	c.writers[BanchoBeatmapInfoReply] = writerFor(b388_WriteBeatmapInfoReply)
	RegisterClient(388, c)
}

func b388_ConvertRankedStatus(status int8) int8 {
	switch status {
	case RankedStatusApproved, RankedStatusQualified, RankedStatusLoved:
		return 2 // approved
	default:
		return status
	}
}

/* Writers */

func b388_WriteBeatmapInfoReply(c *Client, w io.Writer, reply BeatmapInfoReply) error {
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
		internal.WriteString(&buf, info.Checksum())
	}
	return c.packetWriter(c, w, BanchoBeatmapInfoReply, buf.Bytes())
}
