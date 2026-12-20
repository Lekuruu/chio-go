package chio

import (
	"bytes"
	"io"

	"github.com/Lekuruu/chio-go/internal"
)

// b20160404 adds a sequence number to the replay frame packet, used internally in bancho.

func b20160404_Init() {
	c := GetClient(20151107).clone(20160404)
	c.readers[OsuSpectateFrames] = b20160404_ReadFrameBundle
	c.writers[BanchoSpectateFrames] = writerFor(b20160404_WriteSpectateFrames)
	RegisterClient(20160404, c)
}

/* Readers */

func b20160404_ReadFrameBundle(c *Client, r io.Reader) (result any, err error) {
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

	scoreFrame, err := b20151106_ReadScoreFrame(r)
	if err != nil {
		scoreFrame = nil
	}

	bundle := &replayFrameBundle{
		frames:   frames,
		action:   action,
		frame:    scoreFrame,
		extra:    extra,
		sequence: 0,
	}

	// some clients provide it, some don't
	// the clients themselves don't use it
	// either actually so it's not essential
	bundle.sequence, _ = internal.ReadUint16(r)

	return bundle, nil
}

/* Writers */

func b20160404_WriteSpectateFrames(c *Client, w io.Writer, bundle ReplayFrameBundle) error {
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
	// TODO: we don't need to send this actually as the client never reads it
	//		 but juuust to be safe here....
	internal.WriteUint16(&buf, bundle.Sequence())
	return c.packetWriter(c, w, BanchoSpectateFrames, buf.Bytes())
}
