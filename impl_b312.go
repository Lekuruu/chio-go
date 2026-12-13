package chio

import (
	"bytes"
	"io"

	"github.com/Lekuruu/chio-go/internal"
)

// b312 adds the match start & score-update packets, as well as the "InProgress"
// boolean inside the match struct.

func init() {
	c := GetClient(298).clone(312)
	c.readers[OsuMatchCreate] = b312_ReadMatch
	c.readers[OsuMatchChangeSettings] = b312_ReadMatch
	c.readers[OsuMatchStart] = b282_ReadNothing
	c.readers[OsuMatchScoreUpdate] = b312_ReadMatchScoreUpdate
	c.readers[OsuMatchComplete] = b282_ReadNothing
	c.writers[BanchoMatchUpdate] = writerFor(b312_WriteMatchUpdate)
	c.writers[BanchoMatchNew] = writerFor(b312_WriteMatchNew)
	c.writers[BanchoMatchJoinSuccess] = writerFor(b312_WriteMatchJoinSuccess)
	c.writers[BanchoMatchStart] = b312_WriteMatchStart
	c.writers[BanchoMatchScoreUpdate] = writerFor(b312_WriteMatchScoreUpdate)
	RegisterClient(312, c)
}

/* Readers */

func b312_ReadMatch(c *Client, r io.Reader) (any, error) {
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
		inProgress:      inProgress,
		matchType:       matchType,
		name:            name,
		beatmapText:     beatmapText,
		beatmapId:       beatmapId,
		beatmapChecksum: beatmapChecksum,
		slots:           slots,
	}, nil
}

func b312_ReadMatchScoreUpdate(_ *Client, r io.Reader) (any, error) {
	return b296_ReadScoreFrame(r)
}

/* Writers */

func b312_WriteMatch(c *Client, w io.Writer, match Match) error {
	match = adjustedMatchView{Match: match, size: c.SlotSize}
	slotsOpen, slotsUsed, slotsReady := b298_MatchSlotBits(c, match)

	if err := internal.WriteUint8(w, uint8(match.Id())); err != nil {
		return err
	}
	if err := internal.WriteBoolean(w, match.InProgress()); err != nil {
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
	for i := range c.SlotSize {
		if slot := match.Slot(i); slotHasPlayer(slot) {
			if err := internal.WriteInt32(w, slot.UserId()); err != nil {
				return err
			}
		}
	}
	return nil
}

func b312_WriteMatchUpdate(c *Client, w io.Writer, match Match) error {
	if match.Id() > 0xFF {
		// Match IDs greater than 255 are not supported in this client
		// so we just pretend they don't exist :) problem solved
		return nil
	}
	return b312_WriteMatchPacket(c, w, BanchoMatchUpdate, match)
}

func b312_WriteMatchNew(c *Client, w io.Writer, match Match) error {
	if match.Id() > 0xFF {
		// Match IDs greater than 255 are not supported in this client
		// so we just pretend they don't exist :) problem solved
		return nil
	}
	return b312_WriteMatchPacket(c, w, BanchoMatchNew, match)
}

func b312_WriteMatchJoinSuccess(c *Client, w io.Writer, match Match) error {
	return b312_WriteMatchPacket(c, w, BanchoMatchJoinSuccess, match)
}

func b312_WriteMatchStart(c *Client, w io.Writer, _ any) error {
	return c.packetWriter(c, w, BanchoMatchStart, nil)
}

func b312_WriteMatchScoreUpdate(c *Client, w io.Writer, frame ScoreFrame) error {
	if int(frame.Id()) >= c.SlotSize {
		// client can't read this score update
		// it doesn't support that many slots
		return nil
	}

	var buf bytes.Buffer
	if err := b296_WriteScoreFrame(&buf, frame); err != nil {
		return err
	}
	return c.packetWriter(c, w, BanchoMatchScoreUpdate, buf.Bytes())
}

/* Shared match helpers */

func b312_WriteMatchPacket(c *Client, w io.Writer, packetId PacketId, match Match) error {
	var buf bytes.Buffer
	if err := b312_WriteMatch(c, &buf, match); err != nil {
		return err
	}
	return c.packetWriter(c, w, packetId, buf.Bytes())
}
