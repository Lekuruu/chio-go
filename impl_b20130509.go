package chio

import "io"

// b20130509 reworks the updating system, and can now differentiate
// between forced updates and regular updates.

func b20130509_Init() {
	c := GetClient(20130418).clone(20130509)
	c.writers[BanchoVersionUpdateForced] = b20130509_WriteVersionUpdateForced
	RegisterClient(20130509, c)
}

func b20130509_WriteVersionUpdateForced(c *Client, w io.Writer, _ any) error {
	return writeNilPacket(c, w, BanchoVersionUpdateForced)
}
