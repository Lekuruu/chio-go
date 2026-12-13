package chio

import "io"

// b365 adds a level display on the user panel, which has a bug that causes
// the client to crash, when the user has a very high total score.

const b365_MaxTotalScore uint64 = 17705429348

func b365_Init() {
	c := GetClient(354).clone(365)
	c.writers[BanchoHandleOsuUpdate] = writerFor(b365_WriteUserStats)
	c.writers[BanchoUserPresence] = writerFor(b365_WriteUserPresence)
	c.writers[BanchoHandleOsuQuit] = writerFor(b365_WriteUserQuit)
	RegisterClient(365, c)
}

func b365_WriteUserStats(c *Client, w io.Writer, info UserInfo) error {
	return b338_WriteUserStats(c, w, capTotalScore(info, b365_MaxTotalScore))
}

func b365_WriteUserPresence(c *Client, w io.Writer, info UserInfo) error {
	return b338_WriteUserPresence(c, w, capTotalScore(info, b365_MaxTotalScore))
}

func b365_WriteUserQuit(c *Client, w io.Writer, quit userQuit) error {
	quit.info = capTotalScore(quit.info, b365_MaxTotalScore)
	return b338_WriteUserQuit(c, w, quit)
}
