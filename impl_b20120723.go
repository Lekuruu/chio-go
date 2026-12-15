package chio

import (
	"bytes"
	"io"

	"github.com/Lekuruu/chio-go/internal"
)

// b20120723 now shows your performance points in-game.

func b20120723_Init() {
	c := GetClient(20120703).clone(20120723)
	c.ProtocolVersion = 8
	c.writers[BanchoHandleOsuUpdate] = writerFor(b20120723_WriteUserStats)
	c.writers[BanchoHandleOsuQuit] = writerFor(b20120723_WriteUserQuit)
	RegisterClient(20120723, c)
}

/* Writers */

func b20120723_WriteUserStats(c *Client, w io.Writer, info UserInfo) error {
	var buf bytes.Buffer
	if err := b20120723_WriteStats(c, &buf, info); err != nil {
		return err
	}
	return c.packetWriter(c, w, BanchoHandleOsuUpdate, buf.Bytes())
}

func b20120723_WriteUserQuit(c *Client, w io.Writer, quit userQuit) error {
	if quit.info.IsIrc() || quit.state == QuitStateOsuRemaining {
		return nil
	}

	var buf bytes.Buffer
	if err := b20120723_WriteStats(c, &buf, quit.info); err != nil {
		return err
	}
	return c.packetWriter(c, w, BanchoHandleOsuQuit, buf.Bytes())
}

/* Shared writers */

func b20120723_WriteStats(c *Client, w io.Writer, info UserInfo) error {
	if err := internal.WriteInt32(w, info.Id()); err != nil {
		return err
	}
	if err := b1788_WriteStatus(w, info); err != nil {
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
