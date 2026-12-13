package chio

import (
	"bytes"
	"io"

	"github.com/Lekuruu/chio-go/internal"
)

// b470 adds support for multiple game modes in multiplayer matches.

func b470_Init() {
	c := GetClient(452).clone(470)
	c.readers[OsuMatchCreate] = b470_ReadMatch
	c.readers[OsuMatchChangeSettings] = b470_ReadMatch
	c.writers[BanchoMatchUpdate] = writerFor(b470_WriteMatchUpdate)
	c.writers[BanchoMatchNew] = writerFor(b470_WriteMatchNew)
	c.writers[BanchoMatchJoinSuccess] = writerFor(b470_WriteMatchJoinSuccess)
	c.writers[BanchoMatchStart] = writerFor(b470_WriteMatchStart)
	RegisterClient(470, c)
}

/* Readers */

func b470_ReadMatch(c *Client, r io.Reader) (any, error) {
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
	slots, err := b334_ReadMatchStatusSlots(c, r)
	if err != nil {
		return nil, err
	}
	hostId, err := internal.ReadInt32(r)
	if err != nil {
		return nil, err
	}
	mode, err := internal.ReadUint8(r)
	if err != nil {
		return nil, err
	}
	return &match{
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
	}, nil
}

/* Writers */

func b470_WriteMatch(c *Client, w io.Writer, match Match) error {
	if err := b402_WriteMatch(c, w, match); err != nil {
		return err
	}
	return internal.WriteUint8(w, match.Mode())
}

func b470_WriteMatchUpdate(c *Client, w io.Writer, match Match) error {
	if match.Id() > 0xFF {
		// Match IDs greater than 255 are not supported in this client
		// so we just pretend they don't exist :) problem solved
		return nil
	}
	return b470_WriteMatchPacket(c, w, BanchoMatchUpdate, match)
}

func b470_WriteMatchNew(c *Client, w io.Writer, match Match) error {
	if match.Id() > 0xFF {
		// Match IDs greater than 255 are not supported in this client
		// so we just pretend they don't exist :) problem solved
		return nil
	}
	return b470_WriteMatchPacket(c, w, BanchoMatchNew, match)
}

func b470_WriteMatchJoinSuccess(c *Client, w io.Writer, match Match) error {
	return b470_WriteMatchPacket(c, w, BanchoMatchJoinSuccess, match)
}

func b470_WriteMatchStart(c *Client, w io.Writer, match Match) error {
	return b470_WriteMatchPacket(c, w, BanchoMatchStart, match)
}

/* Shared match helpers */

func b470_WriteMatchPacket(c *Client, w io.Writer, packetId PacketId, match Match) error {
	var buf bytes.Buffer
	if err := b470_WriteMatch(c, &buf, match); err != nil {
		return err
	}
	return c.packetWriter(c, w, packetId, buf.Bytes())
}
