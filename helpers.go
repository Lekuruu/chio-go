package chio

import (
	"bytes"
	"crypto/md5"
	"encoding/hex"
	"fmt"
	"io"
	"strconv"

	"github.com/Lekuruu/chio-go/internal"
)

func writerFor[T any](encode writerFunc[T]) writerFunc[any] {
	return func(c *Client, w io.Writer, input any) error {
		value, ok := input.(T)
		if !ok {
			return fmt.Errorf("invalid packet input %T on client version %d", input, c.Version)
		}
		return encode(c, w, value)
	}
}

func presenceLocation(presence UserPresence) string {
	country := "Unknown"
	if index := int(presence.CountryIndex()); index < len(CountryNames) {
		country = CountryNames[index]
	}
	if city := presence.City(); city != "" {
		return country + " / " + city
	}
	return country
}

func scoreFrameChecksum(sf ScoreFrame) string {
	hash := md5.Sum([]byte(
		strconv.FormatUint(uint64(sf.Time()), 10) +
			"false" + // "pass" ?
			strconv.Itoa(int(sf.Total300())) +
			strconv.Itoa(int(sf.Total50())) +
			strconv.Itoa(int(sf.TotalGeki())) +
			strconv.Itoa(int(sf.TotalKatu())) +
			strconv.Itoa(int(sf.TotalMiss())) +
			strconv.Itoa(int(sf.CurrentCombo())) +
			strconv.Itoa(int(sf.MaxCombo())) +
			strconv.Itoa(int(sf.Hp())),
	))
	return hex.EncodeToString(hash[:])
}

func slotHasPlayer(slot MatchSlot) bool {
	return SlotStatusHasPlayer&slot.Status() > 0
}

func formatAvatarFilename(info UserInfo) string {
	return fmt.Sprintf("%d_000.png", info.Id())
}

func isBeatmapRanked(info BeatmapInfo) bool {
	switch info.RankedStatus() {
	case RankedStatusRanked, RankedStatusApproved, RankedStatusQualified, RankedStatusLoved:
		return true
	default:
		return false
	}
}

func capTotalScore(info UserInfo, maxScore uint64) UserInfo {
	if info == nil {
		return nil
	}
	return totalScoreOverride{
		UserInfo:   info,
		totalScore: min(info.TotalScore(), maxScore),
	}
}

func convertUserId(info UserInfo) int32 {
	id := info.Id()
	if id < 0 {
		id = -id
	}
	if info.IsIrc() {
		return -id
	}
	return id
}

/* Shared write helpers */

func writeNilPacket(c *Client, w io.Writer, packetId PacketId) error {
	return c.packetWriter(c, w, packetId, nil)
}

func writeInt32Packet(c *Client, w io.Writer, packetId PacketId, value int32) error {
	var buf bytes.Buffer
	internal.WriteInt32(&buf, value)
	return c.packetWriter(c, w, packetId, buf.Bytes())
}

func writeStringPacket(c *Client, w io.Writer, packetId PacketId, value string) error {
	var buf bytes.Buffer
	internal.WriteString(&buf, value)
	return c.packetWriter(c, w, packetId, buf.Bytes())
}

/* Shared read helpers */

func readNothing(_ *Client, _ io.Reader) (any, error) {
	return nil, nil
}

func readBanchoInt(_ *Client, r io.Reader) (any, error) {
	return internal.ReadInt32(r)
}

func readBanchoString(_ *Client, r io.Reader) (any, error) {
	return internal.ReadString(r)
}
