package chio

import "io"

// b342 adds the multiplayer skip packets.

func b342_Init() {
	c := GetClient(340).clone(342)
	c.readers[OsuMatchSkipRequest] = readNothing
	c.writers[BanchoMatchSkip] = b342_WriteMatchSkip
	RegisterClient(342, c)
}

func b342_WriteMatchSkip(c *Client, w io.Writer, _ any) error {
	return writeNilPacket(c, w, BanchoMatchSkip)
}
