package chio

import (
	"io"

	"github.com/Lekuruu/chio-go/internal"
)

// b20130131 allows users to block private messages from non-friends.

func b20130131_Init() {
	c := GetClient(20130118).clone(20130131)
	c.readers[OsuChangeFriendOnlyDMs] = b20130131_ReadChangeFriendOnlyDMs
	c.writers[BanchoUserDMsBlocked] = writerFor(b20130131_WriteUserDMsBlocked)
	RegisterClient(20130131, c)
}

func b20130131_ReadChangeFriendOnlyDMs(_ *Client, r io.Reader) (any, error) {
	value, err := internal.ReadInt32(r)
	if err != nil {
		return nil, err
	}
	return value == 1, nil
}

func b20130131_WriteUserDMsBlocked(c *Client, w io.Writer, username string) error {
	return b20121225_WriteMessagePacket(c, w, BanchoUserDMsBlocked, &message{
		target:   username,
		senderId: -1,
	})
}
