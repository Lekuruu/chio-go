package chio

import "io"

// b20140716 sends the restriction status to the client.

func b20140716_Init() {
	c := GetClient(20140528).clone(20140716)
	c.writers[BanchoAccountRestricted] = b20140716_WriteAccountRestricted
	RegisterClient(20140716, c)
}

func b20140716_WriteAccountRestricted(c *Client, w io.Writer, _ any) error {
	return writeNilPacket(c, w, BanchoAccountRestricted)
}
