package chio

import (
	"fmt"
	"io"
	"maps"
	"time"
)

// Client is a single osu! client version, using a specific type of bancho protocol.
// It may read client packets from an [io.Reader] & write server packets to an [io.Writer].
//
// If a connection has been established with an osu! client, the client needs
// to login, before it can interact with the server. After that, the client will
// only send and receive bancho packets.
//
// Chio does not implement parsing of the login data.
// See "[Protocol]" for packet structure and "[After Login]" for the login sequence.
//
// [Protocol]: https://github.com/Lekuruu/bancho-documentation/wiki/Protocol
// [After Login]: https://github.com/Lekuruu/bancho-documentation/wiki/After-Login
type Client struct {
	// Version is the client build number represented by this implementation
	Version int

	// SlotSize is the number of slots encoded / decoded in multiplayer packets
	SlotSize int

	// ProtocolVersion is the bancho protocol revision for this implementation
	ProtocolVersion int

	// RequiresStatusUpdates reports whether the client requires server-pushed status updates.
	RequiresStatusUpdates bool

	packetReader func(client *Client, r io.Reader) (*BanchoPacket, error)
	packetWriter func(client *Client, w io.Writer, packetId PacketId, data []byte) error

	inputIdNormalizer   func(packetId uint16) PacketId
	outputIdNormalizer  func(packetId PacketId) uint16
	formatChatLink      func(text, url string) string
	convertRankedStatus func(status int8) int8

	readers map[PacketId]readerFunc
	writers map[PacketId]writerFunc[any]
}

// readerFunc decodes a single client -> server packet body.
type readerFunc func(client *Client, reader io.Reader) (any, error)

// writerFunc encodes a single server -> client packet body.
type writerFunc[T any] func(client *Client, writer io.Writer, input T) error

func (c *Client) clone(version int) *Client {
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

func (c *Client) writePacket(writer io.Writer, id PacketId, input any) error {
	// TODO: Re-use bytes from writes across client versions for performance
	encode, ok := c.writers[id]
	if !ok {
		return fmt.Errorf("no writer for packet %d on client version %d", id, c.Version)
	}
	return encode(c, writer, input)
}

// ReadPacket reads a single client packet from an [io.Reader].
func (c *Client) ReadPacket(reader io.Reader) (*BanchoPacket, error) {
	return c.packetReader(c, reader)
}

// FormatChatLink formats a chat link for this client version.
func (c *Client) FormatChatLink(text, url string) string {
	return c.formatChatLink(text, url)
}

// WriteLoginReply writes the id of the user that is logging in.
// If the login failed, it contains an error code, that the client can use to give
// the player more information about why the login failed.
//
// See [LoginReply].
//
// [LoginReply]: https://github.com/Lekuruu/bancho-documentation/wiki/5-LoginReply
func (c *Client) WriteLoginReply(w io.Writer, reply int32) error {
	return c.writePacket(w, BanchoLoginReply, reply)
}

// WriteMessage will send a message to the client, from a channel or user.
//
// This packet is sent whenever a message should be displayed to the client, either
// through public channel messages, or private messages from other players.
//
// See [SendMessage] & [Chat].
//
// [SendMessage]: https://github.com/Lekuruu/bancho-documentation/wiki/7-SendMessage
// [Chat]: https://github.com/Lekuruu/bancho-documentation/wiki/Chat
func (c *Client) WriteMessage(w io.Writer, message Message) error {
	return c.writePacket(w, BanchoSendMessage, message)
}

// WritePing writes a ping packet. duh.
//
// In TCP-Bancho, the ping packet is used as a "healthcheck" for the client, to
// see if its still alive. At the same time, the client uses it to check if the
// server is alive as well, and will automatically close the connection if
// that's not the case.
//
// In HTTP-Bancho, sending the packet makes the client send more requests to the
// server for some reason. So be careful who you send it to.
//
// See [Ping].
//
// [Ping]: https://github.com/Lekuruu/bancho-documentation/wiki/8-Ping
func (c *Client) WritePing(w io.Writer) error {
	return c.writePacket(w, BanchoPing, nil)
}

// WriteIrcChangeUsername announces an IRC nickname change.
// Not really sure if this has a use nowadays.
//
// See [IrcChangeUsername].
//
// [IrcChangeUsername]: https://github.com/Lekuruu/bancho-documentation/wiki/9-IrcChangeUsername
func (c *Client) WriteIrcChangeUsername(w io.Writer, oldName, newName string) error {
	return c.writePacket(w, BanchoHandleIrcChangeUsername, ircUsernameChange{oldName: oldName, newName: newName})
}

// WriteUserStats writes player stats & status information.
//
// See [UserStats] & [Players].
//
// [UserStats]: https://github.com/Lekuruu/bancho-documentation/wiki/11-UserStats
// [Players]: https://github.com/Lekuruu/bancho-documentation/wiki/Players
func (c *Client) WriteUserStats(w io.Writer, info UserInfo) error {
	return c.writePacket(w, BanchoHandleOsuUpdate, info)
}

// WriteUserQuit announces a user quitting the game.
//
// The UserQuit packet contains the QuitState type, which tells the client if the
// player is still active in IRC. This is only ever needed if you have a separate IRC
// server.
//
// See [UserQuit].
//
// [UserQuit]: https://github.com/Lekuruu/bancho-documentation/wiki/12-UserQuit
func (c *Client) WriteUserQuit(w io.Writer, info UserInfo, state uint8) error {
	return c.writePacket(w, BanchoHandleOsuQuit, userQuit{info: info, state: state})
}

// WriteSpectatorJoined indicates a new spectator watching the client.
//
// This packet will be sent to the client, that the user started spectating.
// Other spectators will receive a FellowSpectatorJoined packet.
//
// See [SpectatorJoined] & [Spectating].
//
// [SpectatorJoined]: https://github.com/Lekuruu/bancho-documentation/wiki/13-SpectatorJoined
// [Spectating]: https://github.com/Lekuruu/bancho-documentation/wiki/Spectating
func (c *Client) WriteSpectatorJoined(w io.Writer, userId int32) error {
	return c.writePacket(w, BanchoSpectatorJoined, userId)
}

// WriteSpectatorLeft indicates a spectator that has stopped watching.
//
// This packet will be sent to the client, that the user stopped spectating.
// Other spectators will receive a FellowSpectatorLeft packet.
//
// See [SpectatorLeft] & [Spectating].
//
// [SpectatorLeft]: https://github.com/Lekuruu/bancho-documentation/wiki/14-SpectatorLeft
// [Spectating]: https://github.com/Lekuruu/bancho-documentation/wiki/Spectating
func (c *Client) WriteSpectatorLeft(w io.Writer, userId int32) error {
	return c.writePacket(w, BanchoSpectatorLeft, userId)
}

// WriteSpectateFrames writes replay frames from the player being spectated.
// This packet will be broadcasted to every client, that is spectating the player.
//
// See [SpectateFrames] & [Spectating].
//
// [SpectateFrames]: https://github.com/Lekuruu/bancho-documentation/wiki/15-SpectateFrames
// [Spectating]: https://github.com/Lekuruu/bancho-documentation/wiki/Spectating
func (c *Client) WriteSpectateFrames(w io.Writer, bundle ReplayFrameBundle) error {
	return c.writePacket(w, BanchoSpectateFrames, bundle)
}

// WriteVersionUpdate signals to the client that it should check for an update.
//
// See [VersionUpdate].
//
// [VersionUpdate]: https://github.com/Lekuruu/bancho-documentation/wiki/19-VersionUpdate
func (c *Client) WriteVersionUpdate(w io.Writer) error {
	return c.writePacket(w, BanchoVersionUpdate, nil)
}

// WriteSpectatorCantSpectate signals that a spectator is missing the beatmap required for spectating.
// This packet is sent to all spectators, including the player, when a spectator doesn't have the required beatmap.
//
// See [CantSpectate].
//
// [CantSpectate]: https://github.com/Lekuruu/bancho-documentation/wiki/22-CantSpectate
func (c *Client) WriteSpectatorCantSpectate(w io.Writer, userId int32) error {
	return c.writePacket(w, BanchoSpectatorCantSpectate, userId)
}

// WriteGetAttention will force-open the game's chat window.
//
// See [GetAttention].
//
// [GetAttention]: https://github.com/Lekuruu/bancho-documentation/wiki/23-GetAttention
func (c *Client) WriteGetAttention(w io.Writer) error {
	return c.writePacket(w, BanchoGetAttention, nil)
}

// WriteAnnouncement will show a notification to the client with a custom message.
//
// See [Announce].
//
// [Announce]: https://github.com/Lekuruu/bancho-documentation/wiki/24-Announce
func (c *Client) WriteAnnouncement(w io.Writer, message string) error {
	return c.writePacket(w, BanchoAnnounce, message)
}

// WriteMatchNew notifies clients in the lobby that a new match has been created.
//
// When joining the lobby, the server will send all currently available matches to
// the client, using the NewMatch packet. It may also update the match, using the
// UpdateMatch packet.
//
// See [NewMatch] & [Multiplayer].
//
// [NewMatch]: https://github.com/Lekuruu/bancho-documentation/wiki/27-NewMatch
// [Multiplayer]: https://github.com/Lekuruu/bancho-documentation/wiki/Multiplayer
func (c *Client) WriteMatchNew(w io.Writer, match Match) error {
	return c.writePacket(w, BanchoMatchNew, match)
}

// WriteMatchUpdate will send an update for a match to the client.
//
// With each update on the match settings, the match state will get updated by the
// server through the UpdateMatch packet. This also includes players inside the lobby.
//
// See [MatchUpdate] & [Multiplayer].
//
// [MatchUpdate]: https://github.com/Lekuruu/bancho-documentation/wiki/26-MatchUpdate
// [Multiplayer]: https://github.com/Lekuruu/bancho-documentation/wiki/Multiplayer
func (c *Client) WriteMatchUpdate(w io.Writer, match Match) error {
	return c.writePacket(w, BanchoMatchUpdate, match)
}

// WriteMatchDisband will let the client know that a match has been closed.
//
// See [MatchDisband] & [Multiplayer].
//
// [MatchDisband]: https://github.com/Lekuruu/bancho-documentation/wiki/28-MatchDisband
// [Multiplayer]: https://github.com/Lekuruu/bancho-documentation/wiki/Multiplayer
func (c *Client) WriteMatchDisband(w io.Writer, matchId int32) error {
	return c.writePacket(w, BanchoMatchDisband, matchId)
}

// WriteLobbyJoin will let the client know, that a user has joined the lobby.
//
// The client used to have a little sidebar, where you could see all players, that
// are currently inside the lobby. However, this was unused later on.
//
// See [LobbyJoin].
//
// [LobbyJoin]: https://github.com/Lekuruu/bancho-documentation/wiki/34-LobbyJoin
func (c *Client) WriteLobbyJoin(w io.Writer, userId int32) error {
	return c.writePacket(w, BanchoLobbyJoin, userId)
}

// WriteLobbyPart will let the client know, that a user has left the lobby.
//
// The client used to have a little sidebar, where you could see all players, that
// are currently inside the lobby. However, this was unused later on.
//
// See [LobbyPart].
//
// [LobbyPart]: https://github.com/Lekuruu/bancho-documentation/wiki/35-LobbyPart
func (c *Client) WriteLobbyPart(w io.Writer, userId int32) error {
	return c.writePacket(w, BanchoLobbyPart, userId)
}

// WriteMatchJoinSuccess writes a successful match join / creation response.
//
// This packet will be sent after the client requested to join / create a match,
// and it was successful. If it was not successful, the MatchJoinFail packet will get
// sent instead.
//
// See [MatchJoinSuccess] & [Multiplayer].
//
// [MatchJoinSuccess]: https://github.com/Lekuruu/bancho-documentation/wiki/36-MatchJoinSuccess
// [Multiplayer]: https://github.com/Lekuruu/bancho-documentation/wiki/Multiplayer
func (c *Client) WriteMatchJoinSuccess(w io.Writer, match Match) error {
	return c.writePacket(w, BanchoMatchJoinSuccess, match)
}

// WriteMatchJoinFail writes a failed match join / creation response.
//
// This packet will be sent after the client requested to join / create a match, and it failed.
//
// See [MatchJoinFail] & [Multiplayer].
//
// [MatchJoinFail]: https://github.com/Lekuruu/bancho-documentation/wiki/37-MatchJoinFail
// [Multiplayer]: https://github.com/Lekuruu/bancho-documentation/wiki/Multiplayer
func (c *Client) WriteMatchJoinFail(w io.Writer) error {
	return c.writePacket(w, BanchoMatchJoinFail, nil)
}

// WriteFellowSpectatorJoined signals to other spectators that another spectator has joined.
//
// This packet will be sent to all spectators, after a spectator joined. The player
// being spectated receives [Client.WriteSpectatorJoined] instead.
//
// See [FellowSpectatorJoined] & [Spectating].
//
// [FellowSpectatorJoined]: https://github.com/Lekuruu/bancho-documentation/wiki/42-FellowSpectatorJoined
// [Spectating]: https://github.com/Lekuruu/bancho-documentation/wiki/Spectating
func (c *Client) WriteFellowSpectatorJoined(w io.Writer, userId int32) error {
	return c.writePacket(w, BanchoFellowSpectatorJoined, userId)
}

// WriteFellowSpectatorLeft signals to other spectators that one of them has left.
//
// This packet will be sent to all spectators, after a spectator left. The player
// being spectated receives [Client.WriteSpectatorLeft] instead.
//
// See [FellowSpectatorLeft] & [Spectating].
//
// [FellowSpectatorLeft]: https://github.com/Lekuruu/bancho-documentation/wiki/43-FellowSpectatorLeft
// [Spectating]: https://github.com/Lekuruu/bancho-documentation/wiki/Spectating
func (c *Client) WriteFellowSpectatorLeft(w io.Writer, userId int32) error {
	return c.writePacket(w, BanchoFellowSpectatorLeft, userId)
}

// WriteMatchStart writes a match start packet.
//
// Sent by the server to all players in the match when the host has started the round.
//
// See [MatchStart] & [Multiplayer].
//
// [MatchStart]: https://github.com/Lekuruu/bancho-documentation/wiki/46-MatchStart
// [Multiplayer]: https://github.com/Lekuruu/bancho-documentation/wiki/Multiplayer
func (c *Client) WriteMatchStart(w io.Writer, match Match) error {
	return c.writePacket(w, BanchoMatchStart, match)
}

// WriteMatchScoreUpdate updates the score for a player slot in the match during gameplay.
//
// Clients will send MatchScoreUpdate packets, and the server will broadcast.
//
// See [MatchScoreUpdate] & [Multiplayer].
//
// [MatchScoreUpdate]: https://github.com/Lekuruu/bancho-documentation/wiki/48-MatchScoreUpdate
// [Multiplayer]: https://github.com/Lekuruu/bancho-documentation/wiki/Multiplayer
func (c *Client) WriteMatchScoreUpdate(w io.Writer, frame ScoreFrame) error {
	return c.writePacket(w, BanchoMatchScoreUpdate, frame)
}

// WriteMatchTransferHost informs the client that they have become the host of the match.
//
// See [MatchTransferHost] & [Multiplayer].
//
// [MatchTransferHost]: https://github.com/Lekuruu/bancho-documentation/wiki/50-MatchTransferHost
// [Multiplayer]: https://github.com/Lekuruu/bancho-documentation/wiki/Multiplayer
func (c *Client) WriteMatchTransferHost(w io.Writer) error {
	return c.writePacket(w, BanchoMatchTransferHost, nil)
}

// WriteMatchAllPlayersLoaded signals that all players in the match have finished
// loading the beatmap and gameplay can begin.
//
// See [MatchAllPlayersLoaded] & [Multiplayer].
//
// [MatchAllPlayersLoaded]: https://github.com/Lekuruu/bancho-documentation/wiki/53-MatchAllPlayersLoaded
// [Multiplayer]: https://github.com/Lekuruu/bancho-documentation/wiki/Multiplayer
func (c *Client) WriteMatchAllPlayersLoaded(w io.Writer) error {
	return c.writePacket(w, BanchoMatchAllPlayersLoaded, nil)
}

// WriteMatchPlayerFailed signals a player slot hitting hp 0 & failing during gameplay.
//
// See [MatchPlayerFailed] & [Multiplayer].
//
// [MatchPlayerFailed]: https://github.com/Lekuruu/bancho-documentation/wiki/57-MatchPlayerFailed
// [Multiplayer]: https://github.com/Lekuruu/bancho-documentation/wiki/Multiplayer
func (c *Client) WriteMatchPlayerFailed(w io.Writer, slotId uint32) error {
	return c.writePacket(w, BanchoMatchPlayerFailed, slotId)
}

// WriteMatchComplete writes a round completion packet.
// Sent by the server when every player has finished playing.
//
// See [MatchComplete] & [Multiplayer].
//
// [MatchComplete]: https://github.com/Lekuruu/bancho-documentation/wiki/58-MatchComplete
// [Multiplayer]: https://github.com/Lekuruu/bancho-documentation/wiki/Multiplayer
func (c *Client) WriteMatchComplete(w io.Writer) error {
	return c.writePacket(w, BanchoMatchComplete, nil)
}

// WriteMatchSkip writes an intro skip packet.
// Sent by the server when all players have requested to skip the intro.
//
// See [MatchSkip] & [Multiplayer].
//
// [MatchSkip]: https://github.com/Lekuruu/bancho-documentation/wiki/61-MatchSkip
// [Multiplayer]: https://github.com/Lekuruu/bancho-documentation/wiki/Multiplayer
func (c *Client) WriteMatchSkip(w io.Writer) error {
	return c.writePacket(w, BanchoMatchSkip, nil)
}

// WriteChannelJoinSuccess confirms to the client that it has successfully joined a channel.
//
// See [ChannelJoinSuccess] & [Chat].
//
// [ChannelJoinSuccess]: https://github.com/Lekuruu/bancho-documentation/wiki/64-ChannelJoinSuccess
// [Chat]: https://github.com/Lekuruu/bancho-documentation/wiki/Chat
func (c *Client) WriteChannelJoinSuccess(w io.Writer, channel string) error {
	return c.writePacket(w, BanchoChannelJoinSuccess, channel)
}

// WriteChannelRevoked notifies the client that they have been removed from a channel
// or the channel is no longer available.
//
// See [ChannelRevoked] & [Chat].
//
// [ChannelRevoked]: https://github.com/Lekuruu/bancho-documentation/wiki/66-ChannelRevoked
// [Chat]: https://github.com/Lekuruu/bancho-documentation/wiki/Chat
func (c *Client) WriteChannelRevoked(w io.Writer, channel string) error {
	return c.writePacket(w, BanchoChannelRevoked, channel)
}

// WriteChannelAvailable will add a channel to the channel listing.
//
// See [ChannelAvailable] & [Chat].
//
// [ChannelAvailable]: https://github.com/Lekuruu/bancho-documentation/wiki/65-ChannelAvailable
// [Chat]: https://github.com/Lekuruu/bancho-documentation/wiki/Chat
func (c *Client) WriteChannelAvailable(w io.Writer, channel Channel) error {
	return c.writePacket(w, BanchoChannelAvailable, channel)
}

// WriteChannelAvailableAutojoin will make the client join the channel automatically,
// without the user having to select it from the channel listing.
//
// See [ChannelAvailableAutojoin] & [Chat].
//
// [ChannelAvailableAutojoin]: https://github.com/Lekuruu/bancho-documentation/wiki/67-ChannelAvailableAutojoin
// [Chat]: https://github.com/Lekuruu/bancho-documentation/wiki/Chat
func (c *Client) WriteChannelAvailableAutojoin(w io.Writer, channel Channel) error {
	return c.writePacket(w, BanchoChannelAvailableAutojoin, channel)
}

// WriteBeatmapInfoReply writes beatmap data as a response to the beatmap info request packet.
//
// See [BeatmapInfoReply].
//
// [BeatmapInfoReply]: https://github.com/Lekuruu/bancho-documentation/wiki/69-BeatmapInfoReply
func (c *Client) WriteBeatmapInfoReply(w io.Writer, reply BeatmapInfoReply) error {
	return c.writePacket(w, BanchoBeatmapInfoReply, reply)
}

// WriteLoginPermissions uses the Permissions enum to, for example, give users
// osu! direct permissions and more.
//
// See [LoginPermissions].
//
// [LoginPermissions]: https://github.com/Lekuruu/bancho-documentation/wiki/71-LoginPermissions
func (c *Client) WriteLoginPermissions(w io.Writer, permissions uint8) error {
	return c.writePacket(w, BanchoLoginPermissions, permissions)
}

// WriteFriendsList writes a list of user ids, containing the players friends.
// The client will use this to notify the player, when a friend went online/offline on bancho.
//
// See [FriendsList].
//
// [FriendsList]: https://github.com/Lekuruu/bancho-documentation/wiki/72-FriendsList
func (c *Client) WriteFriendsList(w io.Writer, userIds []int32) error {
	return c.writePacket(w, BanchoFriendsList, userIds)
}

// WriteProtocolNegotiation sends the bancho protocol version that should be used for this session.
// Sending the protocol version to the client may enable some features, so it's a good idea to do so.
//
// See [ProtocolVersion].
//
// [ProtocolVersion]: https://github.com/Lekuruu/bancho-documentation/wiki/75-ProtocolVersion
func (c *Client) WriteProtocolNegotiation(w io.Writer, version int32) error {
	return c.writePacket(w, BanchoProtocolNegotiation, version)
}

// WriteTitleUpdate updates the menu image & its redirect link.
//
// This packet contains a link to an image, which will be displayed inside the main menu.
// Additionally, there is a link that the player will be redirected to when they click on the image.
//
// See [MenuIcon].
//
// [MenuIcon]: https://github.com/Lekuruu/bancho-documentation/wiki/76-MenuIcon
func (c *Client) WriteTitleUpdate(w io.Writer, imageUrl, redirectUrl string) error {
	return c.writePacket(w, BanchoTitleUpdate, titleUpdate{imageUrl: imageUrl, redirectUrl: redirectUrl})
}

// WriteMonitor writes a Monitor packet.
// Removed in later version of the game, due to a privacy controversy.
//
// See [Monitor].
//
// [Monitor]: https://github.com/Lekuruu/bancho-documentation/wiki/80-Monitor
func (c *Client) WriteMonitor(w io.Writer) error {
	return c.writePacket(w, BanchoMonitor, nil)
}

// WriteMatchPlayerSkipped notifies all players that a specific player has requested
// to skip the intro.
//
// See [MatchPlayerSkipped].
//
// [MatchPlayerSkipped]: https://github.com/Lekuruu/bancho-documentation/wiki/81-MatchPlayerSkipped
func (c *Client) WriteMatchPlayerSkipped(w io.Writer, slotId int32) error {
	return c.writePacket(w, BanchoMatchPlayerSkipped, slotId)
}

// WriteUserPresence writes player presence information.
//
// See [UserPresence].
//
// [UserPresence]: https://github.com/Lekuruu/bancho-documentation/wiki/83-UserPresence
func (c *Client) WriteUserPresence(w io.Writer, info UserInfo) error {
	return c.writePacket(w, BanchoUserPresence, info)
}

// WriteRestart notifies the client that the server is restarting and tells them when
// to attempt a reconnect.
//
// See [Restart].
//
// [Restart]: https://github.com/Lekuruu/bancho-documentation/wiki/86-Restart
func (c *Client) WriteRestart(w io.Writer, retryMs int32) error {
	return c.writePacket(w, BanchoRestart, retryMs)
}

// WriteInvite sends out a multiplayer match invitation.
//
// Sent to the user that was invited with the following message:
//
//	Come join my multiplayer match: "[osump://<matchID>/(<password>) <matchName>]"
//
// See [Invite].
//
// [Invite]: https://github.com/Lekuruu/bancho-documentation/wiki/88-Invite
func (c *Client) WriteInvite(w io.Writer, message Message) error {
	return c.writePacket(w, BanchoInvite, message)
}

// WriteChannelInfoComplete indicates that all public channels have been sent to the
// client via the Channel Available packets.
//
// See [ChannelInfoComplete].
//
// [ChannelInfoComplete]: https://github.com/Lekuruu/bancho-documentation/wiki/89-ChannelInfoComplete
func (c *Client) WriteChannelInfoComplete(w io.Writer) error {
	return c.writePacket(w, BanchoChannelInfoComplete, nil)
}

// WriteMatchChangePassword notifies the client that the match password has been changed.
//
// See [MatchChangePassword].
//
// [MatchChangePassword]: https://github.com/Lekuruu/bancho-documentation/wiki/91-MatchChangePassword
func (c *Client) WriteMatchChangePassword(w io.Writer, password string) error {
	return c.writePacket(w, BanchoMatchChangePassword, password)
}

// WriteSilenceInfo writes an amount of time the player is silenced, in seconds.
//
// This would prevent the player from sending messages, and would also make them
// unable to switch accounts, until they are unsilenced.
//
// When sending a combination of the -3 Login Reply and the silence info packet, the
// client will not connect to bancho until the given period is over.
//
// The user would receive the message:
//
//	Your client has been locked due to inappropriate behavior. Please wait until your infringement is over.
//
// See [SilenceInfo].
//
// [SilenceInfo]: https://github.com/Lekuruu/bancho-documentation/wiki/92-SilenceInfo
func (c *Client) WriteSilenceInfo(w io.Writer, timeRemaining int32) error {
	return c.writePacket(w, BanchoSilenceInfo, timeRemaining)
}

// WriteUserSilenced informs the client that a user has been silenced.
//
// This packet is broadcasted when a user is silenced by a moderator.
// The client uses this information to remove public messages previously sent by the user.
//
// See [UserSilenced].
//
// [UserSilenced]: https://github.com/Lekuruu/bancho-documentation/wiki/94-UserSilenced
func (c *Client) WriteUserSilenced(w io.Writer, userId uint32) error {
	return c.writePacket(w, BanchoUserSilenced, userId)
}

// WriteUserPresenceSingle signals a new user that went online through their user id.
// The client will not load the full user presence until they press F9.
//
// See [UserPresenceSingle].
//
// [UserPresenceSingle]: https://github.com/Lekuruu/bancho-documentation/wiki/95-UserPresenceSingle
func (c *Client) WriteUserPresenceSingle(w io.Writer, info UserInfo) error {
	return c.writePacket(w, BanchoUserPresenceSingle, info)
}

// WriteUserPresenceBundle sends a bundle of user IDs that went online.
// This is usually sent out once the user has logged in for the first time.
// The client will not load the full user presence until they press F9.
//
// See [UserPresenceBundle].
//
// [UserPresenceBundle]: https://github.com/Lekuruu/bancho-documentation/wiki/96-UserPresenceBundle
func (c *Client) WriteUserPresenceBundle(w io.Writer, infos UserInfoList) error {
	return c.writePacket(w, BanchoUserPresenceBundle, infos)
}

// WriteUserDMsBlocked signals to the client that the user has blocked DMs for non-friends.
//
// A message will appear in red text:
//
//	<Username> is currently blocking private messages from people not on their friends list!
//
// See [UserDmBlocked].
//
// [UserDmBlocked]: https://github.com/Lekuruu/bancho-documentation/wiki/100-UserDmBlocked
func (c *Client) WriteUserDMsBlocked(w io.Writer, targetName string) error {
	return c.writePacket(w, BanchoUserDMsBlocked, targetName)
}

// WriteTargetIsSilenced will notify the client that a user is silenced and cannot receive messages.
//
// A message will appear in red text:
//
//	<Username> has been silenced and is unable to respond to your messages right now.
//
// See [TargetIsSilenced].
//
// [TargetIsSilenced]: https://github.com/Lekuruu/bancho-documentation/wiki/101-TargetIsSilenced
func (c *Client) WriteTargetIsSilenced(w io.Writer, targetName string) error {
	return c.writePacket(w, BanchoTargetIsSilenced, targetName)
}

// WriteVersionUpdateForced will force-restart the game if an update was found and downloaded.
//
// See [VersionUpdateForced].
//
// [VersionUpdateForced]: https://github.com/Lekuruu/bancho-documentation/wiki/102-VersionUpdateForced
func (c *Client) WriteVersionUpdateForced(w io.Writer) error {
	return c.writePacket(w, BanchoVersionUpdateForced, nil)
}

// WriteSwitchServer switches the current bancho server to the backup bancho server,
// if the client happens to be Idle for the given time.
//
// See [SwitchServer].
//
// [SwitchServer]: https://github.com/Lekuruu/bancho-documentation/wiki/103-SwitchServer
func (c *Client) WriteSwitchServer(w io.Writer, requiredIdleTime time.Duration) error {
	return c.writePacket(w, BanchoSwitchServer, requiredIdleTime)
}

// WriteAccountRestricted writes an AccountRestricted packet.
//
// Not a lot happens with this packet.
// Internally, it will simply set a "Restricted" flag to true.
//
// See [AccountRestricted].
//
// [AccountRestricted]: https://github.com/Lekuruu/bancho-documentation/wiki/104-AccountRestricted
func (c *Client) WriteAccountRestricted(w io.Writer) error {
	return c.writePacket(w, BanchoAccountRestricted, nil)
}

// WriteRTX will awake Zallius' eyes.
//
// See [RTX].
//
// [RTX]: https://github.com/Lekuruu/bancho-documentation/wiki/105-RTX
func (c *Client) WriteRTX(w io.Writer, message string) error {
	return c.writePacket(w, BanchoRTX, message)
}

// WriteMatchAbort will abort the current match and send the players back to the
// match setup screen.
//
// See [MatchAbort].
//
// [MatchAbort]: https://github.com/Lekuruu/bancho-documentation/wiki/106-MatchAbort
func (c *Client) WriteMatchAbort(w io.Writer) error {
	return c.writePacket(w, BanchoMatchAbort, nil)
}

// WriteSwitchTournamentServer instructs the tournament client to connect to a
// different server for tournament matches.
//
// See [SwitchTournamentServer].
//
// [SwitchTournamentServer]: https://github.com/Lekuruu/bancho-documentation/wiki/107-SwitchTournamentServer
func (c *Client) WriteSwitchTournamentServer(w io.Writer, target string) error {
	return c.writePacket(w, BanchoSwitchTournamentServer, target)
}
