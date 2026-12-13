package chio

import (
	"bytes"
	"errors"
	"io"

	"github.com/Lekuruu/chio-go/internal"
)

// b535 adds the scoring & team types for multiplayer matches,
// as well as the tag multiplayer game mode.

func init() {
	c := GetClient(504).clone(535)
	c.ProtocolVersion = 3
	c.readers[OsuMatchCreate] = b535_ReadMatch
	c.readers[OsuMatchChangeSettings] = b535_ReadMatch
	c.readers[OsuMatchScoreUpdate] = b535_ReadMatchScoreUpdate
	c.readers[OsuSpectateFrames] = b535_ReadFrameBundle
	c.writers[BanchoMatchUpdate] = writerFor(b535_WriteMatchUpdate)
	c.writers[BanchoMatchNew] = writerFor(b535_WriteMatchNew)
	c.writers[BanchoMatchJoinSuccess] = writerFor(b535_WriteMatchJoinSuccess)
	c.writers[BanchoMatchStart] = writerFor(b535_WriteMatchStart)
	c.writers[BanchoMatchScoreUpdate] = writerFor(b535_WriteMatchScoreUpdate)
	c.writers[BanchoSpectateFrames] = writerFor(b535_WriteSpectateFrames)
	c.writers[BanchoTitleUpdate] = writerFor(b535_WriteTitleUpdate)
	RegisterClient(535, c)
}

/* Readers */

func b535_ReadMatch(c *Client, r io.Reader) (any, error) {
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
	hostId, err := internal.ReadInt32(r)
	if err != nil {
		return nil, err
	}
	mode, err := internal.ReadUint8(r)
	if err != nil {
		return nil, err
	}

	match := &match{
		id:              int32(matchId),
		inProgress:      inProgress,
		matchType:       matchType,
		mods:            uint32(mods),
		name:            name,
		beatmapText:     beatmapText,
		beatmapId:       beatmapId,
		beatmapChecksum: beatmapChecksum,
		slots:           slots,
		hostId:          hostId,
		mode:            mode,
	}
	if c.ProtocolVersion < 3 {
		return match, nil
	}

	// There are multiple versions of b535, which have different levels of
	// implementation for the new match data, so we need to check if the data
	// is available before reading it.
	if match.scoringType, err = internal.ReadUint8(r); err != nil {
		if errors.Is(err, io.EOF) {
			return match, nil
		}
		return nil, err
	}
	if match.teamType, err = internal.ReadUint8(r); err != nil {
		if errors.Is(err, io.EOF) {
			return match, nil
		}
		return nil, err
	}

	return match, nil
}

func b535_ReadMatchScoreUpdate(_ *Client, r io.Reader) (any, error) {
	return b535_ReadScoreFrame(r)
}

func b535_ReadFrameBundle(_ *Client, r io.Reader) (any, error) {
	frames, action, err := b374_ReadReplayFrames(r)
	if err != nil {
		return nil, err
	}

	// score frame is optional
	scoreFrame, err := b535_ReadScoreFrame(r)
	if err != nil {
		scoreFrame = nil
	}
	return &replayFrameBundle{frames: frames, action: action, frame: scoreFrame}, nil
}

/* Writers */

func b535_WriteTitleUpdate(c *Client, w io.Writer, _ titleUpdate) error {
	// This is currently only used to refresh the title image, without sending the link
	// over the packet, i.e. it's still using `/web/osu-title-image.php` under the hood.
	return c.packetWriter(c, w, BanchoTitleUpdate, nil)
}

func b535_WriteMatch(c *Client, w io.Writer, match Match) error {
	if err := b470_WriteMatch(c, w, match); err != nil {
		return err
	}
	if c.ProtocolVersion >= 3 {
		if err := internal.WriteUint8(w, match.ScoringType()); err != nil {
			return err
		}
		if err := internal.WriteUint8(w, match.TeamType()); err != nil {
			return err
		}
	}
	return nil
}

func b535_WriteMatchUpdate(c *Client, w io.Writer, match Match) error {
	if match.Id() > 0xFF {
		// Match IDs greater than 255 are not supported in this client
		// so we just pretend they don't exist :) problem solved
		return nil
	}
	return b535_WriteMatchPacket(c, w, BanchoMatchUpdate, match)
}

func b535_WriteMatchNew(c *Client, w io.Writer, match Match) error {
	if match.Id() > 0xFF {
		// Match IDs greater than 255 are not supported in this client
		// so we just pretend they don't exist :) problem solved
		return nil
	}
	return b535_WriteMatchPacket(c, w, BanchoMatchNew, match)
}

func b535_WriteMatchJoinSuccess(c *Client, w io.Writer, match Match) error {
	return b535_WriteMatchPacket(c, w, BanchoMatchJoinSuccess, match)
}

func b535_WriteMatchStart(c *Client, w io.Writer, match Match) error {
	return b535_WriteMatchPacket(c, w, BanchoMatchStart, match)
}

func b535_WriteMatchPacket(c *Client, w io.Writer, packetId PacketId, match Match) error {
	var buf bytes.Buffer
	if err := b535_WriteMatch(c, &buf, match); err != nil {
		return err
	}
	return c.packetWriter(c, w, packetId, buf.Bytes())
}

func b535_WriteMatchScoreUpdate(c *Client, w io.Writer, frame ScoreFrame) error {
	if int(frame.Id()) >= c.SlotSize {
		return nil
	}

	var buf bytes.Buffer
	if err := b535_WriteScoreFrame(&buf, frame); err != nil {
		return err
	}
	return c.packetWriter(c, w, BanchoMatchScoreUpdate, buf.Bytes())
}

func b535_WriteSpectateFrames(c *Client, w io.Writer, bundle ReplayFrameBundle) error {
	var buf bytes.Buffer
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

/* Score frames */

func b535_WriteScoreFrame(w io.Writer, frame ScoreFrame) error {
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
	return internal.WriteUint8(w, frame.TagByte())
}

func b535_ReadScoreFrame(r io.Reader) (ScoreFrame, error) {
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
	// Similar to the scoring type in the match data: the
	// client has a new implementation for the tag byte
	if frame.tagByte, err = internal.ReadUint8(r); err != nil && !errors.Is(err, io.EOF) {
		return frame, err
	}
	return frame, nil
}
