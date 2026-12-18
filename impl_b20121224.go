package chio

import (
	"bytes"
	"io"

	"github.com/Lekuruu/chio-go/internal"
)

// b20121224 deprecates the irc quit packet, in favor of a unified quit packet.
// Additionally, it changes the way how user presences are sent to the client,
// when the client first joins the server, to reduce bandwidth usage.

func b20121224_Init() {
	c := GetClient(20121221).clone(20121224)
	c.readers[OsuPresenceRequest] = b20121224_ReadPresenceRequest
	c.readers[OsuPresenceRequestAll] = readNothing
	c.writers[BanchoHandleOsuQuit] = writerFor(b20121224_WriteUserQuit)
	c.writers[BanchoUserPresenceBundle] = writerFor(b20121224_WriteUserPresenceBundle)
	c.writers[BanchoUserPresenceSingle] = writerFor(b20121224_WriteUserPresenceSingle)
	RegisterClient(20121224, c)
}

/* Readers */

func b20121224_ReadPresenceRequest(_ *Client, r io.Reader) (any, error) {
	return internal.ReadIntList16(r)
}

/* Writers */

func b20121224_WriteUserQuit(c *Client, w io.Writer, quit userQuit) error {
	var buf bytes.Buffer
	internal.WriteInt32(&buf, quit.info.Id())
	internal.WriteUint8(&buf, quit.state)
	return c.packetWriter(c, w, BanchoHandleOsuQuit, buf.Bytes())
}

func b20121224_WriteUserPresenceBundle(c *Client, w io.Writer, infos UserInfoList) error {
	userIds := make([]int32, infos.UserCount())
	for i := range userIds {
		userIds[i] = infos.User(i).Id()
	}

	var buf bytes.Buffer
	if err := internal.WriteIntList16(&buf, userIds); err != nil {
		return err
	}
	return c.packetWriter(c, w, BanchoUserPresenceBundle, buf.Bytes())
}

func b20121224_WriteUserPresenceSingle(c *Client, w io.Writer, info UserInfo) error {
	return writeInt32Packet(c, w, BanchoUserPresenceSingle, info.Id())
}
