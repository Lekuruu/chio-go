package chio

// b613 allows the client to leave channels.

func init() {
	c := GetClient(591).clone(613)
	c.readers[OsuChannelLeave] = b282_ReadBanchoString
	RegisterClient(613, c)
}
