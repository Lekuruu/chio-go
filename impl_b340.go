package chio

// b340 removes the "MatchChangeBeatmap" packet, and
// introduces the "MatchHasBeatmap" packet.

func init() {
	c := GetClient(338).clone(340)
	c.inputIdNormalizer = b340_ConvertInputPacketId
	c.outputIdNormalizer = b340_ConvertOutputPacketId
	delete(c.readers, OsuMatchChangeBeatmap)
	c.readers[OsuMatchHasBeatmap] = b282_ReadNothing
	RegisterClient(340, c)
}

func b340_ConvertInputPacketId(packetId uint16) PacketId {
	if packetId == 11 {
		// "IrcJoin" packet
		return BanchoHandleIrcJoin
	}
	if packetId > 11 {
		packetId--
	}
	return PacketId(packetId)
}

func b340_ConvertOutputPacketId(packetId PacketId) uint16 {
	if packetId == BanchoHandleIrcJoin {
		// "IrcJoin" packet
		return 11
	}
	if packetId >= 11 {
		packetId++
	}
	return uint16(packetId)
}
