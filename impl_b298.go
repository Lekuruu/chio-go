package chio

import (
	"bytes"
	"io"

	"github.com/Lekuruu/chio-go/internal"
)

// b298 adds a (partial) implementation of multiplayer, as well as fellow spectators.

func init() {
	c := GetClient(296).clone(298)
	c.readers[OsuLobbyJoin] = b282_ReadNothing
	c.readers[OsuLobbyPart] = b282_ReadNothing
	c.readers[OsuMatchCreate] = b298_ReadMatch
	c.readers[OsuMatchJoin] = b298_ReadMatchJoin
	c.readers[OsuMatchPart] = b282_ReadNothing
	c.readers[OsuMatchChangeSlot] = b282_ReadBanchoInt
	c.readers[OsuMatchReady] = b282_ReadNothing
	c.readers[OsuMatchLock] = b282_ReadBanchoInt
	c.readers[OsuMatchChangeSettings] = b298_ReadMatch
	c.writers[BanchoMatchUpdate] = writerFor(b298_WriteMatchUpdate)
	c.writers[BanchoMatchNew] = writerFor(b298_WriteMatchNew)
	c.writers[BanchoMatchDisband] = writerFor(b298_WriteMatchDisband)
	c.writers[BanchoLobbyJoin] = writerFor(b298_WriteLobbyJoin)
	c.writers[BanchoLobbyPart] = writerFor(b298_WriteLobbyPart)
	c.writers[BanchoMatchJoinSuccess] = writerFor(b298_WriteMatchJoinSuccess)
	c.writers[BanchoMatchJoinFail] = b298_WriteMatchJoinFail
	c.writers[BanchoFellowSpectatorJoined] = writerFor(b298_WriteFellowSpectatorJoined)
	c.writers[BanchoFellowSpectatorLeft] = writerFor(b298_WriteFellowSpectatorLeft)
	RegisterClient(298, c)
}

/* Readers */

func b298_ReadMatch(c *Client, r io.Reader) (any, error) {
	matchId, err := internal.ReadUint8(r)
	if err != nil {
		return nil, err
	}
	matchType, err := internal.ReadUint8(r)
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
	slots, err := b298_ReadMatchSlots(c, r)
	if err != nil {
		return nil, err
	}
	return &match{
		id:              int32(matchId),
		matchType:       matchType,
		name:            name,
		beatmapText:     beatmapText,
		beatmapId:       beatmapId,
		beatmapChecksum: beatmapChecksum,
		slots:           slots,
	}, nil
}

func b298_ReadMatchJoin(_ *Client, r io.Reader) (any, error) {
	matchId, err := internal.ReadInt32(r)
	if err != nil {
		return nil, err
	}
	return &matchJoin{matchId: matchId}, nil
}

/* Writers */

func b298_WriteMatch(c *Client, w io.Writer, match Match) error {
	match = adjustedMatchView{Match: match, size: c.SlotSize}
	slotsOpen, slotsUsed, slotsReady := b298_MatchSlotBits(c, match)

	if err := internal.WriteUint8(w, uint8(match.Id())); err != nil {
		return err
	}
	if err := internal.WriteUint8(w, match.Type()); err != nil {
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
	if err := internal.WriteBoolList(w, slotsOpen, c.SlotSize); err != nil {
		return err
	}
	if err := internal.WriteBoolList(w, slotsUsed, c.SlotSize); err != nil {
		return err
	}
	if err := internal.WriteBoolList(w, slotsReady, c.SlotSize); err != nil {
		return err
	}
	return b298_WriteMatchSlotUsers(c, w, match)
}

func b298_WriteMatchUpdate(c *Client, w io.Writer, match Match) error {
	if match.Id() > 0xFF {
		// Match IDs greater than 255 are not supported in this client
		// so we just pretend they don't exist :) problem solved
		return nil
	}
	return b298_WriteMatchPacket(c, w, BanchoMatchUpdate, match)
}

func b298_WriteMatchNew(c *Client, w io.Writer, match Match) error {
	if match.Id() > 0xFF {
		// Match IDs greater than 255 are not supported in this client
		// so we just pretend they don't exist :) problem solved
		return nil
	}
	return b298_WriteMatchPacket(c, w, BanchoMatchNew, match)
}

func b298_WriteMatchJoinSuccess(c *Client, w io.Writer, match Match) error {
	return b298_WriteMatchPacket(c, w, BanchoMatchJoinSuccess, match)
}

func b298_WriteMatchJoinFail(c *Client, w io.Writer, _ any) error {
	return c.packetWriter(c, w, BanchoMatchJoinFail, nil)
}

func b298_WriteMatchDisband(c *Client, w io.Writer, matchId int32) error {
	return writeInt32Packet(c, w, BanchoMatchDisband, matchId)
}

func b298_WriteLobbyJoin(c *Client, w io.Writer, userId int32) error {
	return writeInt32Packet(c, w, BanchoLobbyJoin, userId)
}

func b298_WriteLobbyPart(c *Client, w io.Writer, userId int32) error {
	return writeInt32Packet(c, w, BanchoLobbyPart, userId)
}

func b298_WriteFellowSpectatorJoined(c *Client, w io.Writer, userId int32) error {
	return writeInt32Packet(c, w, BanchoFellowSpectatorJoined, userId)
}

func b298_WriteFellowSpectatorLeft(c *Client, w io.Writer, userId int32) error {
	return writeInt32Packet(c, w, BanchoFellowSpectatorLeft, userId)
}

/* Shared match helpers */

func b298_WriteMatchPacket(c *Client, w io.Writer, packetId PacketId, match Match) error {
	var buf bytes.Buffer
	if err := b298_WriteMatch(c, &buf, match); err != nil {
		return err
	}
	return c.packetWriter(c, w, packetId, buf.Bytes())
}

func b298_MatchSlotBits(c *Client, match Match) (open, used, ready []bool) {
	// TODO: Store the 3 slot masks directly as bytes instead of allocating 3 bool slices
	open = make([]bool, c.SlotSize)
	used = make([]bool, c.SlotSize)
	ready = make([]bool, c.SlotSize)

	for i := range c.SlotSize {
		open[i] = match.Slot(i).Status() == SlotStatusOpen
		used[i] = slotHasPlayer(match.Slot(i))
		ready[i] = match.Slot(i).Status() == SlotStatusReady
	}

	return open, used, ready
}

func b298_WriteMatchSlotUsers(c *Client, w io.Writer, match Match) error {
	for i := range c.SlotSize {
		if slot := match.Slot(i); slotHasPlayer(slot) {
			if err := internal.WriteInt32(w, slot.UserId()); err != nil {
				return err
			}
		}
	}
	return nil
}

func b298_ReadMatchSlots(c *Client, r io.Reader) ([]*matchSlot, error) {
	open, err := internal.ReadBoolList(r, c.SlotSize)
	if err != nil {
		return nil, err
	}
	used, err := internal.ReadBoolList(r, c.SlotSize)
	if err != nil {
		return nil, err
	}
	ready, err := internal.ReadBoolList(r, c.SlotSize)
	if err != nil {
		return nil, err
	}
	slots := make([]*matchSlot, c.SlotSize)

	for i := range slots {
		slot := &matchSlot{status: SlotStatusLocked}
		if open[i] {
			slot.status = SlotStatusOpen
		}
		if used[i] {
			slot.status = SlotStatusNotReady
		}
		if ready[i] {
			slot.status = SlotStatusReady
		}
		if slotHasPlayer(slot) {
			if slot.userId, err = internal.ReadInt32(r); err != nil {
				return nil, err
			}
		}
		slots[i] = slot
	}
	return slots, nil
}
