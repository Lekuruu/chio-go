package chio

// b1600 adds /away commands.

func b1600_Init() {
	c := GetClient(1365).clone(1600)
	c.readers[OsuSetIrcAwayMessage] = b320_ReadMessage
	RegisterClient(1600, c)
}
