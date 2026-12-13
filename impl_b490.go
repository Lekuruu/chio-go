package chio

import (
	"bytes"
	"io"

	"github.com/Lekuruu/chio-go/internal"
)

// b490 now sends the beatmap ID in user status updates and can
// request a list of set IDs inside the beatmap info request.

func b490_Init() {
	c := GetClient(489).clone(490)
	c.readers[OsuSendUserStatus] = b490_ReadStatus
	c.readers[OsuBeatmapInfoRequest] = b490_ReadBeatmapInfoRequest
	c.writers[BanchoHandleOsuUpdate] = writerFor(b490_WriteUserStats)
	c.writers[BanchoUserPresence] = writerFor(b490_WriteUserPresence)
	c.writers[BanchoHandleOsuQuit] = writerFor(b490_WriteUserQuit)
	RegisterClient(490, c)
}

/* Readers */

func b490_ReadStatus(_ *Client, r io.Reader) (any, error) {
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
		if status.mode, err = internal.ReadUint8(r); err != nil {
			return nil, err
		}
		if status.beatmapId, err = internal.ReadInt32(r); err != nil {
			return nil, err
		}
	}
	return status, nil
}

func b490_ReadBeatmapInfoRequest(_ *Client, r io.Reader) (any, error) {
	filenames, err := internal.ReadStringList32(r)
	if err != nil {
		return nil, err
	}
	ids, err := internal.ReadIntList32(r)
	if err != nil {
		return nil, err
	}
	return &beatmapInfoRequest{filenames: filenames, ids: ids}, nil
}

/* Writers */

func b490_WriteUserStats(c *Client, w io.Writer, info UserInfo) error {
	if info.IsIrc() {
		return writeStringPacket(c, w, BanchoHandleIrcJoin, info.Name())
	}

	var buf bytes.Buffer
	if err := b490_WriteStats(&buf, info); err != nil {
		return err
	}
	return c.packetWriter(c, w, BanchoHandleOsuUpdate, buf.Bytes())
}

func b490_WriteUserPresence(c *Client, w io.Writer, info UserInfo) error {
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
	internal.WriteUint64(&buf, min(info.TotalScore(), b365_MaxTotalScore))
	internal.WriteUint16(&buf, uint16(info.Rank()))
	internal.WriteString(&buf, info.Name())
	internal.WriteString(&buf, formatAvatarFilename(info))
	internal.WriteUint8(&buf, uint8(info.Timezone()+24))
	internal.WriteString(&buf, presenceLocation(info))
	internal.WriteUint8(&buf, info.Permissions())
	return c.packetWriter(c, w, BanchoHandleOsuUpdate, buf.Bytes())
}

func b490_WriteUserQuit(c *Client, w io.Writer, quit userQuit) error {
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
	if err := b490_WriteStats(&buf, quit.info); err != nil {
		return err
	}
	return c.packetWriter(c, w, BanchoHandleOsuQuit, buf.Bytes())
}

/* Shared writers */

func b490_WriteStats(w io.Writer, info UserInfo) error {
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
	if err := internal.WriteUint64(w, min(info.TotalScore(), b365_MaxTotalScore)); err != nil {
		return err
	}
	return internal.WriteUint16(w, uint16(info.Rank()))
}

func b490_WriteStatus(w io.Writer, status UserStatus) error {
	if err := b338_WriteStatus(w, status); err != nil {
		return err
	}
	if err := internal.WriteUint8(w, status.Mode()); err != nil {
		return err
	}
	return internal.WriteInt32(w, status.BeatmapId())
}
