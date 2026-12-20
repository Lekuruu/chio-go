package chio

import "io"

// b20130801 deprecates the "user is inactive" error, and is now interpreted
// as a "user is banned" error by clients. Chio will try to account for this
// by sending an announce packet with the original message.

const inactiveAccountMessage = "Your account is not yet activated. Please check your email for activation instructions!"

func b20130801_Init() {
	c := GetClient(20130604).clone(20130801)
	c.writers[BanchoLoginReply] = writerFor(b20130801_WriteLoginReply)
	RegisterClient(20130801, c)
}

func b20130801_WriteLoginReply(c *Client, w io.Writer, reply int32) error {
	if reply != UserInactive {
		return writeInt32Packet(c, w, BanchoLoginReply, reply)
	}

	if err := c.WriteAnnouncement(w, inactiveAccountMessage); err != nil {
		return err
	}
	return writeInt32Packet(c, w, BanchoLoginReply, InvalidLogin)
}
