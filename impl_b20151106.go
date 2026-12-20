package chio

import (
	"bytes"
	"io"

	"github.com/Lekuruu/chio-go/internal"
)

// b20151106 adds scorev2-specific fields to the scoreframe packet.

func b20151106_Init() {
	c := GetClient(20141104).clone(20151106)
	c.SlotSize = 16
	c.ProtocolVersion = 19
	c.readers[OsuMatchScoreUpdate] = b20151106_ReadMatchScoreUpdate
	c.readers[OsuSpectateFrames] = b20151106_ReadFrameBundle
	c.writers[BanchoMatchScoreUpdate] = writerFor(b20151106_WriteMatchScoreUpdate)
	c.writers[BanchoSpectateFrames] = writerFor(b20151106_WriteSpectateFrames)
	RegisterClient(20151106, c)
}

/* Readers */

func b20151106_ReadMatchScoreUpdate(_ *Client, r io.Reader) (any, error) {
	return b20151106_ReadScoreFrame(r)
}

func b20151106_ReadFrameBundle(c *Client, r io.Reader) (result any, err error) {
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
	scoreFrame, err := b20151106_ReadScoreFrame(r)
	if err != nil {
		scoreFrame = nil
	}
	return &replayFrameBundle{frames: frames, action: action, frame: scoreFrame, extra: extra}, nil
}

/* Writers */

func b20151106_WriteMatchScoreUpdate(c *Client, w io.Writer, frame ScoreFrame) error {
	if int(frame.Id()) >= c.SlotSize {
		return nil
	}

	var buf bytes.Buffer
	if err := b20151106_WriteScoreFrame(&buf, frame); err != nil {
		return err
	}
	return c.packetWriter(c, w, BanchoMatchScoreUpdate, buf.Bytes())
}

func b20151106_WriteSpectateFrames(c *Client, w io.Writer, bundle ReplayFrameBundle) error {
	var buf bytes.Buffer
	if c.ProtocolVersion >= 18 {
		internal.WriteInt32(&buf, bundle.Extra())
	}
	if err := b374_WriteReplayFrames(&buf, bundle); err != nil {
		return err
	}
	if frame, present := bundle.ScoreFrame(); present {
		if err := b20151106_WriteScoreFrame(&buf, frame); err != nil {
			return err
		}
	}
	return c.packetWriter(c, w, BanchoSpectateFrames, buf.Bytes())
}

/* Score frames */

func b20151106_WriteScoreFrame(w io.Writer, frame ScoreFrame) error {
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
	if err := internal.WriteUint8(w, frame.TagByte()); err != nil {
		return err
	}
	if err := internal.WriteBoolean(w, frame.UsingScoreV2()); err != nil {
		return err
	}
	if frame.UsingScoreV2() {
		if err := internal.WriteFloat64(w, frame.ComboPortion()); err != nil {
			return err
		}
		if err := internal.WriteFloat64(w, frame.BonusPortion()); err != nil {
			return err
		}
	}
	return nil
}

func b20151106_ReadScoreFrame(r io.Reader) (ScoreFrame, error) {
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
	if frame.tagByte, err = internal.ReadUint8(r); err != nil {
		return frame, err
	}
	if frame.usingScoreV2, err = internal.ReadBoolean(r); err != nil {
		return frame, err
	}
	if frame.usingScoreV2 {
		if frame.comboPortion, err = internal.ReadFloat64(r); err != nil {
			return frame, err
		}
		if frame.bonusPortion, err = internal.ReadFloat64(r); err != nil {
			return frame, err
		}
	}
	return frame, nil
}
