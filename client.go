package chio

import (
	"io"
	"maps"
)

// Client is a single osu! client version, using a specific type of bancho protocol.
type Client struct {
	Version         int
	SlotSize        int
	ProtocolVersion int

	packetReader func(r io.Reader) (*BanchoPacket, error)
	packetWriter func(w io.Writer, packetId uint16, data []byte) error

	inputIdNormalizer  packetIdNormalizer
	outputIdNormalizer packetIdNormalizer

	readers map[uint16]readerFunc
	writers map[uint16]writerFunc[any]
}

// readerFunc decodes a single client -> server packet body.
type readerFunc func(client *Client, reader io.Reader) (any, error)

// writerFunc encodes a single server -> client packet body.
type writerFunc[T any] func(client *Client, writer io.Writer, input T) error

// packetIdNormalizer converts a given packet ID to another
// packet ID, based on what is required for the specific client.
type packetIdNormalizer func(packetId uint16) uint16

// Clone derives a new version from an existing one.
func (c *Client) Clone(version int) *Client {
	derived := *c
	derived.Version = version
	derived.packetReader = c.packetReader
	derived.packetWriter = c.packetWriter
	derived.inputIdNormalizer = c.inputIdNormalizer
	derived.outputIdNormalizer = c.outputIdNormalizer
	derived.readers = maps.Clone(c.readers)
	derived.writers = maps.Clone(c.writers)
	return &derived
}

func (c *Client) ReadPacket(reader io.Reader) (*BanchoPacket, error) {
	return c.packetReader(reader)
}

func (c *Client) WriteLoginReply(w io.Writer, reply int32) error {
	return nil // TODO
}

func (c *Client) WriteMessage(w io.Writer, message Message) error {
	return nil // TODO
}

func (c *Client) WritePing(w io.Writer) error {
	return nil // TODO
}

func (c *Client) WriteIrcChangeUsername(w io.Writer, oldName, newName string) error {
	return nil // TODO
}

func (c *Client) WriteUserStats(w io.Writer, info UserInfo) error {
	return nil // TODO
}

func (c *Client) WriteUserQuit(w io.Writer, quit UserQuit) error {
	return nil // TODO
}

func (c *Client) WriteSpectatorJoined(w io.Writer, userId int32) error {
	return nil // TODO
}

func (c *Client) WriteSpectatorLeft(w io.Writer, userId int32) error {
	return nil // TODO
}

func (c *Client) WriteSpectateFrames(w io.Writer, bundle ReplayFrameBundle) error {
	return nil // TODO
}

func (c *Client) WriteVersionUpdate(w io.Writer) error {
	return nil // TODO
}

func (c *Client) WriteSpectatorCantSpectate(w io.Writer, userId int32) error {
	return nil // TODO
}

func (c *Client) WriteGetAttention(w io.Writer) error {
	return nil // TODO
}

func (c *Client) WriteAnnouncement(w io.Writer, message string) error {
	return nil // TODO
}

func (c *Client) WriteMatchUpdate(w io.Writer, match Match) error {
	return nil // TODO
}

func (c *Client) WriteMatchNew(w io.Writer, match Match) error {
	return nil // TODO
}

func (c *Client) WriteMatchDisband(w io.Writer, matchId int32) error {
	return nil // TODO
}

func (c *Client) WriteLobbyJoin(w io.Writer, userId int32) error {
	return nil // TODO
}

func (c *Client) WriteLobbyPart(w io.Writer, userId int32) error {
	return nil // TODO
}

func (c *Client) WriteMatchJoinSuccess(w io.Writer, match Match) error {
	return nil // TODO
}

func (c *Client) WriteMatchJoinFail(w io.Writer) error {
	return nil // TODO
}

func (c *Client) WriteFellowSpectatorJoined(w io.Writer, userId int32) error {
	return nil // TODO
}

func (c *Client) WriteFellowSpectatorLeft(w io.Writer, userId int32) error {
	return nil // TODO
}

func (c *Client) WriteMatchStart(w io.Writer, match Match) error {
	return nil // TODO
}

func (c *Client) WriteMatchScoreUpdate(w io.Writer, frame ScoreFrame) error {
	return nil // TODO
}

func (c *Client) WriteMatchTransferHost(w io.Writer) error {
	return nil // TODO
}

func (c *Client) WriteMatchAllPlayersLoaded(w io.Writer) error {
	return nil // TODO
}

func (c *Client) WriteMatchPlayerFailed(w io.Writer, slotId uint32) error {
	return nil // TODO
}

func (c *Client) WriteMatchComplete(w io.Writer) error {
	return nil // TODO
}

func (c *Client) WriteMatchSkip(w io.Writer) error {
	return nil // TODO
}

func (c *Client) WriteUnauthorized(w io.Writer) error {
	return nil // TODO
}

func (c *Client) WriteChannelJoinSuccess(w io.Writer, channel string) error {
	return nil // TODO
}

func (c *Client) WriteChannelRevoked(w io.Writer, channel string) error {
	return nil // TODO
}

func (c *Client) WriteChannelAvailable(w io.Writer, channel Channel) error {
	return nil // TODO
}

func (c *Client) WriteChannelAvailableAutojoin(w io.Writer, channel Channel) error {
	return nil // TODO
}

func (c *Client) WriteBeatmapInfoReply(w io.Writer, reply BeatmapInfoReply) error {
	return nil // TODO
}

func (c *Client) WriteLoginPermissions(w io.Writer, permissions uint8) error {
	return nil // TODO
}

func (c *Client) WriteFriendsList(w io.Writer, userIds []int32) error {
	return nil // TODO
}

func (c *Client) WriteProtocolNegotiation(w io.Writer, version int32) error {
	return nil // TODO
}

func (c *Client) WriteTitleUpdate(w io.Writer, update TitleUpdate) error {
	return nil // TODO
}

func (c *Client) WriteMonitor(w io.Writer) error {
	return nil // TODO
}

func (c *Client) WriteMatchPlayerSkipped(w io.Writer, slotId int32) error {
	return nil // TODO
}

func (c *Client) WriteUserPresence(w io.Writer, info UserInfo) error {
	return nil // TODO
}

func (c *Client) WriteRestart(w io.Writer, retryMs int32) error {
	return nil // TODO
}

func (c *Client) WriteInvite(w io.Writer, message Message) error {
	return nil // TODO
}

func (c *Client) WriteChannelInfoComplete(w io.Writer) error {
	return nil // TODO
}

func (c *Client) WriteMatchChangePassword(w io.Writer, password string) error {
	return nil // TODO
}

func (c *Client) WriteSilenceInfo(w io.Writer, timeRemaining int32) error {
	return nil // TODO
}

func (c *Client) WriteUserSilenced(w io.Writer, userId uint32) error {
	return nil // TODO
}

func (c *Client) WriteUserPresenceSingle(w io.Writer, info UserInfo) error {
	return nil // TODO
}

func (c *Client) WriteUserPresenceBundle(w io.Writer, infos UserInfoList) error {
	return nil // TODO
}

func (c *Client) WriteUserDMsBlocked(w io.Writer, targetName string) error {
	return nil // TODO
}

func (c *Client) WriteTargetIsSilenced(w io.Writer, targetName string) error {
	return nil // TODO
}

func (c *Client) WriteVersionUpdateForced(w io.Writer) error {
	return nil // TODO
}

func (c *Client) WriteSwitchServer(w io.Writer, target int32) error {
	return nil // TODO
}

func (c *Client) WriteAccountRestricted(w io.Writer) error {
	return nil // TODO
}

func (c *Client) WriteRTX(w io.Writer, message string) error {
	return nil // TODO
}

func (c *Client) WriteMatchAbort(w io.Writer) error {
	return nil // TODO
}

func (c *Client) WriteSwitchTournamentServer(w io.Writer, ip string) error {
	return nil // TODO
}
