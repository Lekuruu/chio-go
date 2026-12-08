package chio

import "io"

// b349 adds the channel datatype and packets.

func init() {
	c := GetClient(342).clone(349)
	c.readers[OsuChannelJoin] = b282_ReadBanchoString
	c.writers[BanchoChannelJoinSuccess] = writerFor(b349_WriteChannelJoinSuccess)
	c.writers[BanchoChannelRevoked] = writerFor(b349_WriteChannelRevoked)
	c.writers[BanchoChannelAvailable] = writerFor(b349_WriteChannelAvailable)
	c.writers[BanchoChannelAvailableAutojoin] = writerFor(b349_WriteChannelAvailableAutojoin)
	RegisterClient(349, c)
}

func b349_WriteChannelJoinSuccess(c *Client, w io.Writer, channel string) error {
	return writeStringPacket(c, w, BanchoChannelJoinSuccess, channel)
}

func b349_WriteChannelRevoked(c *Client, w io.Writer, channel string) error {
	return writeStringPacket(c, w, BanchoChannelRevoked, channel)
}

func b349_WriteChannelAvailable(c *Client, w io.Writer, channel Channel) error {
	return writeStringPacket(c, w, BanchoChannelAvailable, channel.Name())
}

func b349_WriteChannelAvailableAutojoin(c *Client, w io.Writer, channel Channel) error {
	return writeStringPacket(c, w, BanchoChannelAvailableAutojoin, channel.Name())
}
