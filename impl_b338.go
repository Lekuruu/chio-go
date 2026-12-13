package chio

import (
	"bytes"
	"io"

	"github.com/Lekuruu/chio-go/internal"
)

// b338 changes the structure of statuses & stats.

// TODO: Clamp numeric fields as chio.py does

func b338_Init() {
	c := GetClient(334).clone(338)
	c.readers[OsuSendUserStatus] = b338_ReadStatus
	c.writers[BanchoHandleOsuUpdate] = writerFor(b338_WriteUserStats)
	c.writers[BanchoHandleOsuQuit] = writerFor(b338_WriteUserQuit)
	c.writers[BanchoUserPresence] = writerFor(b338_WriteUserPresence)
	RegisterClient(338, c)
}

/* Readers */

func b338_ReadStatus(_ *Client, r io.Reader) (any, error) {
	action, err := internal.ReadUint8(r)
	if err != nil {
		return nil, err
	}

	status := &userStatus{action: action}
	beatmapUpdate, err := internal.ReadBoolean(r)
	if err != nil {
		return nil, err
	}

	if beatmapUpdate {
		if status.text, err = internal.ReadString(r); err != nil {
			return nil, err
		}
		if status.beatmapChecksum, err = internal.ReadString(r); err != nil {
			return nil, err
		}
		mods, err := internal.ReadUint16(r)
		if err != nil {
			return nil, err
		}
		status.mods = uint32(mods)
	}

	if status.action == StatusIdle && status.beatmapChecksum != "" {
		// There is a bug where the client starts playing but doesn't set the
		// status to "Playing".
		status.action = StatusPlaying
	}
	return status, nil
}

/* Writers */

func b338_WriteUserStats(c *Client, w io.Writer, info UserInfo) error {
	if info.IsIrc() {
		return writeStringPacket(c, w, BanchoHandleIrcJoin, info.Name())
	}

	var buf bytes.Buffer
	if err := b338_WriteStats(&buf, info); err != nil {
		return err
	}
	return c.packetWriter(c, w, BanchoHandleOsuUpdate, buf.Bytes())
}

func b338_WriteUserQuit(c *Client, w io.Writer, quit userQuit) error {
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
	if err := b338_WriteStats(&buf, quit.info); err != nil {
		return err
	}
	return c.packetWriter(c, w, BanchoHandleOsuQuit, buf.Bytes())
}

func b338_WriteUserPresence(c *Client, w io.Writer, info UserInfo) error {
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
	internal.WriteUint64(&buf, info.TotalScore())
	internal.WriteUint16(&buf, uint16(info.Rank()))
	internal.WriteString(&buf, info.Name())
	internal.WriteString(&buf, formatAvatarFilename(info))
	internal.WriteUint8(&buf, uint8(info.Timezone()+24))
	internal.WriteString(&buf, presenceLocation(info))
	return c.packetWriter(c, w, BanchoHandleOsuUpdate, buf.Bytes())
}

/* Shared writers */

func b338_WriteStats(w io.Writer, info UserInfo) error {
	if err := internal.WriteUint32(w, uint32(info.Id())); err != nil {
		return err
	}
	if err := internal.WriteUint8(w, CompletenessStatistics); err != nil {
		return err
	}
	if err := b338_WriteStatus(w, info); err != nil {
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

func b338_WriteStatus(w io.Writer, status UserStatus) error {
	if err := internal.WriteUint8(w, status.Action()); err != nil {
		return err
	}
	if err := internal.WriteBoolean(w, true); err != nil {
		return err
	}
	if err := internal.WriteString(w, status.Text()); err != nil {
		return err
	}
	if err := internal.WriteString(w, status.BeatmapChecksum()); err != nil {
		return err
	}
	return internal.WriteUint16(w, uint16(status.Mods()))
}
