package chio

import "io"

// b20121023 adds the "ban/silence info" packet, which locks down account
// switching on the client-side, and tells the user how long they are
// banned/silenced for.

func b20121023_Init() {
	c := GetClient(20120818).clone(20121023)
	c.ProtocolVersion = 11
	c.writers[BanchoSilenceInfo] = writerFor(b20121023_WriteSilenceInfo)
	RegisterClient(20121023, c)
}

func b20121023_WriteSilenceInfo(c *Client, w io.Writer, lengthSeconds int32) error {
	// NOTE: If set to "-1", the client will reset the silence info and allow account switching again.
	return writeInt32Packet(c, w, BanchoSilenceInfo, lengthSeconds)
}
