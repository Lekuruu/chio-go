// Package chio (Bancho I/O) is a bancho packet serialization library
// that aims to support as many osu! clients as possible.
package chio

import "github.com/Lekuruu/chio-go/internal"

// BanchoPacket represents a single decoded packet.
type BanchoPacket struct {
	Id   PacketId
	Data any
}

// MaxPacketSize is the largest packet body (in bytes) that
// ReadPacket will accept before rejecting it.
const MaxPacketSize = internal.MaxPacketSize
