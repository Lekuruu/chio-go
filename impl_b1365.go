package chio

import "io"

// b1365 now sends "player skipped" messages in multiplayer.

func b1365_Init() {
	c := GetClient(1183).clone(1365)
	c.writers[BanchoMatchPlayerSkipped] = writerFor(b1365_WriteMatchPlayerSkipped)
	RegisterClient(1365, c)
}

func b1365_WriteMatchPlayerSkipped(c *Client, w io.Writer, slotId int32) error {
	if slotId >= int32(c.SlotSize) {
		return nil
	}
	return writeInt32Packet(c, w, BanchoMatchPlayerSkipped, slotId)
}
