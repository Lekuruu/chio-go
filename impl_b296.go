package chio

import (
	"bytes"
	"io"

	"github.com/Lekuruu/chio-go/internal"
)

// b296 adds the "Time" value to score frames.

func b296_Init() {
	c := GetClient(294).clone(296)
	c.readers[OsuSpectateFrames] = b296_ReadFrameBundle
	c.writers[BanchoSpectateFrames] = writerFor(b296_WriteSpectateFrames)
	RegisterClient(296, c)
}

/* Readers */

func b296_ReadFrameBundle(c *Client, r io.Reader) (any, error) {
	frames, action, err := b282_ReadReplayFrames(c, r)
	if err != nil {
		return nil, err
	}
	// the score frame is optional
	scoreFrame, err := b296_ReadScoreFrame(r)
	if err != nil {
		scoreFrame = nil
	}
	return &replayFrameBundle{frames: frames, action: action, frame: scoreFrame}, nil
}

func b296_ReadScoreFrame(r io.Reader) (ScoreFrame, error) {
	// there was a checksum here that used to be verified by the
	// server but we don't really care about any of that
	if _, err := internal.ReadString(r); err != nil {
		return nil, err
	}

	frame := &scoreFrame{}
	var err error
	if frame.time, err = internal.ReadInt32(r); err != nil {
		return nil, err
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

/* Writers */

func b296_WriteSpectateFrames(c *Client, w io.Writer, bundle ReplayFrameBundle) error {
	var buf bytes.Buffer
	if err := b282_WriteReplayFrames(&buf, bundle); err != nil {
		return err
	}
	if frame, present := bundle.ScoreFrame(); present {
		if err := b296_WriteScoreFrame(&buf, frame); err != nil {
			return err
		}
	}
	return c.packetWriter(c, w, BanchoSpectateFrames, buf.Bytes())
}

func b296_WriteScoreFrame(w io.Writer, frame ScoreFrame) error {
	if err := internal.WriteString(w, scoreFrameChecksum(frame)); err != nil {
		return err
	}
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
	return internal.WriteUint8(w, frame.Hp())
}
