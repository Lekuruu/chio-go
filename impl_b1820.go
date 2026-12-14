package chio

import "io"

// b1820 adds the image url to the title update packet.

func b1820_Init() {
	c := GetClient(1817).clone(1820)
	c.writers[BanchoTitleUpdate] = writerFor(b1820_WriteTitleUpdate)
	RegisterClient(1820, c)
}

func b1820_WriteTitleUpdate(c *Client, w io.Writer, update titleUpdate) error {
	if update.imageUrl == "" {
		return nil // TODO: check if sending an empty string would reset the icon
	}
	return writeStringPacket(c, w, BanchoTitleUpdate, update.imageUrl)
}
