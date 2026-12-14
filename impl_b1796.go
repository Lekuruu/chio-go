package chio

import (
	"bytes"
	"io"

	"github.com/Lekuruu/chio-go/internal"
)

// b1796 changes the way how countries are sent to the client, and increases
// the total amount of match-slots that can be sent (u8 -> u16).

func b1796_Init() {
	c := GetClient(1788).clone(1796)
	c.readers[OsuMatchCreate] = b1796_ReadMatch
	c.readers[OsuMatchChangeSettings] = b1796_ReadMatch
	c.writers[BanchoUserPresence] = writerFor(b1796_WriteUserPresence)
	c.writers[BanchoMatchUpdate] = writerFor(b1796_WriteMatchUpdate)
	c.writers[BanchoMatchNew] = writerFor(b1796_WriteMatchNew)
	c.writers[BanchoMatchJoinSuccess] = writerFor(b1796_WriteMatchJoinSuccess)
	c.writers[BanchoMatchStart] = writerFor(b1796_WriteMatchStart)
	RegisterClient(1796, c)
}

/* Readers */

func b1796_ReadMatch(c *Client, r io.Reader) (any, error) {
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
	mods, err := internal.ReadUint16(r)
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
	if c.ProtocolVersion >= 4 {
		for _, slot := range slots {
			if slot.team, err = internal.ReadUint8(r); err != nil {
				return nil, err
			}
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
		mods:            uint32(mods),
		name:            name,
		password:        password,
		beatmapText:     beatmapText,
		beatmapId:       beatmapId,
		beatmapChecksum: beatmapChecksum,
		slots:           slots,
		hostId:          hostId,
		mode:            mode,
	}
	if c.ProtocolVersion < 3 {
		return match, nil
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

func b1796_WriteUserPresence(c *Client, w io.Writer, info UserInfo) error {
	var buf bytes.Buffer
	internal.WriteInt32(&buf, convertUserId(info))
	internal.WriteString(&buf, info.Name())
	internal.WriteUint8(&buf, AvatarExtensionPng)
	internal.WriteUint8(&buf, uint8(info.Timezone()+24))
	internal.WriteUint8(&buf, info.CountryIndex())
	internal.WriteString(&buf, info.City())
	internal.WriteUint8(&buf, info.Permissions())
	internal.WriteFloat32(&buf, info.Longitude())
	internal.WriteFloat32(&buf, info.Latitude())
	return c.packetWriter(c, w, BanchoUserPresence, buf.Bytes())
}

func b1796_WriteMatch(c *Client, w io.Writer, match Match) error {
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
	if err := internal.WriteUint16(w, uint16(match.Mods())); err != nil {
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
	if c.ProtocolVersion >= 4 {
		for i := range c.SlotSize {
			if err := internal.WriteUint8(w, match.Slot(i).Team()); err != nil {
				return err
			}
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
	if c.ProtocolVersion >= 3 {
		if err := internal.WriteUint8(w, match.ScoringType()); err != nil {
			return err
		}
		if err := internal.WriteUint8(w, match.TeamType()); err != nil {
			return err
		}
	}
	return nil
}

func b1796_WriteMatchUpdate(c *Client, w io.Writer, match Match) error {
	return b1796_WriteMatchPacket(c, w, BanchoMatchUpdate, match)
}

func b1796_WriteMatchNew(c *Client, w io.Writer, match Match) error {
	return b1796_WriteMatchPacket(c, w, BanchoMatchNew, match)
}

func b1796_WriteMatchJoinSuccess(c *Client, w io.Writer, match Match) error {
	return b1796_WriteMatchPacket(c, w, BanchoMatchJoinSuccess, match)
}

func b1796_WriteMatchStart(c *Client, w io.Writer, match Match) error {
	return b1796_WriteMatchPacket(c, w, BanchoMatchStart, match)
}

/* Shared match helpers */

func b1796_WriteMatchPacket(c *Client, w io.Writer, packetId PacketId, match Match) error {
	var buf bytes.Buffer
	if err := b1796_WriteMatch(c, &buf, match); err != nil {
		return err
	}
	return c.packetWriter(c, w, packetId, buf.Bytes())
}
