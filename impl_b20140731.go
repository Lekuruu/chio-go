package chio

import "io"

// b20140731 adds the infamous "Zallius' eyes have awoken" (RTX) packet.

func b20140731_Init() {
	c := GetClient(20140716).clone(20140731)
	c.writers[BanchoRTX] = writerFor(b20140731_WriteRTX)
	RegisterClient(20140731, c)
}

func b20140731_WriteRTX(c *Client, w io.Writer, message string) error {
	return writeStringPacket(c, w, BanchoRTX, message)
}
