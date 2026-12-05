package chio

import (
	"fmt"
	"io"
	"maps"
)

// Client is a single osu! client version, using a specific type of bancho protocol.
type Client struct {
	Version         int
	SlotSize        int
	ProtocolVersion int

	packetReader func(client *Client, r io.Reader) (*BanchoPacket, error)
	packetWriter func(client *Client, w io.Writer, packetId uint16, data []byte) error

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

func (c *Client) writePacket(writer io.Writer, id uint16, input any) error {
	encode, ok := c.writers[id]
	if !ok {
		return fmt.Errorf("no writer for packet %d on client version %d", id, c.Version)
	}
	return encode(c, writer, input)
}

// TODO: Add documentation for each writer and what it does to a client
//		 including references to the bancho documentation

func (c *Client) ReadPacket(reader io.Reader) (*BanchoPacket, error) {
	return c.packetReader(c, reader)
}

func (c *Client) WriteLoginReply(w io.Writer, reply int32) error {
	return c.writePacket(w, BanchoLoginReply, reply)
}

func (c *Client) WriteMessage(w io.Writer, message Message) error {
	return c.writePacket(w, BanchoSendMessage, message)
}

func (c *Client) WritePing(w io.Writer) error {
	return c.writePacket(w, BanchoPing, nil)
}

func (c *Client) WriteIrcChangeUsername(w io.Writer, oldName, newName string) error {
	return c.writePacket(w, BanchoHandleIrcChangeUsername, ircUsernameChange{oldName: oldName, newName: newName})
}

func (c *Client) WriteUserStats(w io.Writer, info UserInfo) error {
	return c.writePacket(w, BanchoHandleOsuUpdate, info)
}

func (c *Client) WriteUserQuit(w io.Writer, quit UserQuit) error {
	return c.writePacket(w, BanchoHandleOsuQuit, quit)
}

func (c *Client) WriteSpectatorJoined(w io.Writer, userId int32) error {
	return c.writePacket(w, BanchoSpectatorJoined, userId)
}

func (c *Client) WriteSpectatorLeft(w io.Writer, userId int32) error {
	return c.writePacket(w, BanchoSpectatorLeft, userId)
}

func (c *Client) WriteSpectateFrames(w io.Writer, bundle ReplayFrameBundle) error {
	return c.writePacket(w, BanchoSpectateFrames, bundle)
}

func (c *Client) WriteVersionUpdate(w io.Writer) error {
	return c.writePacket(w, BanchoVersionUpdate, nil)
}

func (c *Client) WriteSpectatorCantSpectate(w io.Writer, userId int32) error {
	return c.writePacket(w, BanchoSpectatorCantSpectate, userId)
}

func (c *Client) WriteGetAttention(w io.Writer) error {
	return c.writePacket(w, BanchoGetAttention, nil)
}

func (c *Client) WriteAnnouncement(w io.Writer, message string) error {
	return c.writePacket(w, BanchoAnnounce, message)
}

func (c *Client) WriteMatchUpdate(w io.Writer, match Match) error {
	return c.writePacket(w, BanchoMatchUpdate, match)
}

func (c *Client) WriteMatchNew(w io.Writer, match Match) error {
	return c.writePacket(w, BanchoMatchNew, match)
}

func (c *Client) WriteMatchDisband(w io.Writer, matchId int32) error {
	return c.writePacket(w, BanchoMatchDisband, matchId)
}

func (c *Client) WriteLobbyJoin(w io.Writer, userId int32) error {
	return c.writePacket(w, BanchoLobbyJoin, userId)
}

func (c *Client) WriteLobbyPart(w io.Writer, userId int32) error {
	return c.writePacket(w, BanchoLobbyPart, userId)
}

func (c *Client) WriteMatchJoinSuccess(w io.Writer, match Match) error {
	return c.writePacket(w, BanchoMatchJoinSuccess, match)
}

func (c *Client) WriteMatchJoinFail(w io.Writer) error {
	return c.writePacket(w, BanchoMatchJoinFail, nil)
}

func (c *Client) WriteFellowSpectatorJoined(w io.Writer, userId int32) error {
	return c.writePacket(w, BanchoFellowSpectatorJoined, userId)
}

func (c *Client) WriteFellowSpectatorLeft(w io.Writer, userId int32) error {
	return c.writePacket(w, BanchoFellowSpectatorLeft, userId)
}

func (c *Client) WriteMatchStart(w io.Writer, match Match) error {
	return c.writePacket(w, BanchoMatchStart, match)
}

func (c *Client) WriteMatchScoreUpdate(w io.Writer, frame ScoreFrame) error {
	return c.writePacket(w, BanchoMatchScoreUpdate, frame)
}

func (c *Client) WriteMatchTransferHost(w io.Writer) error {
	return c.writePacket(w, BanchoMatchTransferHost, nil)
}

func (c *Client) WriteMatchAllPlayersLoaded(w io.Writer) error {
	return c.writePacket(w, BanchoMatchAllPlayersLoaded, nil)
}

func (c *Client) WriteMatchPlayerFailed(w io.Writer, slotId uint32) error {
	return c.writePacket(w, BanchoMatchPlayerFailed, slotId)
}

func (c *Client) WriteMatchComplete(w io.Writer) error {
	return c.writePacket(w, BanchoMatchComplete, nil)
}

func (c *Client) WriteMatchSkip(w io.Writer) error {
	return c.writePacket(w, BanchoMatchSkip, nil)
}

func (c *Client) WriteUnauthorized(w io.Writer) error {
	return c.writePacket(w, BanchoUnauthorized, nil)
}

func (c *Client) WriteChannelJoinSuccess(w io.Writer, channel string) error {
	return c.writePacket(w, BanchoChannelJoinSuccess, channel)
}

func (c *Client) WriteChannelRevoked(w io.Writer, channel string) error {
	return c.writePacket(w, BanchoChannelRevoked, channel)
}

func (c *Client) WriteChannelAvailable(w io.Writer, channel Channel) error {
	return c.writePacket(w, BanchoChannelAvailable, channel)
}

func (c *Client) WriteChannelAvailableAutojoin(w io.Writer, channel Channel) error {
	return c.writePacket(w, BanchoChannelAvailableAutojoin, channel)
}

func (c *Client) WriteBeatmapInfoReply(w io.Writer, reply BeatmapInfoReply) error {
	return c.writePacket(w, BanchoBeatmapInfoReply, reply)
}

func (c *Client) WriteLoginPermissions(w io.Writer, permissions uint8) error {
	return c.writePacket(w, BanchoLoginPermissions, permissions)
}

func (c *Client) WriteFriendsList(w io.Writer, userIds []int32) error {
	return c.writePacket(w, BanchoFriendsList, userIds)
}

func (c *Client) WriteProtocolNegotiation(w io.Writer, version int32) error {
	return c.writePacket(w, BanchoProtocolNegotiation, version)
}

func (c *Client) WriteTitleUpdate(w io.Writer, imageUrl, redirectUrl string) error {
	return c.writePacket(w, BanchoTitleUpdate, titleUpdate{imageUrl: imageUrl, redirectUrl: redirectUrl})
}

func (c *Client) WriteMonitor(w io.Writer) error {
	return c.writePacket(w, BanchoMonitor, nil)
}

func (c *Client) WriteMatchPlayerSkipped(w io.Writer, slotId int32) error {
	return c.writePacket(w, BanchoMatchPlayerSkipped, slotId)
}

func (c *Client) WriteUserPresence(w io.Writer, info UserInfo) error {
	return c.writePacket(w, BanchoUserPresence, info)
}

func (c *Client) WriteRestart(w io.Writer, retryMs int32) error {
	return c.writePacket(w, BanchoRestart, retryMs)
}

func (c *Client) WriteInvite(w io.Writer, message Message) error {
	return c.writePacket(w, BanchoInvite, message)
}

func (c *Client) WriteChannelInfoComplete(w io.Writer) error {
	return c.writePacket(w, BanchoChannelInfoComplete, nil)
}

func (c *Client) WriteMatchChangePassword(w io.Writer, password string) error {
	return c.writePacket(w, BanchoMatchChangePassword, password)
}

func (c *Client) WriteSilenceInfo(w io.Writer, timeRemaining int32) error {
	return c.writePacket(w, BanchoSilenceInfo, timeRemaining)
}

func (c *Client) WriteUserSilenced(w io.Writer, userId uint32) error {
	return c.writePacket(w, BanchoUserSilenced, userId)
}

func (c *Client) WriteUserPresenceSingle(w io.Writer, info UserInfo) error {
	return c.writePacket(w, BanchoUserPresenceSingle, info)
}

func (c *Client) WriteUserPresenceBundle(w io.Writer, infos UserInfoList) error {
	return c.writePacket(w, BanchoUserPresenceBundle, infos)
}

func (c *Client) WriteUserDMsBlocked(w io.Writer, targetName string) error {
	return c.writePacket(w, BanchoUserDMsBlocked, targetName)
}

func (c *Client) WriteTargetIsSilenced(w io.Writer, targetName string) error {
	return c.writePacket(w, BanchoTargetIsSilenced, targetName)
}

func (c *Client) WriteVersionUpdateForced(w io.Writer) error {
	return c.writePacket(w, BanchoVersionUpdateForced, nil)
}

func (c *Client) WriteSwitchServer(w io.Writer, target int32) error {
	return c.writePacket(w, BanchoSwitchServer, target)
}

func (c *Client) WriteAccountRestricted(w io.Writer) error {
	return c.writePacket(w, BanchoAccountRestricted, nil)
}

func (c *Client) WriteRTX(w io.Writer, message string) error {
	return c.writePacket(w, BanchoRTX, message)
}

func (c *Client) WriteMatchAbort(w io.Writer) error {
	return c.writePacket(w, BanchoMatchAbort, nil)
}

func (c *Client) WriteSwitchTournamentServer(w io.Writer, ip string) error {
	return c.writePacket(w, BanchoSwitchTournamentServer, ip)
}
