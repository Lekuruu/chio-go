package chio

import "io"

// b20120703 introduces a new packet to change match passwords.

func b20120703_Init() {
	c := GetClient(20120518).clone(20120703)
	c.readers[OsuMatchChangePassword] = b1796_ReadMatch
	c.writers[BanchoMatchChangePassword] = writerFor(b20120703_WriteMatchChangePassword)
	RegisterClient(20120703, c)
}

func b20120703_WriteMatchChangePassword(c *Client, w io.Writer, password string) error {
	return writeStringPacket(c, w, BanchoMatchChangePassword, password)
}
