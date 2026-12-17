package chio

import (
	"fmt"
	"io"
)

// b20121212 adds support for the user silenced
// packet & changes the chat link format.

func b20121212_Init() {
	c := GetClient(20121211).clone(20121212)
	c.formatChatLink = b20121212_FormatChatLink
	c.writers[BanchoUserSilenced] = writerFor(b20121212_WriteUserSilenced)
	RegisterClient(20121212, c)
}

func b20121212_FormatChatLink(text, url string) string {
	return fmt.Sprintf("[%s %s]", url, text)
}

func b20121212_WriteUserSilenced(c *Client, w io.Writer, userId uint32) error {
	return writeInt32Packet(c, w, BanchoUserSilenced, int32(userId))
}
