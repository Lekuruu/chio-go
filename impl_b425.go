package chio

import "io"

// b425 adds support for user permissions.

func b425_Init() {
	c := GetClient(402).clone(425)
	c.writers[BanchoLoginPermissions] = writerFor(b425_WriteLoginPermissions)
	RegisterClient(425, c)
}

func b425_WriteLoginPermissions(c *Client, w io.Writer, permissions uint8) error {
	return writeInt32Packet(c, w, BanchoLoginPermissions, int32(permissions))
}
