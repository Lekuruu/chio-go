package chio

import (
	"bytes"
	"fmt"
	"io"

	"github.com/Lekuruu/chio-go/internal"
)

// b294 implements private messages, as well as score frames in spectating.

func init() {
	c := GetClient(291).Clone(294)
	c.readers[OsuSendIrcMessagePrivate] = b294_ReadPrivateMessage
	c.readers[OsuSpectateFrames] = b294_ReadFrameBundle
	c.writers[BanchoSendMessage] = writerFor(b294_WriteMessage)
	c.writers[BanchoSpectateFrames] = writerFor(b294_WriteSpectateFrames)
	RegisterClient(294, c)
}

/* Readers */

func b294_ReadPrivateMessage(_ *Client, r io.Reader) (any, error) {
	target, err := internal.ReadString(r)
	if err != nil {
		return nil, err
	}
	content, err := internal.ReadString(r)
	if err != nil {
		return nil, err
	}
	isDirectMessage, err := internal.ReadBoolean(r)
	if err != nil {
		return nil, err
	}
	if !isDirectMessage {
		return nil, fmt.Errorf("expected direct message, got channel message")
	}
	return &message{content: content, target: target}, nil
}

func b294_ReadFrameBundle(c *Client, r io.Reader) (any, error) {
	frames, action, err := b282_ReadReplayFrames(c, r)
	if err != nil {
		return nil, err
	}
	// the score frame is optional
	scoreFrame, err := b294_ReadScoreFrame(c, r)
	if err != nil {
		scoreFrame = nil
	}
	return &replayFrameBundle{frames: frames, action: action, frame: scoreFrame}, nil
}

func b294_ReadScoreFrame(_ *Client, r io.Reader) (ScoreFrame, error) {
	// there was a checksum here that used to be verified by the
	// server but we don't really care about any of that
	if _, err := internal.ReadString(r); err != nil {
		return nil, err
	}

	frame := &scoreFrame{}
	var err error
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

func b294_WriteMessage(c *Client, w io.Writer, message Message) error {
	var buf bytes.Buffer
	internal.WriteString(&buf, message.Sender())
	internal.WriteString(&buf, message.Content())
	internal.WriteBoolean(&buf, message.Target() != "#osu")
	return c.packetWriter(c, w, BanchoSendMessage, buf.Bytes())
}

func b294_WriteSpectateFrames(c *Client, w io.Writer, bundle ReplayFrameBundle) error {
	var buf bytes.Buffer
	if err := b282_WriteReplayFrames(c, &buf, bundle); err != nil {
		return err
	}
	if frame, present := bundle.ScoreFrame(); present {
		if err := b294_WriteScoreFrame(c, &buf, frame); err != nil {
			return err
		}
	}
	return c.packetWriter(c, w, BanchoSpectateFrames, buf.Bytes())
}

func b294_WriteScoreFrame(_ *Client, w io.Writer, frame ScoreFrame) error {
	if err := internal.WriteString(w, scoreFrameChecksum(frame)); err != nil {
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
