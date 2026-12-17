package chio

import "io"

// b20121221 adds both the image url and redirect url to the title update packet.

func b20121221_Init() {
	c := GetClient(20121212).clone(20121221)
	c.writers[BanchoTitleUpdate] = writerFor(b20121221_WriteTitleUpdate)
	RegisterClient(20121221, c)
}

func b20121221_WriteTitleUpdate(c *Client, w io.Writer, update titleUpdate) error {
	return writeStringPacket(c, w, BanchoTitleUpdate, update.imageUrl+"|"+update.redirectUrl)
}
