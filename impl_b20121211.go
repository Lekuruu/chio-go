package chio

import "io"

// b20121211 deprecates the lobby user list.

func b20121211_Init() {
	c := GetClient(20121207).clone(20121211)
	c.writers[BanchoLobbyJoin] = writerFor(b20121211_WriteLobbyJoin)
	c.writers[BanchoLobbyPart] = writerFor(b20121211_WriteLobbyPart)
	RegisterClient(20121211, c)
}

func b20121211_WriteLobbyJoin(_ *Client, _ io.Writer, _ int32) error {
	return nil
}

func b20121211_WriteLobbyPart(_ *Client, _ io.Writer, _ int32) error {
	return nil
}
