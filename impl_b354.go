package chio

import (
	"bytes"
	"io"

	"github.com/Lekuruu/chio-go/internal"
)

// b354 adds the beatmap info packets.

func b354_Init() {
	c := GetClient(349).clone(354)
	c.readers[OsuBeatmapInfoRequest] = b354_ReadBeatmapInfoRequest
	c.writers[BanchoBeatmapInfoReply] = writerFor(b354_WriteBeatmapInfoReply)
	RegisterClient(354, c)
}

/* Readers */

func b354_ReadBeatmapInfoRequest(_ *Client, r io.Reader) (any, error) {
	filenames, err := internal.ReadStringList32(r)
	if err != nil {
		return nil, err
	}
	return &beatmapInfoRequest{filenames: filenames}, nil
}

/* Writers */

func b354_WriteBeatmapInfoReply(c *Client, w io.Writer, reply BeatmapInfoReply) error {
	var buf bytes.Buffer
	count := reply.BeatmapCount()
	internal.WriteUint32(&buf, uint32(count))
	for i := range count {
		info := reply.Beatmap(i)
		internal.WriteInt16(&buf, info.Index())
		internal.WriteInt32(&buf, info.BeatmapId())
		internal.WriteInt32(&buf, info.BeatmapSetId())
		internal.WriteInt32(&buf, info.ThreadId())
		internal.WriteBoolean(&buf, isBeatmapRanked(info))
		internal.WriteInt8(&buf, info.OsuRank())
		internal.WriteString(&buf, info.Checksum())
	}
	return c.packetWriter(c, w, BanchoBeatmapInfoReply, buf.Bytes())
}
