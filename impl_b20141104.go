package chio

import "io"

// b20141104 allows the client to switch to a tournament server & abort a match.

func b20141104_Init() {
	c := GetClient(20140731).clone(20141104)
	c.writers[BanchoSwitchTournamentServer] = writerFor(b20141104_WriteSwitchTournamentServer)
	c.writers[BanchoMatchAbort] = b20141104_WriteMatchAbort
	RegisterClient(20141104, c)
}

func b20141104_WriteSwitchTournamentServer(c *Client, w io.Writer, server string) error {
	return writeStringPacket(c, w, BanchoSwitchTournamentServer, server)
}

func b20141104_WriteMatchAbort(c *Client, w io.Writer, _ any) error {
	return writeNilPacket(c, w, BanchoMatchAbort)
}

// TODO: Backport "WriteMatchAbort" to older clients
