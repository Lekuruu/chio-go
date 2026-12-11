package chio

import (
	"bytes"
	"io"

	"github.com/Lekuruu/chio-go/internal"
)

// b402 adds support for changing host player slots inside multiplayer matches.
// Before, it would set the host to the topmost player slot.

// TODO: chio does not account for this currently.
// 		 We'd have to swap player slots dyncamically to make the host stuff accurate.
// 		 What a headache...

func init() {
	c := GetClient(388).clone(402)
	c.readers[OsuMatchCreate] = b402_ReadMatch
	c.readers[OsuMatchChangeSettings] = b402_ReadMatch
	c.readers[OsuMatchTransferHost] = b282_ReadBanchoInt
	c.writers[BanchoMatchUpdate] = writerFor(b402_WriteMatchUpdate)
	c.writers[BanchoMatchNew] = writerFor(b402_WriteMatchNew)
	c.writers[BanchoMatchJoinSuccess] = writerFor(b402_WriteMatchJoinSuccess)
	c.writers[BanchoMatchStart] = writerFor(b402_WriteMatchStart)
	RegisterClient(402, c)
}

/* Readers */

func b402_ReadMatch(c *Client, r io.Reader) (any, error) {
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
	}, nil
}

/* Writers */

func b402_WriteMatch(c *Client, w io.Writer, match Match) error {
	if err := b334_WriteMatch(c, w, match); err != nil {
		return err
	}
	return internal.WriteInt32(w, match.HostId())
}

func b402_WriteMatchUpdate(c *Client, w io.Writer, match Match) error {
	if match.Id() > 0xFF {
		// Match IDs greater than 255 are not supported in this client
		// so we just pretend they don't exist :) problem solved
		return nil
	}
	return b402_WriteMatchPacket(c, w, BanchoMatchUpdate, match)
}

func b402_WriteMatchNew(c *Client, w io.Writer, match Match) error {
	if match.Id() > 0xFF {
		// Match IDs greater than 255 are not supported in this client
		// so we just pretend they don't exist :) problem solved
		return nil
	}
	return b402_WriteMatchPacket(c, w, BanchoMatchNew, match)
}

func b402_WriteMatchJoinSuccess(c *Client, w io.Writer, match Match) error {
	return b402_WriteMatchPacket(c, w, BanchoMatchJoinSuccess, match)
}

func b402_WriteMatchStart(c *Client, w io.Writer, match Match) error {
	return b402_WriteMatchPacket(c, w, BanchoMatchStart, match)
}

/* Shared match helpers */

func b402_WriteMatchPacket(c *Client, w io.Writer, packetId PacketId, match Match) error {
	var buf bytes.Buffer
	if err := b402_WriteMatch(c, &buf, match); err != nil {
		return err
	}
	return c.packetWriter(c, w, packetId, buf.Bytes())
}
