package chio

// b20140528 allows for 16-player multiplayer matches,
// if the protocol version is set to 19 or higher.

func b20140528_Init() {
	c := GetClient(20130801).clone(20140528)
	c.ProtocolVersion = 19
	c.SlotSize = 16
	RegisterClient(20140528, c)
}

// TODO: set slot size back to 8 if protocol version was lowered
