package chio

import "io"

// b20120518 introduced the "ChannelInfoComplete" packet.

func b20120518_Init() {
	c := GetClient(1820).clone(20120518)
	c.writers[BanchoChannelInfoComplete] = b20120518_WriteChannelInfoComplete
	RegisterClient(20120518, c)
}

func b20120518_WriteChannelInfoComplete(c *Client, w io.Writer, _ any) error {
	return writeNilPacket(c, w, BanchoChannelInfoComplete)
}
