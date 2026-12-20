package chio

import (
	"bytes"
	"io"

	"github.com/Lekuruu/chio-go/internal"
)

// b20130303 adds the actual freemod implementation.

func b20130303_Init() {
	c := GetClient(20130209).clone(20130303)
	c.ProtocolVersion = 17
	c.readers[OsuMatchCreate] = b20130303_ReadMatch
	c.readers[OsuMatchChangeSettings] = b20130303_ReadMatch
	c.readers[OsuMatchChangePassword] = b20130303_ReadMatch
	c.writers[BanchoMatchUpdate] = writerFor(b20130303_WriteMatchUpdate)
	c.writers[BanchoMatchNew] = writerFor(b20130303_WriteMatchNew)
	c.writers[BanchoMatchJoinSuccess] = writerFor(b20130303_WriteMatchJoinSuccess)
	c.writers[BanchoMatchStart] = writerFor(b20130303_WriteMatchStart)
	RegisterClient(20130303, c)
}

/* Readers */

func b20130303_ReadMatch(c *Client, r io.Reader) (any, error) {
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
	mods, err := internal.ReadUint32(r)
	if err != nil {
		return nil, err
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
	scoringType, err := internal.ReadUint8(r)
	if err != nil {
		return nil, err
	}
	teamType, err := internal.ReadUint8(r)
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
		scoringType:     scoringType,
		teamType:        teamType,
	}
	if c.ProtocolVersion >= 16 {
		if match.freemod, err = internal.ReadBoolean(r); err != nil {
			return nil, err
		}
	}
	if match.freemod {
		for _, slot := range slots {
			if slot.mods, err = internal.ReadUint32(r); err != nil {
				return nil, err
			}
		}
	}
	return match, nil
}

/* Writers */

func b20130303_WriteMatch(c *Client, w io.Writer, match Match) error {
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
	if err := internal.WriteUint32(w, match.Mods()); err != nil {
		return err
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
	if c.ProtocolVersion >= 16 {
		if err := internal.WriteBoolean(w, match.Freemod()); err != nil {
			return err
		}
	}
	if match.Freemod() {
		for i := range c.SlotSize {
			if err := internal.WriteUint32(w, match.Slot(i).Mods()); err != nil {
				return err
			}
		}
	}
	return nil
}

func b20130303_WriteMatchUpdate(c *Client, w io.Writer, match Match) error {
	return b20130303_WriteMatchPacket(c, w, BanchoMatchUpdate, match)
}

func b20130303_WriteMatchNew(c *Client, w io.Writer, match Match) error {
	return b20130303_WriteMatchPacket(c, w, BanchoMatchNew, match)
}

func b20130303_WriteMatchJoinSuccess(c *Client, w io.Writer, match Match) error {
	return b20130303_WriteMatchPacket(c, w, BanchoMatchJoinSuccess, match)
}

func b20130303_WriteMatchStart(c *Client, w io.Writer, match Match) error {
	return b20130303_WriteMatchPacket(c, w, BanchoMatchStart, match)
}

func b20130303_WriteMatchPacket(c *Client, w io.Writer, packetId PacketId, match Match) error {
	var buf bytes.Buffer
	if err := b20130303_WriteMatch(c, &buf, match); err != nil {
		return err
	}
	return c.packetWriter(c, w, packetId, buf.Bytes())
}
