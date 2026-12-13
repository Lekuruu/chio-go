package chio

import "io"

// b634 adds the monitor & player update request packets.

func init() {
	c := GetClient(613).clone(634)
	c.readers[OsuReceiveUpdates] = b282_ReadBanchoInt
	c.writers[BanchoMonitor] = b634_WriteMonitor
	RegisterClient(634, c)
}

func b634_WriteMonitor(c *Client, w io.Writer, _ any) error {
	return c.packetWriter(c, w, BanchoMonitor, nil)
}
