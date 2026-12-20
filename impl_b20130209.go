package chio

import "io"

// b20130209 adds the target silenced packet, which informs
// the client, that a user has been silenced.

func b20130209_Init() {
	c := GetClient(20130131).clone(20130209)
	c.writers[BanchoTargetIsSilenced] = writerFor(b20130209_WriteTargetIsSilenced)
	RegisterClient(20130209, c)
}

func b20130209_WriteTargetIsSilenced(c *Client, w io.Writer, username string) error {
	return b20121225_WriteMessagePacket(c, w, BanchoTargetIsSilenced, &message{
		target:   username,
		senderId: -1,
	})
}
