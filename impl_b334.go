package chio

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"io"

	"github.com/Lekuruu/chio-go/internal"
)

// b334 introduces a lot of breaking changes:
//   - Compression boolean inside the packet header
//   - Removal of checksums in score frames
//   - Mods inside the match struct
//   - Packet IDs 50-58

func init() {
	c := GetClient(323).clone(334)
	c.packetReader = b334_ReadPacket
	c.packetWriter = b334_WritePacket
	c.inputIdNormalizer = b334_ConvertInputPacketId
	c.outputIdNormalizer = b334_ConvertOutputPacketId
	c.readers[OsuMatchCreate] = b334_ReadMatch
	c.readers[OsuMatchChangeSettings] = b334_ReadMatch
	c.readers[OsuMatchChangeBeatmap] = b334_ReadMatch
	c.readers[OsuSpectateFrames] = b334_ReadFrameBundle
	c.readers[OsuMatchScoreUpdate] = b334_ReadMatchScoreUpdate
	c.readers[OsuMatchChangeMods] = b334_ReadMatchChangeMods
	c.readers[OsuMatchLoadComplete] = b282_ReadNothing
	c.readers[OsuMatchNoBeatmap] = b282_ReadNothing
	c.readers[OsuMatchNotReady] = b282_ReadNothing
	c.readers[OsuMatchFailed] = b282_ReadNothing
	c.writers[BanchoMatchUpdate] = writerFor(b334_WriteMatchUpdate)
	c.writers[BanchoMatchNew] = writerFor(b334_WriteMatchNew)
	c.writers[BanchoMatchJoinSuccess] = writerFor(b334_WriteMatchJoinSuccess)
	c.writers[BanchoMatchStart] = writerFor(b334_WriteMatchStart)
	c.writers[BanchoMatchScoreUpdate] = writerFor(b334_WriteMatchScoreUpdate)
	c.writers[BanchoSpectateFrames] = writerFor(b334_WriteSpectateFrames)
	c.writers[BanchoMatchTransferHost] = b334_WriteMatchTransferHost
	c.writers[BanchoMatchAllPlayersLoaded] = b334_WriteMatchAllPlayersLoaded
	c.writers[BanchoMatchPlayerFailed] = writerFor(b334_WriteMatchPlayerFailed)
	c.writers[BanchoMatchComplete] = b334_WriteMatchComplete
	RegisterClient(334, c)
}

/* Header reader/writer */

func b334_ReadPacket(c *Client, r io.Reader) (*BanchoPacket, error) {
	rawId, err := internal.ReadUint16(r)
	if err != nil {
		return nil, err
	}

	id := c.inputIdNormalizer(rawId)
	compression, err := internal.ReadBoolean(r)
	if err != nil {
		return nil, err
	}

	length, err := internal.ReadUint32(r)
	if err != nil {
		return nil, err
	}
	if length > MaxPacketSize {
		return nil, fmt.Errorf("packet %d body too large: %d bytes", id, length)
	}

	data := make([]byte, length)
	if _, err := io.ReadFull(r, data); err != nil {
		return nil, err
	}

	reader, ok := c.readers[id]
	if !ok {
		return nil, fmt.Errorf("client %d does not implement packet %d", c.Version, id)
	}

	if compression {
		if data, err = internal.DecompressData(data, MaxPacketSize); err != nil {
			return nil, err
		}
	}

	value, err := reader(c, bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	return &BanchoPacket{Id: id, Data: value}, nil
}

func b334_WritePacket(c *Client, w io.Writer, packetId PacketId, data []byte) error {
	if len(data) > MaxPacketSize {
		return fmt.Errorf("packet %d body too large: %d bytes", packetId, len(data))
	}
	compressionEnabled := len(data) > 150

	if compressionEnabled {
		compressed, err := internal.CompressData(data)
		if err != nil {
			return err
		}
		data = compressed
	}
	if len(data) > MaxPacketSize {
		return fmt.Errorf("packet %d compressed body too large: %d bytes", packetId, len(data))
	}

	buffer := make([]byte, 7+len(data))
	binary.LittleEndian.PutUint16(buffer, c.outputIdNormalizer(packetId))
	if compressionEnabled {
		buffer[2] = 1
	}
	binary.LittleEndian.PutUint32(buffer[3:], uint32(len(data)))
	copy(buffer[7:], data)

	n, err := w.Write(buffer)
	if err == nil && n != len(buffer) {
		return io.ErrShortWrite
	}
	return err
}

func b334_ConvertInputPacketId(packetId uint16) PacketId {
	if packetId == 11 {
		// "IrcJoin" packet
		return BanchoHandleIrcJoin
	}
	if packetId == 51 {
		// "MatchChangeBeatmap" packet
		return OsuMatchChangeBeatmap
	}
	if packetId > 11 {
		packetId--
	}
	if packetId >= 51 {
		packetId--
	}
	return PacketId(packetId)
}

func b334_ConvertOutputPacketId(packetId PacketId) uint16 {
	if packetId == BanchoHandleIrcJoin {
		// "IrcJoin" packet
		return 11
	}
	if packetId == OsuMatchChangeBeatmap {
		// "MatchChangeBeatmap" packet
		return 51
	}
	if packetId >= 11 {
		packetId++
	}
	if packetId >= 51 {
		packetId++
	}
	return uint16(packetId)
}

/* Score frames */

// b334 deprecates the checksum that earlier versions verified client-side

func b334_WriteScoreFrame(w io.Writer, frame ScoreFrame) error {
	if err := internal.WriteInt32(w, frame.Time()); err != nil {
		return err
	}
	if err := internal.WriteUint8(w, frame.Id()); err != nil {
		return err
	}
	if err := internal.WriteUint16(w, frame.Total300()); err != nil {
		return err
	}
	if err := internal.WriteUint16(w, frame.Total100()); err != nil {
		return err
	}
	if err := internal.WriteUint16(w, frame.Total50()); err != nil {
		return err
	}
	if err := internal.WriteUint16(w, frame.TotalGeki()); err != nil {
		return err
	}
	if err := internal.WriteUint16(w, frame.TotalKatu()); err != nil {
		return err
	}
	if err := internal.WriteUint16(w, frame.TotalMiss()); err != nil {
		return err
	}
	if err := internal.WriteUint32(w, frame.TotalScore()); err != nil {
		return err
	}
	if err := internal.WriteUint16(w, frame.MaxCombo()); err != nil {
		return err
	}
	if err := internal.WriteUint16(w, frame.CurrentCombo()); err != nil {
		return err
	}
	if err := internal.WriteBoolean(w, frame.Perfect()); err != nil {
		return err
	}
	if err := internal.WriteUint8(w, frame.Hp()); err != nil {
		return err
	}
	return nil
}

func b334_ReadScoreFrame(r io.Reader) (ScoreFrame, error) {
	frame := &scoreFrame{}
	var err error
	if frame.time, err = internal.ReadInt32(r); err != nil {
		return frame, err
	}
	if frame.id, err = internal.ReadUint8(r); err != nil {
		return frame, err
	}
	if frame.total300, err = internal.ReadUint16(r); err != nil {
		return frame, err
	}
	if frame.total100, err = internal.ReadUint16(r); err != nil {
		return frame, err
	}
	if frame.total50, err = internal.ReadUint16(r); err != nil {
		return frame, err
	}
	if frame.totalGeki, err = internal.ReadUint16(r); err != nil {
		return frame, err
	}
	if frame.totalKatu, err = internal.ReadUint16(r); err != nil {
		return frame, err
	}
	if frame.totalMiss, err = internal.ReadUint16(r); err != nil {
		return frame, err
	}
	if frame.totalScore, err = internal.ReadUint32(r); err != nil {
		return frame, err
	}
	if frame.maxCombo, err = internal.ReadUint16(r); err != nil {
		return frame, err
	}
	if frame.currentCombo, err = internal.ReadUint16(r); err != nil {
		return frame, err
	}
	if frame.perfect, err = internal.ReadBoolean(r); err != nil {
		return frame, err
	}
	if frame.hp, err = internal.ReadUint8(r); err != nil {
		return frame, err
	}
	return frame, nil
}

/* Match */

// b334 adds mods to the match struct & encodes each slot as a single
// status byte instead of the three bool-lists earlier versions used

func b334_WriteMatch(c *Client, w io.Writer, match Match) error {
	match = adjustedMatchView{Match: match, size: c.SlotSize}
	if err := internal.WriteUint8(w, uint8(match.Id())); err != nil {
		return err
	}
	if err := internal.WriteBoolean(w, match.InProgress()); err != nil {
		return err
	}
	if err := internal.WriteUint8(w, match.Type()); err != nil {
		return err
	}
	if err := internal.WriteUint16(w, uint16(match.Mods())); err != nil {
		return err
	}
	if err := internal.WriteString(w, match.Name()); err != nil {
		return err
	}
	if err := internal.WriteString(w, match.BeatmapText()); err != nil {
		return err
	}
	if err := internal.WriteInt32(w, match.BeatmapId()); err != nil {
		return err
	}
	if err := internal.WriteString(w, match.BeatmapChecksum()); err != nil {
		return err
	}

	for i := range c.SlotSize {
		if err := internal.WriteUint8(w, match.Slot(i).Status()); err != nil {
			return err
		}
	}
	for i := range c.SlotSize {
		if slot := match.Slot(i); slotHasPlayer(slot) {
			if err := internal.WriteInt32(w, slot.UserId()); err != nil {
				return err
			}
		}
	}
	return nil
}

func b334_ReadMatch(c *Client, r io.Reader) (any, error) {
	matchId, err := internal.ReadUint8(r)
	if err != nil {
		return nil, err
	}
	inProgress, err := internal.ReadBoolean(r)
	if err != nil {
		return nil, err
	}
	matchType, err := internal.ReadUint8(r)
	if err != nil {
		return nil, err
	}
	mods, err := internal.ReadUint16(r)
	if err != nil {
		return nil, err
	}
	name, err := internal.ReadString(r)
	if err != nil {
		return nil, err
	}
	beatmapText, err := internal.ReadString(r)
	if err != nil {
		return nil, err
	}
	beatmapId, err := internal.ReadInt32(r)
	if err != nil {
		return nil, err
	}
	beatmapChecksum, err := internal.ReadString(r)
	if err != nil {
		return nil, err
	}
	slots, err := b334_ReadMatchStatusSlots(c, r)
	if err != nil {
		return nil, err
	}
	return &match{
		id:              int32(matchId),
		inProgress:      inProgress,
		matchType:       matchType,
		mods:            uint32(mods),
		name:            name,
		beatmapText:     beatmapText,
		beatmapId:       beatmapId,
		beatmapChecksum: beatmapChecksum,
		slots:           slots,
	}, nil
}

func b334_ReadMatchStatusSlots(c *Client, r io.Reader) ([]*matchSlot, error) {
	slots := make([]*matchSlot, c.SlotSize)

	for i := range slots {
		status, err := internal.ReadUint8(r)
		if err != nil {
			return nil, err
		}
		slots[i] = &matchSlot{status: status}
	}
	for _, slot := range slots {
		if slotHasPlayer(slot) {
			userId, err := internal.ReadInt32(r)
			if err != nil {
				return nil, err
			}
			slot.userId = userId
		}
	}
	return slots, nil
}

/* New match packets */

func b334_WriteMatchStart(c *Client, w io.Writer, match Match) error {
	return b334_WriteMatchPacket(c, w, BanchoMatchStart, match)
}

func b334_WriteMatchTransferHost(c *Client, w io.Writer, _ any) error {
	return c.packetWriter(c, w, BanchoMatchTransferHost, nil)
}

func b334_WriteMatchAllPlayersLoaded(c *Client, w io.Writer, _ any) error {
	return c.packetWriter(c, w, BanchoMatchAllPlayersLoaded, nil)
}

func b334_WriteMatchPlayerFailed(c *Client, w io.Writer, slotId uint32) error {
	if slotId >= uint32(c.SlotSize) {
		// client would not be able to read this packet
		// it doesn't support that many slots
		return nil
	}
	return writeInt32Packet(c, w, BanchoMatchPlayerFailed, int32(slotId))
}

func b334_WriteMatchComplete(c *Client, w io.Writer, _ any) error {
	return c.packetWriter(c, w, BanchoMatchComplete, nil)
}

func b334_ReadFrameBundle(c *Client, r io.Reader) (any, error) {
	frames, action, err := b282_ReadReplayFrames(c, r)
	if err != nil {
		return nil, err
	}

	// score frame is optional
	scoreFrame, err := b334_ReadScoreFrame(r)
	if err != nil {
		scoreFrame = nil
	}
	return &replayFrameBundle{frames: frames, action: action, frame: scoreFrame}, nil
}

func b334_WriteSpectateFrames(c *Client, w io.Writer, bundle ReplayFrameBundle) error {
	var buf bytes.Buffer
	if err := b282_WriteReplayFrames(&buf, bundle); err != nil {
		return err
	}
	if frame, present := bundle.ScoreFrame(); present {
		if err := b334_WriteScoreFrame(&buf, frame); err != nil {
			return err
		}
	}
	return c.packetWriter(c, w, BanchoSpectateFrames, buf.Bytes())
}

func b334_ReadMatchScoreUpdate(_ *Client, r io.Reader) (any, error) {
	return b334_ReadScoreFrame(r)
}

func b334_WriteMatchUpdate(c *Client, w io.Writer, match Match) error {
	if match.Id() > 0xFF {
		// Match IDs greater than 255 are not supported in this client
		// so we just pretend they don't exist :) problem solved
		return nil
	}
	return b334_WriteMatchPacket(c, w, BanchoMatchUpdate, match)
}

func b334_WriteMatchNew(c *Client, w io.Writer, match Match) error {
	if match.Id() > 0xFF {
		// Match IDs greater than 255 are not supported in this client
		// so we just pretend they don't exist :) problem solved
		return nil
	}
	return b334_WriteMatchPacket(c, w, BanchoMatchNew, match)
}

func b334_WriteMatchJoinSuccess(c *Client, w io.Writer, match Match) error {
	return b334_WriteMatchPacket(c, w, BanchoMatchJoinSuccess, match)
}

func b334_WriteMatchScoreUpdate(c *Client, w io.Writer, frame ScoreFrame) error {
	if int(frame.Id()) >= c.SlotSize {
		return nil
	}

	var buf bytes.Buffer
	if err := b334_WriteScoreFrame(&buf, frame); err != nil {
		return err
	}
	return c.packetWriter(c, w, BanchoMatchScoreUpdate, buf.Bytes())
}

func b334_WriteMatchPacket(c *Client, w io.Writer, packetId PacketId, match Match) error {
	var buf bytes.Buffer
	if err := b334_WriteMatch(c, &buf, match); err != nil {
		return err
	}
	return c.packetWriter(c, w, packetId, buf.Bytes())
}

func b334_ReadMatchChangeMods(_ *Client, r io.Reader) (any, error) {
	return internal.ReadUint32(r)
}
