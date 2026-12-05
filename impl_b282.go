package chio

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"io"
	"math"

	"github.com/Lekuruu/chio-go/internal"
)

// b282 is the initial implementation of the bancho protocol.
// Every following version will be based on it.

func init() {
	RegisterClient(282, &Client{
		Version:            282,
		SlotSize:           8,
		packetReader:       b282_ReadPacket,
		packetWriter:       b282_WritePacket,
		inputIdNormalizer:  b282_ConvertInputPacketId,
		outputIdNormalizer: b282_ConvertOutputPacketId,
		readers: map[PacketId]readerFunc{
			OsuSendUserStatus:      b282_ReadStatus,
			OsuSendIrcMessage:      b282_ReadMessage,
			OsuExit:                b282_ReadNothing,
			OsuRequestStatusUpdate: b282_ReadNothing,
			OsuPong:                b282_ReadNothing,
			OsuStartSpectating:     b282_ReadBanchoInt,
			OsuStopSpectating:      b282_ReadNothing,
			OsuSpectateFrames:      b282_ReadFrameBundle,
			OsuErrorReport:         b282_ReadBanchoString,
			OsuCantSpectate:        b282_ReadNothing,
		},
		writers: map[PacketId]writerFunc[any]{
			BanchoLoginReply:              writerFor(b282_WriteLoginReply),
			BanchoSendMessage:             writerFor(b282_WriteMessage),
			BanchoPing:                    b282_WritePing,
			BanchoHandleIrcChangeUsername: writerFor(b282_WriteIrcChangeUsername),
			BanchoHandleOsuUpdate:         writerFor(b282_WriteUserStats),
			BanchoHandleOsuQuit:           writerFor(b282_WriteUserQuit),
			BanchoSpectatorJoined:         writerFor(b282_WriteSpectatorJoined),
			BanchoSpectatorLeft:           writerFor(b282_WriteSpectatorLeft),
			BanchoSpectateFrames:          writerFor(b282_WriteSpectateFrames),
			BanchoVersionUpdate:           b282_WriteVersionUpdate,
			BanchoSpectatorCantSpectate:   writerFor(b282_WriteSpectatorCantSpectate),
			BanchoUserPresence:            writerFor(b282_WriteUserPresence),
			BanchoUserPresenceSingle:      writerFor(b282_WriteUserPresenceSingle),
			BanchoUserPresenceBundle:      writerFor(b282_WriteUserPresenceBundle),
		},
	})
}

/* Header Reader / Writer */

func b282_ReadPacket(c *Client, r io.Reader) (*BanchoPacket, error) {
	rawId, err := internal.ReadUint16(r)
	if err != nil {
		return nil, err
	}
	// the packet ID enum is not consistent across versions
	// so we need to convert, or rather "normalize" the IDs
	id := c.inputIdNormalizer(rawId)

	length, err := internal.ReadUint32(r)
	if err != nil {
		return nil, err
	}
	if length > MaxPacketSize {
		return nil, fmt.Errorf("packet %d body too large: %d bytes", id, length)
	}

	compressed := make([]byte, length)
	if _, err := io.ReadFull(r, compressed); err != nil {
		return nil, err
	}

	decode, ok := c.readers[id]
	if !ok {
		return nil, fmt.Errorf("client %d does not implement packet %d", c.Version, id)
	}

	data, err := internal.DecompressData(compressed, MaxPacketSize)
	if err != nil {
		return nil, err
	}

	value, err := decode(c, bytes.NewReader(data))
	if err != nil {
		return nil, err
	}

	return &BanchoPacket{Id: id, Data: value}, nil
}

func b282_WritePacket(c *Client, w io.Writer, packetId PacketId, data []byte) error {
	if len(data) > MaxPacketSize {
		return fmt.Errorf("packet %d body too large: %d bytes", packetId, len(data))
	}

	compressed, err := internal.CompressData(data)
	if err != nil {
		return err
	}
	if len(compressed) > MaxPacketSize {
		return fmt.Errorf("packet %d compressed body too large: %d bytes", packetId, len(compressed))
	}

	frame := make([]byte, 6+len(compressed))
	binary.LittleEndian.PutUint16(frame, c.outputIdNormalizer(packetId))
	binary.LittleEndian.PutUint32(frame[2:], uint32(len(compressed)))
	copy(frame[6:], compressed)

	n, err := w.Write(frame)
	if err == nil && n != len(frame) {
		return io.ErrShortWrite
	}

	return err
}

func b282_ConvertInputPacketId(packetId uint16) PacketId {
	if packetId == 11 {
		// "IrcJoin" packet
		return BanchoHandleIrcJoin
	}
	if packetId > 11 && packetId <= 45 {
		packetId--
	}
	if packetId > 50 {
		packetId--
	}
	return PacketId(packetId)
}

func b282_ConvertOutputPacketId(packetId PacketId) uint16 {
	if packetId == BanchoHandleIrcJoin {
		// "IrcJoin" packet
		return 11
	}
	if packetId >= 11 && packetId < 45 {
		return uint16(packetId + 1)
	}
	if packetId > 50 {
		return uint16(packetId + 1)
	}
	return uint16(packetId)
}

/* Readers */

func b282_ReadNothing(_ *Client, _ io.Reader) (any, error) { return nil, nil }

func b282_ReadBanchoInt(_ *Client, r io.Reader) (any, error) { return internal.ReadInt32(r) }

func b282_ReadBanchoString(_ *Client, r io.Reader) (any, error) { return internal.ReadString(r) }

func b282_ReadStatus(_ *Client, r io.Reader) (any, error) {
	action, err := internal.ReadUint8(r)
	if err != nil {
		return nil, err
	}
	status := &userStatus{action: action}
	if action == StatusUnknown {
		return status, nil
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
	return status, nil
}

func b282_ReadMessage(_ *Client, r io.Reader) (any, error) {
	content, err := internal.ReadString(r)
	if err != nil {
		return nil, err
	}
	// Private messages & channels are not implemented in this version
	return &message{content: content, target: "#osu"}, nil
}

func b282_ReadFrameBundle(c *Client, r io.Reader) (any, error) {
	frames, action, err := b282_ReadReplayFrames(c, r)
	if err != nil {
		return nil, err
	}
	return &replayFrameBundle{frames: frames, action: action}, nil
}

func b282_ReadReplayFrames(c *Client, r io.Reader) ([]ReplayFrame, uint8, error) {
	count, err := internal.ReadUint16(r)
	if err != nil {
		return nil, 0, err
	}
	length, err := internal.ValidateReadLength(r, uint64(count), 14)
	if err != nil {
		return nil, 0, err
	}

	frames := make([]ReplayFrame, length)
	for i := range frames {
		if frames[i], err = b282_ReadReplayFrame(c, r); err != nil {
			return nil, 0, err
		}
	}

	action, err := internal.ReadUint8(r)
	if err != nil {
		return nil, 0, err
	}
	return frames, action, nil
}

func b282_ReadReplayFrame(_ *Client, r io.Reader) (ReplayFrame, error) {
	mouseLeft, err := internal.ReadBoolean(r)
	if err != nil {
		return nil, err
	}
	mouseRight, err := internal.ReadBoolean(r)
	if err != nil {
		return nil, err
	}
	frame := &replayFrame{}
	if frame.mouseX, err = internal.ReadFloat32(r); err != nil {
		return nil, err
	}
	if frame.mouseY, err = internal.ReadFloat32(r); err != nil {
		return nil, err
	}
	if frame.time, err = internal.ReadInt32(r); err != nil {
		return nil, err
	}
	if mouseLeft {
		frame.buttonState |= ButtonStateLeft1
	}
	if mouseRight {
		frame.buttonState |= ButtonStateRight1
	}
	return frame, nil
}

/* Writers */

func b282_WriteLoginReply(c *Client, w io.Writer, reply int32) error {
	return writeInt32Packet(c, w, BanchoLoginReply, reply)
}

func b282_WritePing(c *Client, w io.Writer, _ any) error {
	return c.packetWriter(c, w, BanchoPing, nil)
}

func b282_WriteMessage(c *Client, w io.Writer, message Message) error {
	if message.Target() != "#osu" {
		// Private messages & channels are not implemented in this version
		return nil
	}
	var buf bytes.Buffer
	internal.WriteString(&buf, message.Sender())
	internal.WriteString(&buf, message.Content())
	return c.packetWriter(c, w, BanchoSendMessage, buf.Bytes())
}

func b282_WriteIrcChangeUsername(c *Client, w io.Writer, change ircUsernameChange) error {
	return writeStringPacket(c, w, BanchoHandleIrcChangeUsername, change.oldName+">>>>"+change.newName)
}

func b282_WriteUserStats(c *Client, w io.Writer, info UserInfo) error {
	if info.IsIrc() {
		return writeStringPacket(c, w, BanchoHandleIrcJoin, info.Name())
	}

	var buf bytes.Buffer
	if err := b282_WriteStats(c, &buf, info); err != nil {
		return err
	}
	return c.packetWriter(c, w, BanchoHandleOsuUpdate, buf.Bytes())
}

func b282_WriteUserQuit(c *Client, w io.Writer, quit UserQuit) error {
	info := quit.Info()
	if info.IsIrc() && quit.QuitState() != QuitStateIrcRemaining {
		return writeStringPacket(c, w, BanchoHandleIrcQuit, info.Name())
	}
	if quit.QuitState() == QuitStateOsuRemaining {
		return nil
	}

	var buf bytes.Buffer
	if err := b282_WriteStats(c, &buf, info); err != nil {
		return err
	}
	return c.packetWriter(c, w, BanchoHandleOsuQuit, buf.Bytes())
}

func b282_WriteSpectatorJoined(c *Client, w io.Writer, userId int32) error {
	return writeInt32Packet(c, w, BanchoSpectatorJoined, userId)
}

func b282_WriteSpectatorLeft(c *Client, w io.Writer, userId int32) error {
	return writeInt32Packet(c, w, BanchoSpectatorLeft, userId)
}

func b282_WriteSpectatorCantSpectate(c *Client, w io.Writer, userId int32) error {
	return writeInt32Packet(c, w, BanchoSpectatorCantSpectate, userId)
}

func b282_WriteSpectateFrames(c *Client, w io.Writer, bundle ReplayFrameBundle) error {
	var buf bytes.Buffer
	if err := b282_WriteReplayFrames(c, &buf, bundle); err != nil {
		return err
	}
	return c.packetWriter(c, w, BanchoSpectateFrames, buf.Bytes())
}

func b282_WriteReplayFrame(_ *Client, w io.Writer, frame ReplayFrame) error {
	leftMouse := frame.ButtonState()&(ButtonStateLeft1|ButtonStateLeft2) != 0
	rightMouse := frame.ButtonState()&(ButtonStateRight1|ButtonStateRight2) != 0

	if err := internal.WriteBoolean(w, leftMouse); err != nil {
		return err
	}
	if err := internal.WriteBoolean(w, rightMouse); err != nil {
		return err
	}
	if err := internal.WriteFloat32(w, frame.MouseX()); err != nil {
		return err
	}
	if err := internal.WriteFloat32(w, frame.MouseY()); err != nil {
		return err
	}
	return internal.WriteInt32(w, frame.Time())
}

func b282_WriteVersionUpdate(c *Client, w io.Writer, _ any) error {
	return c.packetWriter(c, w, BanchoVersionUpdate, nil)
}

// b282 has no dedicated presence packet, so presence falls back to stats

func b282_WriteUserPresence(c *Client, w io.Writer, info UserInfo) error {
	return c.WriteUserStats(w, info)
}

func b282_WriteUserPresenceSingle(c *Client, w io.Writer, info UserInfo) error {
	return c.WriteUserPresence(w, info)
}

func b282_WriteUserPresenceBundle(c *Client, w io.Writer, infos UserInfoList) error {
	for i := range infos.UserCount() {
		if err := c.WriteUserPresenceSingle(w, infos.User(i)); err != nil {
			return err
		}
	}
	return nil
}

/* Shared writers */

func b282_WriteStatus(_ *Client, w io.Writer, status UserStatus) error {
	action := status.Action()

	if status.UpdateStats() {
		// Makes the client reload the user's stats
		// No longer present in later versions
		action = StatusStatsUpdate
	}

	if err := internal.WriteUint8(w, action); err != nil {
		return err
	}
	if action == StatusUnknown {
		return nil
	}
	if err := internal.WriteString(w, status.Text()); err != nil {
		return err
	}
	if err := internal.WriteString(w, status.BeatmapChecksum()); err != nil {
		return err
	}
	return internal.WriteUint16(w, uint16(status.Mods()))
}

func b282_WriteStats(c *Client, w io.Writer, info UserInfo) error {
	if err := internal.WriteInt32(w, info.Id()); err != nil {
		return err
	}
	if err := internal.WriteString(w, info.Name()); err != nil {
		return err
	}
	if err := internal.WriteUint64(w, info.RankedScore()); err != nil {
		return err
	}
	if err := internal.WriteFloat64(w, info.Accuracy()); err != nil {
		return err
	}
	if err := internal.WriteInt32(w, info.Playcount()); err != nil {
		return err
	}
	if err := internal.WriteUint64(w, info.TotalScore()); err != nil {
		return err
	}
	if err := internal.WriteInt32(w, info.Rank()); err != nil {
		return err
	}
	if err := internal.WriteString(w, info.AvatarFilename()); err != nil {
		return err
	}
	if err := b282_WriteStatus(c, w, info); err != nil {
		return err
	}
	if err := internal.WriteUint8(w, uint8(info.Timezone()+24)); err != nil {
		return err
	}
	return internal.WriteString(w, presenceLocation(info))
}

func b282_WriteReplayFrames(c *Client, w io.Writer, bundle ReplayFrameBundle) error {
	count := bundle.FrameCount()
	if count < 0 || count > math.MaxUint16 {
		return fmt.Errorf("invalid replay frame count: %d", count)
	}

	if err := internal.WriteUint16(w, uint16(count)); err != nil {
		return err
	}
	for i := range count {
		if err := b282_WriteReplayFrame(c, w, bundle.Frame(i)); err != nil {
			return err
		}
	}
	return internal.WriteUint8(w, bundle.Action())
}
