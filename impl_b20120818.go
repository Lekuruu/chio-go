package chio

import (
	"bytes"
	"io"

	"github.com/Lekuruu/chio-go/internal"
)

// b20120818 changes the "mods" datatype from s16 to u32.

func b20120818_Init() {
	c := GetClient(20120806).clone(20120818)
	c.ProtocolVersion = 11
	c.readers[OsuSendUserStatus] = b20120818_ReadStatus
	c.readers[OsuMatchCreate] = b20120818_ReadMatch
	c.readers[OsuMatchChangeSettings] = b20120818_ReadMatch
	c.readers[OsuMatchChangePassword] = b20120818_ReadMatch
	c.writers[BanchoHandleOsuUpdate] = writerFor(b20120818_WriteUserStats)
	c.writers[BanchoHandleOsuQuit] = writerFor(b20120818_WriteUserQuit)
	c.writers[BanchoMatchUpdate] = writerFor(b20120818_WriteMatchUpdate)
	c.writers[BanchoMatchNew] = writerFor(b20120818_WriteMatchNew)
	c.writers[BanchoMatchJoinSuccess] = writerFor(b20120818_WriteMatchJoinSuccess)
	c.writers[BanchoMatchStart] = writerFor(b20120818_WriteMatchStart)
	RegisterClient(20120818, c)
}

/* Readers */

func b20120818_ReadStatus(c *Client, r io.Reader) (any, error) {
	status := &userStatus{}
	var err error
	if status.action, err = internal.ReadUint8(r); err != nil {
		return nil, err
	}
	if status.text, err = internal.ReadString(r); err != nil {
		return nil, err
	}
	if status.beatmapChecksum, err = internal.ReadString(r); err != nil {
		return nil, err
	}

	if c.ProtocolVersion >= 11 {
		if status.mods, err = internal.ReadUint32(r); err != nil {
			return nil, err
		}
	} else {
		mods, err := internal.ReadUint16(r)
		if err != nil {
			return nil, err
		}
		status.mods = uint32(mods)
	}

	if status.mode, err = internal.ReadUint8(r); err != nil {
		return nil, err
	}
	if status.beatmapId, err = internal.ReadInt32(r); err != nil {
		return nil, err
	}
	return status, nil
}

func b20120818_ReadMatch(c *Client, r io.Reader) (any, error) {
	matchId, err := internal.ReadUint16(r)
	if err != nil {
		return nil, err
	}
	inProgress, err := internal.ReadBoolean(r)
	if err != nil {
		return nil, err
	}
	matchType, err := internal.ReadUint8(r)
	if err != nil {
		return nil, err
	}

	var mods uint32
	if c.ProtocolVersion >= 11 {
		if mods, err = internal.ReadUint32(r); err != nil {
			return nil, err
		}
	} else {
		shortMods, err := internal.ReadUint16(r)
		if err != nil {
			return nil, err
		}
		mods = uint32(shortMods)
	}

	name, err := internal.ReadString(r)
	if err != nil {
		return nil, err
	}
	password, err := internal.ReadString(r)
	if err != nil {
		return nil, err
	}
	beatmapText, err := internal.ReadString(r)
	if err != nil {
		return nil, err
	}
	beatmapId, err := internal.ReadInt32(r)
	if err != nil {
		return nil, err
	}
	beatmapChecksum, err := internal.ReadString(r)
	if err != nil {
		return nil, err
	}

	slots := make([]*matchSlot, c.SlotSize)
	for i := range slots {
		status, err := internal.ReadUint8(r)
		if err != nil {
			return nil, err
		}
		slots[i] = &matchSlot{status: status}
	}
	for _, slot := range slots {
		if slot.team, err = internal.ReadUint8(r); err != nil {
			return nil, err
		}
	}
	for _, slot := range slots {
		if slotHasPlayer(slot) {
			if slot.userId, err = internal.ReadInt32(r); err != nil {
				return nil, err
			}
		}
	}

	hostId, err := internal.ReadInt32(r)
	if err != nil {
		return nil, err
	}
	mode, err := internal.ReadUint8(r)
	if err != nil {
		return nil, err
	}

	match := &match{
		id:              int32(matchId),
		inProgress:      inProgress,
		matchType:       matchType,
		mods:            mods,
		name:            name,
		password:        password,
		beatmapText:     beatmapText,
		beatmapId:       beatmapId,
		beatmapChecksum: beatmapChecksum,
		slots:           slots,
		hostId:          hostId,
		mode:            mode,
	}
	if match.scoringType, err = internal.ReadUint8(r); err != nil {
		return nil, err
	}
	if match.teamType, err = internal.ReadUint8(r); err != nil {
		return nil, err
	}
	return match, nil
}

/* Writers */

func b20120818_WriteUserStats(c *Client, w io.Writer, info UserInfo) error {
	var buf bytes.Buffer
	if err := b20120818_WriteStats(c, &buf, info); err != nil {
		return err
	}
	return c.packetWriter(c, w, BanchoHandleOsuUpdate, buf.Bytes())
}

func b20120818_WriteUserQuit(c *Client, w io.Writer, quit userQuit) error {
	if quit.info.IsIrc() || quit.state == QuitStateOsuRemaining {
		return nil
	}

	var buf bytes.Buffer
	if err := b20120818_WriteStats(c, &buf, quit.info); err != nil {
		return err
	}
	return c.packetWriter(c, w, BanchoHandleOsuQuit, buf.Bytes())
}

func b20120818_WriteStats(c *Client, w io.Writer, info UserInfo) error {
	if err := internal.WriteInt32(w, info.Id()); err != nil {
		return err
	}
	if err := b20120818_WriteStatus(c, w, info); err != nil {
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
	if c.ProtocolVersion >= 8 {
		return internal.WriteInt16(w, int16(info.PP()))
	}
	return nil
}

func b20120818_WriteMatch(c *Client, w io.Writer, match Match) error {
	match = adjustedMatchView{Match: match, size: c.SlotSize}
	if err := internal.WriteUint16(w, uint16(match.Id())); err != nil {
		return err
	}
	if err := internal.WriteBoolean(w, match.InProgress()); err != nil {
		return err
	}
	if err := internal.WriteUint8(w, match.Type()); err != nil {
		return err
	}

	if c.ProtocolVersion >= 11 {
		if err := internal.WriteUint32(w, match.Mods()); err != nil {
			return err
		}
	} else {
		if err := internal.WriteUint16(w, uint16(match.Mods())); err != nil {
			return err
		}
	}

	if err := internal.WriteString(w, match.Name()); err != nil {
		return err
	}
	if err := internal.WriteString(w, match.Password()); err != nil {
		return err
	}
	if err := internal.WriteString(w, match.BeatmapText()); err != nil {
		return err
	}
	if err := internal.WriteInt32(w, match.BeatmapId()); err != nil {
		return err
	}
	if err := internal.WriteString(w, match.BeatmapChecksum()); err != nil {
		return err
	}

	for i := range c.SlotSize {
		if err := internal.WriteUint8(w, match.Slot(i).Status()); err != nil {
			return err
		}
	}
	for i := range c.SlotSize {
		if err := internal.WriteUint8(w, match.Slot(i).Team()); err != nil {
			return err
		}
	}
	for i := range c.SlotSize {
		if slot := match.Slot(i); slotHasPlayer(slot) {
			if err := internal.WriteInt32(w, slot.UserId()); err != nil {
				return err
			}
		}
	}

	if err := internal.WriteInt32(w, match.HostId()); err != nil {
		return err
	}
	if err := internal.WriteUint8(w, match.Mode()); err != nil {
		return err
	}
	if err := internal.WriteUint8(w, match.ScoringType()); err != nil {
		return err
	}
	if err := internal.WriteUint8(w, match.TeamType()); err != nil {
		return err
	}
	return nil
}

func b20120818_WriteMatchUpdate(c *Client, w io.Writer, match Match) error {
	return b20120818_WriteMatchPacket(c, w, BanchoMatchUpdate, match)
}

func b20120818_WriteMatchNew(c *Client, w io.Writer, match Match) error {
	return b20120818_WriteMatchPacket(c, w, BanchoMatchNew, match)
}

func b20120818_WriteMatchJoinSuccess(c *Client, w io.Writer, match Match) error {
	return b20120818_WriteMatchPacket(c, w, BanchoMatchJoinSuccess, match)
}

func b20120818_WriteMatchStart(c *Client, w io.Writer, match Match) error {
	return b20120818_WriteMatchPacket(c, w, BanchoMatchStart, match)
}

/* Shared match helpers */

func b20120818_WriteMatchPacket(c *Client, w io.Writer, packetId PacketId, match Match) error {
	var buf bytes.Buffer
	if err := b20120818_WriteMatch(c, &buf, match); err != nil {
		return err
	}
	return c.packetWriter(c, w, packetId, buf.Bytes())
}

func b20120818_WriteStatus(c *Client, w io.Writer, status UserStatus) error {
	if err := internal.WriteUint8(w, status.Action()); err != nil {
		return err
	}
	if err := internal.WriteString(w, status.Text()); err != nil {
		return err
	}
	if err := internal.WriteString(w, status.BeatmapChecksum()); err != nil {
		return err
	}

	if c.ProtocolVersion >= 11 {
		if err := internal.WriteUint32(w, status.Mods()); err != nil {
			return err
		}
	} else {
		if err := internal.WriteUint16(w, uint16(status.Mods())); err != nil {
			return err
		}
	}

	if err := internal.WriteUint8(w, status.Mode()); err != nil {
		return err
	}
	return internal.WriteInt32(w, status.BeatmapId())
}
