package chio

import (
	"bytes"
	"io"

	"github.com/Lekuruu/chio-go/internal"
)

// b659 fixes the level overflow bug from b365.

func b659_Init() {
	c := GetClient(634).clone(659)
	c.writers[BanchoHandleOsuUpdate] = writerFor(b659_WriteUserStats)
	c.writers[BanchoUserPresence] = writerFor(b659_WriteUserPresence)
	c.writers[BanchoHandleOsuQuit] = writerFor(b659_WriteUserQuit)
	RegisterClient(659, c)
}

/* Writers */

func b659_WriteUserStats(c *Client, w io.Writer, info UserInfo) error {
	if info.IsIrc() {
		return writeStringPacket(c, w, BanchoHandleIrcJoin, info.Name())
	}

	var buf bytes.Buffer
	if err := b659_WriteStats(&buf, info); err != nil {
		return err
	}
	return c.packetWriter(c, w, BanchoHandleOsuUpdate, buf.Bytes())
}

func b659_WriteUserPresence(c *Client, w io.Writer, info UserInfo) error {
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
	internal.WriteUint16(&buf, uint16(info.Rank()))
	internal.WriteString(&buf, info.Name())
	internal.WriteString(&buf, formatAvatarFilename(info))
	internal.WriteUint8(&buf, uint8(info.Timezone()+24))
	internal.WriteString(&buf, presenceLocation(info))
	internal.WriteUint8(&buf, info.Permissions())
	return c.packetWriter(c, w, BanchoHandleOsuUpdate, buf.Bytes())
}

func b659_WriteUserQuit(c *Client, w io.Writer, quit userQuit) error {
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
	if err := b659_WriteStats(&buf, quit.info); err != nil {
		return err
	}
	return c.packetWriter(c, w, BanchoHandleOsuQuit, buf.Bytes())
}

/* Shared writers */

func b659_WriteStats(w io.Writer, info UserInfo) error {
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
	if err := internal.WriteUint64(w, info.TotalScore()); err != nil {
		return err
	}
	return internal.WriteUint16(w, uint16(info.Rank()))
}
