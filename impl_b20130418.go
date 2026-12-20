package chio

import (
	"bytes"
	"io"

	"github.com/Lekuruu/chio-go/internal"
)

// b20130418 implements the mania random mod, which requires the "seed" field to be sent.

func b20130418_Init() {
	c := GetClient(20130303).clone(20130418)
	c.ProtocolVersion = 18
	c.readers[OsuSpectateFrames] = b20130418_ReadFrameBundle
	c.writers[BanchoSpectateFrames] = writerFor(b20130418_WriteSpectateFrames)
	c.readers[OsuMatchCreate] = b20130418_ReadMatch
	c.readers[OsuMatchChangeSettings] = b20130418_ReadMatch
	c.readers[OsuMatchChangePassword] = b20130418_ReadMatch
	c.writers[BanchoMatchUpdate] = writerFor(b20130418_WriteMatchUpdate)
	c.writers[BanchoMatchNew] = writerFor(b20130418_WriteMatchNew)
	c.writers[BanchoMatchJoinSuccess] = writerFor(b20130418_WriteMatchJoinSuccess)
	c.writers[BanchoMatchStart] = writerFor(b20130418_WriteMatchStart)
	RegisterClient(20130418, c)
}

/* Readers */

func b20130418_ReadMatch(c *Client, r io.Reader) (any, error) {
	matchId, err := internal.ReadUint16(r)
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
	mods, err := internal.ReadUint32(r)
	if err != nil {
		return nil, err
	}
	name, err := internal.ReadString(r)
	if err != nil {
		return nil, err
	}
	password, err := internal.ReadString(r)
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

	slots := make([]*matchSlot, c.SlotSize)
	for i := range slots {
		status, err := internal.ReadUint8(r)
		if err != nil {
			return nil, err
		}
		slots[i] = &matchSlot{status: status}
	}
	for _, slot := range slots {
		if slot.team, err = internal.ReadUint8(r); err != nil {
			return nil, err
		}
	}
	for _, slot := range slots {
		if slotHasPlayer(slot) {
			if slot.userId, err = internal.ReadInt32(r); err != nil {
				return nil, err
			}
		}
	}

	hostId, err := internal.ReadInt32(r)
	if err != nil {
		return nil, err
	}
	mode, err := internal.ReadUint8(r)
	if err != nil {
		return nil, err
	}
	scoringType, err := internal.ReadUint8(r)
	if err != nil {
		return nil, err
	}
	teamType, err := internal.ReadUint8(r)
	if err != nil {
		return nil, err
	}

	match := &match{
		id:              int32(matchId),
		inProgress:      inProgress,
		matchType:       matchType,
		mods:            mods,
		name:            name,
		password:        password,
		beatmapText:     beatmapText,
		beatmapId:       beatmapId,
		beatmapChecksum: beatmapChecksum,
		slots:           slots,
		hostId:          hostId,
		mode:            mode,
		scoringType:     scoringType,
		teamType:        teamType,
	}
	if c.ProtocolVersion >= 16 {
		if match.freemod, err = internal.ReadBoolean(r); err != nil {
			return nil, err
		}
	}
	if match.freemod {
		for _, slot := range slots {
			if slot.mods, err = internal.ReadUint32(r); err != nil {
				return nil, err
			}
		}
	}
	if c.ProtocolVersion >= 18 {
		if match.seed, err = internal.ReadInt32(r); err != nil {
			return nil, err
		}
	}
	return match, nil
}

func b20130418_ReadFrameBundle(c *Client, r io.Reader) (result any, err error) {
	extra := int32(-1)
	if c.ProtocolVersion >= 18 {
		if extra, err = internal.ReadInt32(r); err != nil {
			return nil, err
		}
	}

	frames, action, err := b374_ReadReplayFrames(r)
	if err != nil {
		return nil, err
	}

	// score frame is optional
	scoreFrame, err := b535_ReadScoreFrame(r)
	if err != nil {
		scoreFrame = nil
	}
	return &replayFrameBundle{frames: frames, action: action, frame: scoreFrame, extra: extra}, nil
}

/* Writers */

func b20130418_WriteMatch(c *Client, w io.Writer, match Match) error {
	match = adjustedMatchView{Match: match, size: c.SlotSize}
	if err := internal.WriteUint16(w, uint16(match.Id())); err != nil {
		return err
	}
	if err := internal.WriteBoolean(w, match.InProgress()); err != nil {
		return err
	}
	if err := internal.WriteUint8(w, match.Type()); err != nil {
		return err
	}
	if err := internal.WriteUint32(w, match.Mods()); err != nil {
		return err
	}
	if err := internal.WriteString(w, match.Name()); err != nil {
		return err
	}
	if err := internal.WriteString(w, match.Password()); err != nil {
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
		if err := internal.WriteUint8(w, match.Slot(i).Team()); err != nil {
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

	if err := internal.WriteInt32(w, match.HostId()); err != nil {
		return err
	}
	if err := internal.WriteUint8(w, match.Mode()); err != nil {
		return err
	}
	if err := internal.WriteUint8(w, match.ScoringType()); err != nil {
		return err
	}
	if err := internal.WriteUint8(w, match.TeamType()); err != nil {
		return err
	}

	if c.ProtocolVersion >= 16 {
		if err := internal.WriteBoolean(w, match.Freemod()); err != nil {
			return err
		}
	}
	if match.Freemod() {
		for i := range c.SlotSize {
			if err := internal.WriteUint32(w, match.Slot(i).Mods()); err != nil {
				return err
			}
		}
	}
	if c.ProtocolVersion >= 18 {
		return internal.WriteInt32(w, match.Seed())
	}
	return nil
}

func b20130418_WriteMatchUpdate(c *Client, w io.Writer, match Match) error {
	return b20130418_WriteMatchPacket(c, w, BanchoMatchUpdate, match)
}

func b20130418_WriteMatchNew(c *Client, w io.Writer, match Match) error {
	return b20130418_WriteMatchPacket(c, w, BanchoMatchNew, match)
}

func b20130418_WriteMatchJoinSuccess(c *Client, w io.Writer, match Match) error {
	return b20130418_WriteMatchPacket(c, w, BanchoMatchJoinSuccess, match)
}

func b20130418_WriteMatchStart(c *Client, w io.Writer, match Match) error {
	return b20130418_WriteMatchPacket(c, w, BanchoMatchStart, match)
}

func b20130418_WriteMatchPacket(c *Client, w io.Writer, packetId PacketId, match Match) error {
	var buf bytes.Buffer
	if err := b20130418_WriteMatch(c, &buf, match); err != nil {
		return err
	}
	return c.packetWriter(c, w, packetId, buf.Bytes())
}

func b20130418_WriteSpectateFrames(c *Client, w io.Writer, bundle ReplayFrameBundle) error {
	var buf bytes.Buffer
	if c.ProtocolVersion >= 18 {
		internal.WriteInt32(&buf, bundle.Extra())
	}
	if err := b374_WriteReplayFrames(&buf, bundle); err != nil {
		return err
	}
	if frame, present := bundle.ScoreFrame(); present {
		if err := b535_WriteScoreFrame(&buf, frame); err != nil {
			return err
		}
	}
	return c.packetWriter(c, w, BanchoSpectateFrames, buf.Bytes())
}
