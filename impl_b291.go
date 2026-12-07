package chio

import "io"

// b291 implements the GetAttention & Announce packets.

func init() {
	c := GetClient(282).clone(291)
	c.writers[BanchoGetAttention] = b291_WriteGetAttention
	c.writers[BanchoAnnounce] = writerFor(b291_WriteAnnouncement)
	c.writers[BanchoRestart] = writerFor(b291_WriteRestart)
	RegisterClient(291, c)
}

func b291_WriteGetAttention(c *Client, w io.Writer, _ any) error {
	return c.packetWriter(c, w, BanchoGetAttention, nil)
}

func b291_WriteAnnouncement(c *Client, w io.Writer, message string) error {
	return writeStringPacket(c, w, BanchoAnnounce, message)
}

func b291_WriteRestart(c *Client, w io.Writer, _ int32) error {
	// This is a "backport" of the actual restart packet, that
	// simply announces the server restart to the user
	return c.WriteAnnouncement(w, "Bancho is restarting, please wait...")
}
