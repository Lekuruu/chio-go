package chio

import (
	"io"
	"time"
)

// b20130604 allows for forced bancho server switching,
// after the client was idle for a certain amount of time.

func b20130604_Init() {
	c := GetClient(20130509).clone(20130604)
	c.writers[BanchoSwitchServer] = writerFor(b20130604_WriteSwitchServer)
	RegisterClient(20130604, c)
}

func b20130604_WriteSwitchServer(c *Client, w io.Writer, requiredIdleTime time.Duration) error {
	return writeInt32Packet(c, w, BanchoSwitchServer, int32(requiredIdleTime/time.Second))
}
