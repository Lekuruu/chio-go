package chio

import (
	"bytes"
	"fmt"
	"io"
	"math"

	"github.com/Lekuruu/chio-go/internal"
)

// b374 adds the ButtonState constant, which deprecates
// the old button left / right booleans.

func b374_Init() {
	c := GetClient(365).clone(374)
	c.readers[OsuSpectateFrames] = b374_ReadFrameBundle
	c.writers[BanchoSpectateFrames] = writerFor(b374_WriteSpectateFrames)
	RegisterClient(374, c)
}

/* Readers */

func b374_ReadFrameBundle(_ *Client, r io.Reader) (any, error) {
	frames, action, err := b374_ReadReplayFrames(r)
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

func b374_ReadReplayFrames(r io.Reader) ([]ReplayFrame, uint8, error) {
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
		if frames[i], err = b374_ReadReplayFrame(r); err != nil {
			return nil, 0, err
		}
	}
	action, err := internal.ReadUint8(r)
	if err != nil {
		return nil, 0, err
	}
	return frames, action, nil
}

func b374_ReadReplayFrame(r io.Reader) (ReplayFrame, error) {
	buttonState, err := internal.ReadUint8(r)
	if err != nil {
		return nil, err
	}
	mouseRight, err := internal.ReadBoolean(r)
	if err != nil {
		return nil, err
	}

	frame := &replayFrame{buttonState: buttonState}
	if frame.mouseX, err = internal.ReadFloat32(r); err != nil {
		return nil, err
	}
	if frame.mouseY, err = internal.ReadFloat32(r); err != nil {
		return nil, err
	}
	if frame.time, err = internal.ReadInt32(r); err != nil {
		return nil, err
	}
	if mouseRight {
		frame.buttonState |= ButtonStateRight1
	}
	return frame, nil
}

/* Writers */

func b374_WriteSpectateFrames(c *Client, w io.Writer, bundle ReplayFrameBundle) error {
	var buf bytes.Buffer
	if err := b374_WriteReplayFrames(&buf, bundle); err != nil {
		return err
	}
	if frame, present := bundle.ScoreFrame(); present {
		if err := b334_WriteScoreFrame(&buf, frame); err != nil {
			return err
		}
	}
	return c.packetWriter(c, w, BanchoSpectateFrames, buf.Bytes())
}

func b374_WriteReplayFrame(w io.Writer, frame ReplayFrame) error {
	if err := internal.WriteUint8(w, frame.ButtonState()); err != nil {
		return err
	}
	if err := internal.WriteBoolean(w, false); err != nil {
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

func b374_WriteReplayFrames(w io.Writer, bundle ReplayFrameBundle) error {
	count := bundle.FrameCount()
	if count < 0 || count > math.MaxUint16 {
		return fmt.Errorf("invalid replay frame count: %d", count)
	}

	if err := internal.WriteUint16(w, uint16(count)); err != nil {
		return err
	}
	for i := range count {
		if err := b374_WriteReplayFrame(w, bundle.Frame(i)); err != nil {
			return err
		}
	}
	return internal.WriteUint8(w, bundle.Action())
}
