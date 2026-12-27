package chio

import (
	"bytes"
	"io"

	"github.com/Lekuruu/chio-go/internal"
)

// b1788 includes probably the largest amount of changes to the bancho protocol overall.
//   - bUserStats split up into Presence & Stats
//   - Server no longer needs to send bUserStats to clients, instead the client
//     requests it themselves
//   - The `count` datatype for bListInt got changed into a signed 16-bit integer
//   - The user status no longer contains a boolean for updates
//   - IrcJoin packet is now deprecated, in favor of user IDs being negative if
//     they are IRC users
//   - The restart packet got introduced, which informs the client that bancho is
//     restarting
//   - The exit packet now contains a boolean, which indicates if the client is
//     exiting because of an update

func b1788_Init() {
	c := GetClient(1600).clone(1788)
	c.ProtocolVersion = 6
	c.inputIdNormalizer = b1788_ConvertInputPacketId
	c.outputIdNormalizer = b1788_ConvertOutputPacketId
	c.readers[OsuSendUserStatus] = b1788_ReadStatus
	c.readers[OsuUserStatsRequest] = b1788_ReadUserStatsRequest
	c.readers[OsuExit] = b1788_ReadExit
	c.writers[BanchoHandleOsuUpdate] = writerFor(b1788_WriteUserStats)
	c.writers[BanchoUserPresence] = writerFor(b1788_WriteUserPresence)
	c.writers[BanchoHandleOsuQuit] = writerFor(b1788_WriteUserQuit)
	c.writers[BanchoFriendsList] = writerFor(b1788_WriteFriendsList)
	c.writers[BanchoRestart] = writerFor(b1788_WriteRestart)
	RegisterClient(1788, c)
}

func b1788_ConvertInputPacketId(packetId uint16) PacketId {
	return PacketId(packetId)
}

func b1788_ConvertOutputPacketId(packetId PacketId) uint16 {
	return uint16(packetId)
}

/* Readers */

func b1788_ReadStatus(_ *Client, r io.Reader) (any, error) {
	status := &userStatus{}
	var err error
	if status.action, err = internal.ReadUint8(r); err != nil {
		return nil, err
	}
	if status.text, err = internal.ReadString(r); err != nil {
		return nil, err
	}
	if status.beatmapChecksum, err = internal.ReadString(r); err != nil {
		return nil, err
	}
	mods, err := internal.ReadUint16(r)
	if err != nil {
		return nil, err
	}
	status.mods = uint32(mods)
	if status.mode, err = internal.ReadUint8(r); err != nil {
		return nil, err
	}
	if status.beatmapId, err = internal.ReadInt32(r); err != nil {
		return nil, err
	}
	return status, nil
}

func b1788_ReadUserStatsRequest(_ *Client, r io.Reader) (any, error) {
	return internal.ReadIntList16(r)
}

func b1788_ReadExit(_ *Client, r io.Reader) (any, error) {
	value, err := internal.ReadInt32(r)
	if err != nil {
		return nil, err
	}
	return value == 1, nil
}

/* Writers */

func b1788_WriteUserStats(c *Client, w io.Writer, info UserInfo) error {
	var buf bytes.Buffer
	if err := b1788_WriteStats(&buf, info); err != nil {
		return err
	}
	return c.packetWriter(c, w, BanchoHandleOsuUpdate, buf.Bytes())
}

func b1788_WriteUserPresence(c *Client, w io.Writer, info UserInfo) error {
	var buf bytes.Buffer
	internal.WriteInt32(&buf, convertUserId(info))
	internal.WriteString(&buf, info.Name())
	internal.WriteUint8(&buf, AvatarExtensionPng)
	internal.WriteUint8(&buf, uint8(info.Timezone()+24))
	internal.WriteString(&buf, presenceLocation(info))
	internal.WriteUint8(&buf, info.Permissions())
	internal.WriteFloat32(&buf, info.Longitude())
	internal.WriteFloat32(&buf, info.Latitude())
	return c.packetWriter(c, w, BanchoUserPresence, buf.Bytes())
}

func b1788_WriteUserQuit(c *Client, w io.Writer, quit userQuit) error {
	if quit.info.IsIrc() {
		if quit.state == QuitStateIrcRemaining {
			return nil
		}
		return writeStringPacket(c, w, BanchoHandleIrcQuit, quit.info.Name())
	}
	if quit.state == QuitStateOsuRemaining {
		return nil
	}

	return writeInt32Packet(c, w, BanchoHandleOsuQuit, quit.info.Id())
}

func b1788_WriteFriendsList(c *Client, w io.Writer, userIds []int32) error {
	var buf bytes.Buffer
	if err := internal.WriteIntList16(&buf, userIds); err != nil {
		return err
	}
	return c.packetWriter(c, w, BanchoFriendsList, buf.Bytes())
}

func b1788_WriteRestart(c *Client, w io.Writer, retryMs int32) error {
	return writeInt32Packet(c, w, BanchoRestart, retryMs)
}

/* Shared writers */

func b1788_WriteStats(w io.Writer, info UserInfo) error {
	if err := internal.WriteInt32(w, info.Id()); err != nil {
		return err
	}
	if err := b1788_WriteStatus(w, info); err != nil {
		return err
	}
	if err := internal.WriteUint64(w, info.RankedScore()); err != nil {
		return err
	}
	if err := internal.WriteFloat32(w, float32(info.Accuracy())); err != nil {
		return err
	}
	if err := internal.WriteUint32(w, uint32(info.Playcount())); err != nil {
		return err
	}
	if err := internal.WriteUint64(w, info.TotalScore()); err != nil {
		return err
	}
	return internal.WriteInt32(w, info.Rank())
}

func b1788_WriteStatus(w io.Writer, status UserStatus) error {
	if err := internal.WriteUint8(w, status.Action()); err != nil {
		return err
	}
	if err := internal.WriteString(w, status.Text()); err != nil {
		return err
	}
	if err := internal.WriteString(w, status.BeatmapChecksum()); err != nil {
		return err
	}
	if err := internal.WriteUint16(w, uint16(status.Mods())); err != nil {
		return err
	}
	if err := internal.WriteUint8(w, status.Mode()); err != nil {
		return err
	}
	return internal.WriteInt32(w, status.BeatmapId())
}
