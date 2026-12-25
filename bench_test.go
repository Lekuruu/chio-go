package chio

import (
	"bytes"
	"io"
	"testing"

	"github.com/Lekuruu/chio-go/internal"
)

func BenchmarkWritePacket(b *testing.B) {
	modern := GetClient(20250306)
	oldasf := GetClient(282)

	user := sampleUser()
	msg := sampleMessage()
	match := sampleMatch()
	frames := sampleFrameBundle()

	cases := []struct {
		name  string
		write func(io.Writer) error
	}{
		{"Ping", func(w io.Writer) error { return modern.WritePing(w) }},
		{"Message", func(w io.Writer) error { return modern.WriteMessage(w, msg) }},
		{"UserPresence", func(w io.Writer) error { return modern.WriteUserPresence(w, user) }},
		{"UserStats", func(w io.Writer) error { return modern.WriteUserStats(w, user) }},
		{"MatchUpdate", func(w io.Writer) error { return modern.WriteMatchUpdate(w, match) }},
		{"SpectateFrames", func(w io.Writer) error { return modern.WriteSpectateFrames(w, frames) }},
		{"UserStats_b282", func(w io.Writer) error { return oldasf.WriteUserStats(w, user) }},
	}

	for _, tc := range cases {
		b.Run(tc.name, func(b *testing.B) {
			var size bytes.Buffer
			if err := tc.write(&size); err != nil {
				b.Fatal(err)
			}
			b.SetBytes(int64(size.Len()))
			b.ReportAllocs()
			b.ResetTimer()

			for range b.N {
				if err := tc.write(io.Discard); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

func BenchmarkReadPacket(b *testing.B) {
	modern := GetClient(20250306)
	legacy := GetClient(282)

	user := sampleUser()
	msg := sampleMessage()
	score := sampleScoreFrame()
	match := sampleMatch()
	frames := sampleFrameBundle()

	// TODO: Replace this with actual sample data that we can record from production

	cases := []struct {
		name   string
		client *Client
		data   []byte
	}{
		{"Pong", modern, encodePacket(b, modern, OsuPong, func(w io.Writer) error {
			return nil // bleh
		})},
		{"Status", modern, encodePacket(b, modern, OsuSendUserStatus, func(w io.Writer) error {
			return b20120818_WriteStatus(modern, w, user)
		})},
		{"Message", modern, encodePacket(b, modern, OsuSendIrcMessage, func(w io.Writer) error {
			internal.WriteString(w, msg.Sender())
			internal.WriteString(w, msg.Content())
			internal.WriteString(w, msg.Target())
			return internal.WriteInt32(w, msg.SenderId())
		})},
		{"ScoreFrame", modern, encodePacket(b, modern, OsuMatchScoreUpdate, func(w io.Writer) error {
			return b20151106_WriteScoreFrame(w, score)
		})},
		{"Match", modern, encodePacket(b, modern, OsuMatchCreate, func(w io.Writer) error {
			return b20130418_WriteMatch(modern, w, match)
		})},
		{"SpectateFrames", modern, encodePacket(b, modern, OsuSpectateFrames, func(w io.Writer) error {
			internal.WriteInt32(w, frames.Extra())
			if err := b374_WriteReplayFrames(w, frames); err != nil {
				return err
			}
			if sf, ok := frames.ScoreFrame(); ok {
				if err := b20151106_WriteScoreFrame(w, sf); err != nil {
					return err
				}
			}
			return internal.WriteUint16(w, frames.Sequence())
		})},
		{"Status_b282", legacy, encodePacket(b, legacy, OsuSendUserStatus, func(w io.Writer) error {
			return b282_WriteStatus(w, user)
		})},
	}

	for _, tc := range cases {
		b.Run(tc.name, func(b *testing.B) {
			r := bytes.NewReader(tc.data)
			b.SetBytes(int64(len(tc.data)))
			b.ReportAllocs()
			b.ResetTimer()

			for range b.N {
				r.Reset(tc.data)
				if _, err := tc.client.ReadPacket(r); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

func encodePacket(b *testing.B, c *Client, id PacketId, writer func(io.Writer) error) []byte {
	b.Helper()

	var body, wire bytes.Buffer
	if writer != nil {
		if err := writer(&body); err != nil {
			b.Fatal(err)
		}
	}

	if err := c.packetWriter(c, &wire, id, body.Bytes()); err != nil {
		b.Fatal(err)
	}
	return wire.Bytes()
}

func sampleUser() *userInfo {
	return &userInfo{
		id:   124493,
		name: "Cookiezi",
		userPresence: userPresence{
			timezone:     0,
			countryIndex: 0,
			permissions:  PermissionsRegular | PermissionsSupporter,
			longitude:    69.69,
			latitude:     69.69,
			city:         "",
		},
		userStatus: userStatus{
			action:          StatusPlaying,
			text:            "xi - FREEDOM DiVE [FOUR DIMENSIONS]",
			mods:            Hidden | HardRock,
			mode:            ModeOsu,
			beatmapChecksum: "da8aae79c8f3306b5d65ec951874a7fb",
			beatmapId:       129891,
		},
		userStats: userStats{
			rank:      2,
			rscore:    17_317_271_468,
			tscore:    100_269_117_845,
			accuracy:  0.9902,
			playcount: 11_053,
			pp:        12_670,
		},
	}
}

func sampleMessage() *message {
	return &message{
		sender:   "peppy",
		content:  "server is dead, no idea how to fix",
		target:   "#osu",
		senderId: 2,
	}
}

func sampleScoreFrame() *scoreFrame {
	return &scoreFrame{
		time:         12345,
		id:           0,
		total300:     1978,
		total100:     5,
		total50:      0,
		totalGeki:    0,
		totalKatu:    0,
		totalMiss:    0,
		totalScore:   132_408_001,
		maxCombo:     2385,
		currentCombo: 2385,
		perfect:      true,
		hp:           21,
	}
}

func sampleMatch() *match {
	slots := make([]*matchSlot, 16)
	for i := range slots {
		if i < 4 {
			slots[i] = &matchSlot{
				userId: int32(1000 + i),
				status: SlotStatusReady,
				team:   SlotTeamBlue,
				mods:   Hidden,
			}
		} else {
			slots[i] = &matchSlot{
				status: SlotStatusOpen,
			}
		}
	}

	return &match{
		id:              1,
		matchType:       MatchTypeStandard,
		mods:            DoubleTime,
		name:            "4* - 6* host rotate type shit",
		password:        "secret",
		beatmapText:     "xi - FREEDOM DiVE [FOUR DIMENSIONS]",
		beatmapId:       129891,
		beatmapChecksum: "da8aae79c8f3306b5d65ec951874a7fb",
		slots:           slots,
		hostId:          7562902,
		mode:            ModeOsu,
		scoringType:     ScoringTypeScore,
		teamType:        TeamTypeHeadToHead,
		freemod:         true,
		seed:            420,
	}
}

func sampleFrameBundle() *replayFrameBundle {
	frames := make([]ReplayFrame, 30)
	for i := range frames {
		frames[i] = &replayFrame{
			buttonState: ButtonStateLeft1,
			mouseX:      256.0 + float32(i),
			mouseY:      128.0 + float32(i),
			time:        int32(1000 + i*16),
		}
	}

	return &replayFrameBundle{
		action:   ReplayActionStandard,
		frames:   frames,
		frame:    sampleScoreFrame(),
		sequence: 1,
	}
}
