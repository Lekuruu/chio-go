package chio

import (
	"encoding/binary"
	"fmt"
	"io"
)

// b1800 deprecates the usage of gzip compression inside packets.

func b1800_Init() {
	c := GetClient(1797).clone(1800)
	c.RequiresStatusUpdates = false
	c.packetWriter = b1800_WritePacket
	RegisterClient(1800, c)
}

func b1800_WritePacket(c *Client, w io.Writer, packetId PacketId, data []byte) error {
	if len(data) > MaxPacketSize {
		return fmt.Errorf("packet %d body too large: %d bytes", packetId, len(data))
	}

	buffer := make([]byte, 7+len(data))
	binary.LittleEndian.PutUint16(buffer, c.outputIdNormalizer(packetId))
	// The compression flag at byte 2 remains zero (i.e. no compression)
	binary.LittleEndian.PutUint32(buffer[3:], uint32(len(data)))
	copy(buffer[7:], data)

	n, err := w.Write(buffer)
	if err == nil && n != len(buffer) {
		return io.ErrShortWrite
	}
	return err
}
