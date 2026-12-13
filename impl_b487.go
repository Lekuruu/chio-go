package chio

import (
	"cmp"
	"io"
)

// b487 adds support for bancho protocol negotiations.

func b487_Init() {
	c := GetClient(470).clone(487)
	c.writers[BanchoProtocolNegotiation] = writerFor(b487_WriteProtocolNegotiation)
	RegisterClient(487, c)
}

func b487_WriteProtocolNegotiation(c *Client, w io.Writer, version int32) error {
	return writeInt32Packet(c, w, BanchoProtocolNegotiation, cmp.Or(version, int32(c.ProtocolVersion)))
}
