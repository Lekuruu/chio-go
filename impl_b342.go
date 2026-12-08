package chio

import "io"

// b342 adds the multiplayer skip packets.

func init() {
	c := GetClient(340).clone(342)
	c.readers[OsuMatchSkipRequest] = b282_ReadNothing
	c.writers[BanchoMatchSkip] = b342_WriteMatchSkip
	RegisterClient(342, c)
}

func b342_WriteMatchSkip(c *Client, w io.Writer, _ any) error {
	return c.packetWriter(c, w, BanchoMatchSkip, nil)
}
