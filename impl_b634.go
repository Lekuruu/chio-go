package chio

import "io"

// b634 adds the monitor & player update request packets.

func b634_Init() {
	c := GetClient(613).clone(634)
	c.readers[OsuReceiveUpdates] = readBanchoInt
	c.writers[BanchoMonitor] = b634_WriteMonitor
	RegisterClient(634, c)
}

func b634_WriteMonitor(c *Client, w io.Writer, _ any) error {
	return writeNilPacket(c, w, BanchoMonitor)
}
