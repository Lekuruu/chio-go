package chio

import (
	"bytes"
	"io"

	"github.com/Lekuruu/chio-go/internal"
)

// b558 adds team information for each slot in a multiplayer match.

func init() {
	c := GetClient(535).clone(558)
	c.ProtocolVersion = 4
	c.readers[OsuMatchCreate] = b558_ReadMatch
	c.readers[OsuMatchChangeSettings] = b558_ReadMatch
	c.readers[OsuMatchChangeTeam] = b282_ReadNothing
	c.writers[BanchoMatchUpdate] = writerFor(b558_WriteMatchUpdate)
	c.writers[BanchoMatchNew] = writerFor(b558_WriteMatchNew)
	c.writers[BanchoMatchJoinSuccess] = writerFor(b558_WriteMatchJoinSuccess)
	c.writers[BanchoMatchStart] = writerFor(b558_WriteMatchStart)
	RegisterClient(558, c)
}

/* Readers */

func b558_ReadMatch(c *Client, r io.Reader) (any, error) {
	matchId, err := internal.ReadUint8(r)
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

func b558_WriteMatch(c *Client, w io.Writer, match Match) error {
	match = adjustedMatchView{Match: match, size: c.SlotSize}
	if err := internal.WriteUint8(w, uint8(match.Id())); err != nil {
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

func b558_WriteMatchUpdate(c *Client, w io.Writer, match Match) error {
	if match.Id() > 0xFF {
		// Match IDs greater than 255 are not supported in this client
		// so we just pretend they don't exist :) problem solved
		return nil
	}
	return b558_WriteMatchPacket(c, w, BanchoMatchUpdate, match)
}

func b558_WriteMatchNew(c *Client, w io.Writer, match Match) error {
	if match.Id() > 0xFF {
		// Match IDs greater than 255 are not supported in this client
		// so we just pretend they don't exist :) problem solved
		return nil
	}
	return b558_WriteMatchPacket(c, w, BanchoMatchNew, match)
}

func b558_WriteMatchJoinSuccess(c *Client, w io.Writer, match Match) error {
	return b558_WriteMatchPacket(c, w, BanchoMatchJoinSuccess, match)
}

func b558_WriteMatchStart(c *Client, w io.Writer, match Match) error {
	return b558_WriteMatchPacket(c, w, BanchoMatchStart, match)
}

/* Shared match helpers */

func b558_WriteMatchPacket(c *Client, w io.Writer, packetId PacketId, match Match) error {
	var buf bytes.Buffer
	if err := b558_WriteMatch(c, &buf, match); err != nil {
		return err
	}
	return c.packetWriter(c, w, packetId, buf.Bytes())
}
