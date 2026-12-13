package chio

// b613 allows the client to leave channels.

func b613_Init() {
	c := GetClient(591).clone(613)
	c.readers[OsuChannelLeave] = readBanchoString
	RegisterClient(613, c)
}
