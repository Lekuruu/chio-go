package chio

import (
	"bytes"
	"fmt"
	"io"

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

/* Shared write helpers, reused across versions */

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
