package chio

import (
	"bytes"
	"io"

	"github.com/Lekuruu/chio-go/internal"
)

// b504 adds the taiko & fruits ranks to the beatmap info packet.

// total score cap also updated
const b504_MaxTotalScore uint64 = 26931190827

func b504_Init() {
	c := GetClient(490).clone(504)
	c.ProtocolVersion = 2
	c.writers[BanchoBeatmapInfoReply] = writerFor(b504_WriteBeatmapInfoReply)
	c.writers[BanchoHandleOsuUpdate] = writerFor(b504_WriteUserStats)
	c.writers[BanchoUserPresence] = writerFor(b504_WriteUserPresence)
	c.writers[BanchoHandleOsuQuit] = writerFor(b504_WriteUserQuit)
	RegisterClient(504, c)
}

/* Writers */

func b504_WriteBeatmapInfoReply(c *Client, w io.Writer, reply BeatmapInfoReply) error {
	var buf bytes.Buffer
	count := reply.BeatmapCount()
	internal.WriteUint32(&buf, uint32(count))
	for i := range count {
		info := reply.Beatmap(i)
		internal.WriteInt16(&buf, info.Index())
		internal.WriteInt32(&buf, info.BeatmapId())
		internal.WriteInt32(&buf, info.BeatmapSetId())
		internal.WriteInt32(&buf, info.ThreadId())
		internal.WriteInt8(&buf, b388_ConvertRankedStatus(info.RankedStatus()))
		internal.WriteInt8(&buf, info.OsuRank())
		if c.ProtocolVersion >= 2 {
			internal.WriteInt8(&buf, info.FruitsRank())
			internal.WriteInt8(&buf, info.TaikoRank())
		}
		internal.WriteString(&buf, info.Checksum())
	}
	return c.packetWriter(c, w, BanchoBeatmapInfoReply, buf.Bytes())
}

func b504_WriteUserStats(c *Client, w io.Writer, info UserInfo) error {
	if info.IsIrc() {
		return writeStringPacket(c, w, BanchoHandleIrcJoin, info.Name())
	}

	var buf bytes.Buffer
	if err := b504_WriteStats(&buf, info); err != nil {
		return err
	}
	return c.packetWriter(c, w, BanchoHandleOsuUpdate, buf.Bytes())
}

func b504_WriteUserPresence(c *Client, w io.Writer, info UserInfo) error {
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
	internal.WriteUint64(&buf, min(info.TotalScore(), b504_MaxTotalScore))
	internal.WriteUint16(&buf, uint16(info.Rank()))
	internal.WriteString(&buf, info.Name())
	internal.WriteString(&buf, formatAvatarFilename(info))
	internal.WriteUint8(&buf, uint8(info.Timezone()+24))
	internal.WriteString(&buf, presenceLocation(info))
	internal.WriteUint8(&buf, info.Permissions())
	return c.packetWriter(c, w, BanchoHandleOsuUpdate, buf.Bytes())
}

func b504_WriteUserQuit(c *Client, w io.Writer, quit userQuit) error {
	if quit.info.IsIrc() {
		if quit.state == QuitStateIrcRemaining {
			return nil
		}
		return writeStringPacket(c, w, BanchoHandleIrcQuit, quit.info.Name())
	}
	if quit.state == QuitStateOsuRemaining {
		return nil
	}

	var buf bytes.Buffer
	if err := b504_WriteStats(&buf, quit.info); err != nil {
		return err
	}
	return c.packetWriter(c, w, BanchoHandleOsuQuit, buf.Bytes())
}

/* Shared writers */

func b504_WriteStats(w io.Writer, info UserInfo) error {
	if err := internal.WriteUint32(w, uint32(info.Id())); err != nil {
		return err
	}
	if err := internal.WriteUint8(w, CompletenessStatistics); err != nil {
		return err
	}
	if err := b490_WriteStatus(w, info); err != nil {
		return err
	}
	if err := internal.WriteUint64(w, info.RankedScore()); err != nil {
		return err
	}
	if err := internal.WriteFloat32(w, float32(info.Accuracy())); err != nil {
		return err
	}
	if err := internal.WriteUint32(w, uint32(info.Playcount())); err != nil {
		return err
	}
	if err := internal.WriteUint64(w, min(info.TotalScore(), b504_MaxTotalScore)); err != nil {
		return err
	}
	return internal.WriteUint16(w, uint16(info.Rank()))
}
