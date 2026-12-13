package chio

import (
	"bytes"
	"io"

	"github.com/Lekuruu/chio-go/internal"
)

// b323 changes the structure of user stats and adds the "MatchChangeBeatmap" packet.

func b323_Init() {
	c := GetClient(320).clone(323)
	c.inputIdNormalizer = b323_ConvertInputPacketId
	c.outputIdNormalizer = b323_ConvertOutputPacketId
	c.readers[OsuMatchChangeBeatmap] = b312_ReadMatch
	c.writers[BanchoHandleOsuUpdate] = writerFor(b323_WriteUserStats)
	c.writers[BanchoHandleOsuQuit] = writerFor(b323_WriteUserQuit)
	c.writers[BanchoUserPresence] = writerFor(b323_WriteUserPresence)
	RegisterClient(323, c)
}

/* Packet IDs */

func b323_ConvertInputPacketId(packetId uint16) PacketId {
	if packetId == 11 {
		// "IrcJoin" packet
		return BanchoHandleIrcJoin
	}
	if packetId == 50 {
		// "MatchChangeBeatmap" packet
		return OsuMatchChangeBeatmap
	}
	if packetId > 11 && packetId <= 45 {
		packetId--
	}
	return PacketId(packetId)
}

func b323_ConvertOutputPacketId(packetId PacketId) uint16 {
	if packetId == BanchoHandleIrcJoin {
		// "IrcJoin" packet
		return 11
	}
	if packetId == OsuMatchChangeBeatmap {
		// "MatchChangeBeatmap" packet
		return 50
	}
	if packetId >= 11 && packetId < 45 {
		return uint16(packetId + 1)
	}
	return uint16(packetId)
}

/* Writers */

func b323_WriteUserStats(c *Client, w io.Writer, info UserInfo) error {
	if info.IsIrc() {
		return writeStringPacket(c, w, BanchoHandleIrcJoin, info.Name())
	}

	var buf bytes.Buffer
	if err := b323_WriteStats(&buf, info); err != nil {
		return err
	}
	return c.packetWriter(c, w, BanchoHandleOsuUpdate, buf.Bytes())
}

func b323_WriteUserQuit(c *Client, w io.Writer, quit userQuit) error {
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
	if err := b323_WriteStats(&buf, quit.info); err != nil {
		return err
	}
	return c.packetWriter(c, w, BanchoHandleOsuQuit, buf.Bytes())
}

func b323_WriteUserPresence(c *Client, w io.Writer, info UserInfo) error {
	if info.IsIrc() {
		return writeStringPacket(c, w, BanchoHandleIrcJoin, info.Name())
	}

	// We assume that the client has not seen this user before, so we send two packets:
	// one for the user stats, and one for the "presence"
	view := statusUpdateOverride{
		UserInfo:    info,
		updateStats: true,
	}
	if err := c.WriteUserStats(w, view); err != nil {
		return err
	}

	view.updateStats = false
	return c.WriteUserStats(w, view)
}

/* Shared writers */

func b323_WriteStats(w io.Writer, info UserInfo) error {
	writeStats := info.UpdateStats()

	if err := internal.WriteUint32(w, uint32(info.Id())); err != nil {
		return err
	}
	if err := internal.WriteBoolean(w, writeStats); err != nil {
		return err
	}

	if writeStats {
		if err := internal.WriteString(w, info.Name()); err != nil {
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
		if err := internal.WriteUint64(w, info.TotalScore()); err != nil {
			return err
		}
		if err := internal.WriteInt32(w, info.Rank()); err != nil {
			return err
		}
		if err := internal.WriteString(w, formatAvatarFilename(info)); err != nil {
			return err
		}
		if err := internal.WriteUint8(w, uint8(info.Timezone()+24)); err != nil {
			return err
		}
		if err := internal.WriteString(w, presenceLocation(info)); err != nil {
			return err
		}
	}

	return b282_WriteStatus(w, info)
}
