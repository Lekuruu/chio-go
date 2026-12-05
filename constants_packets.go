package chio

import "strconv"

type PacketId uint16

const (
	OsuSendUserStatus              PacketId = 0
	OsuSendIrcMessage              PacketId = 1
	OsuExit                        PacketId = 2
	OsuRequestStatusUpdate         PacketId = 3
	OsuPong                        PacketId = 4
	BanchoLoginReply               PacketId = 5
	BanchoCommandError             PacketId = 6
	BanchoSendMessage              PacketId = 7
	BanchoPing                     PacketId = 8
	BanchoHandleIrcChangeUsername  PacketId = 9
	BanchoHandleIrcQuit            PacketId = 10
	BanchoHandleOsuUpdate          PacketId = 11
	BanchoHandleOsuQuit            PacketId = 12
	BanchoSpectatorJoined          PacketId = 13
	BanchoSpectatorLeft            PacketId = 14
	BanchoSpectateFrames           PacketId = 15
	OsuStartSpectating             PacketId = 16
	OsuStopSpectating              PacketId = 17
	OsuSpectateFrames              PacketId = 18
	BanchoVersionUpdate            PacketId = 19
	OsuErrorReport                 PacketId = 20
	OsuCantSpectate                PacketId = 21
	BanchoSpectatorCantSpectate    PacketId = 22
	BanchoGetAttention             PacketId = 23
	BanchoAnnounce                 PacketId = 24
	OsuSendIrcMessagePrivate       PacketId = 25
	BanchoMatchUpdate              PacketId = 26
	BanchoMatchNew                 PacketId = 27
	BanchoMatchDisband             PacketId = 28
	OsuLobbyPart                   PacketId = 29
	OsuLobbyJoin                   PacketId = 30
	OsuMatchCreate                 PacketId = 31
	OsuMatchJoin                   PacketId = 32
	OsuMatchPart                   PacketId = 33
	BanchoLobbyJoin                PacketId = 34
	BanchoLobbyPart                PacketId = 35
	BanchoMatchJoinSuccess         PacketId = 36
	BanchoMatchJoinFail            PacketId = 37
	OsuMatchChangeSlot             PacketId = 38
	OsuMatchReady                  PacketId = 39
	OsuMatchLock                   PacketId = 40
	OsuMatchChangeSettings         PacketId = 41
	BanchoFellowSpectatorJoined    PacketId = 42
	BanchoFellowSpectatorLeft      PacketId = 43
	OsuMatchStart                  PacketId = 44
	BanchoMatchStart               PacketId = 46
	OsuMatchScoreUpdate            PacketId = 47
	BanchoMatchScoreUpdate         PacketId = 48
	OsuMatchComplete               PacketId = 49
	BanchoMatchTransferHost        PacketId = 50
	OsuMatchChangeMods             PacketId = 51
	OsuMatchLoadComplete           PacketId = 52
	BanchoMatchAllPlayersLoaded    PacketId = 53
	OsuMatchNoBeatmap              PacketId = 54
	OsuMatchNotReady               PacketId = 55
	OsuMatchFailed                 PacketId = 56
	BanchoMatchPlayerFailed        PacketId = 57
	BanchoMatchComplete            PacketId = 58
	OsuMatchHasBeatmap             PacketId = 59
	OsuMatchSkipRequest            PacketId = 60
	BanchoMatchSkip                PacketId = 61
	BanchoUnauthorized             PacketId = 62
	OsuChannelJoin                 PacketId = 63
	BanchoChannelJoinSuccess       PacketId = 64
	BanchoChannelAvailable         PacketId = 65
	BanchoChannelRevoked           PacketId = 66
	BanchoChannelAvailableAutojoin PacketId = 67
	OsuBeatmapInfoRequest          PacketId = 68
	BanchoBeatmapInfoReply         PacketId = 69
	OsuMatchTransferHost           PacketId = 70
	BanchoLoginPermissions         PacketId = 71
	BanchoFriendsList              PacketId = 72
	OsuFriendsAdd                  PacketId = 73
	OsuFriendsRemove               PacketId = 74
	BanchoProtocolNegotiation      PacketId = 75
	BanchoTitleUpdate              PacketId = 76
	OsuMatchChangeTeam             PacketId = 77
	OsuChannelLeave                PacketId = 78
	OsuReceiveUpdates              PacketId = 79
	BanchoMonitor                  PacketId = 80
	BanchoMatchPlayerSkipped       PacketId = 81
	OsuSetIrcAwayMessage           PacketId = 82
	BanchoUserPresence             PacketId = 83
	OsuUserStatsRequest            PacketId = 85
	BanchoRestart                  PacketId = 86
	OsuInvite                      PacketId = 87
	BanchoInvite                   PacketId = 88
	BanchoChannelInfoComplete      PacketId = 89
	OsuMatchChangePassword         PacketId = 90
	BanchoMatchChangePassword      PacketId = 91
	BanchoSilenceInfo              PacketId = 92
	OsuTournamentMatchInfo         PacketId = 93
	BanchoUserSilenced             PacketId = 94
	BanchoUserPresenceSingle       PacketId = 95
	BanchoUserPresenceBundle       PacketId = 96
	OsuPresenceRequest             PacketId = 97
	OsuPresenceRequestAll          PacketId = 98
	OsuChangeFriendOnlyDMs         PacketId = 99
	BanchoUserDMsBlocked           PacketId = 100
	BanchoTargetIsSilenced         PacketId = 101
	BanchoVersionUpdateForced      PacketId = 102
	BanchoSwitchServer             PacketId = 103
	BanchoAccountRestricted        PacketId = 104
	BanchoRTX                      PacketId = 105
	BanchoMatchAbort               PacketId = 106
	BanchoSwitchTournamentServer   PacketId = 107
	OsuTournamentJoinMatchChannel  PacketId = 108
	OsuTournamentLeaveMatchChannel PacketId = 109

	/* Packets that are unused today, but used in legacy clients */

	BanchoHandleIrcJoin   PacketId = 0xFFFF
	OsuMatchChangeBeatmap PacketId = 0xFFFE
)

func (id PacketId) String() string {
	switch id {
	case OsuSendUserStatus:
		return "OsuSendUserStatus"
	case OsuSendIrcMessage:
		return "OsuSendIrcMessage"
	case OsuExit:
		return "OsuExit"
	case OsuRequestStatusUpdate:
		return "OsuRequestStatusUpdate"
	case OsuPong:
		return "OsuPong"
	case BanchoLoginReply:
		return "BanchoLoginReply"
	case BanchoCommandError:
		return "BanchoCommandError"
	case BanchoSendMessage:
		return "BanchoSendMessage"
	case BanchoPing:
		return "BanchoPing"
	case BanchoHandleIrcChangeUsername:
		return "BanchoHandleIrcChangeUsername"
	case BanchoHandleIrcQuit:
		return "BanchoHandleIrcQuit"
	case BanchoHandleOsuUpdate:
		return "BanchoHandleOsuUpdate"
	case BanchoHandleOsuQuit:
		return "BanchoHandleOsuQuit"
	case BanchoSpectatorJoined:
		return "BanchoSpectatorJoined"
	case BanchoSpectatorLeft:
		return "BanchoSpectatorLeft"
	case BanchoSpectateFrames:
		return "BanchoSpectateFrames"
	case OsuStartSpectating:
		return "OsuStartSpectating"
	case OsuStopSpectating:
		return "OsuStopSpectating"
	case OsuSpectateFrames:
		return "OsuSpectateFrames"
	case BanchoVersionUpdate:
		return "BanchoVersionUpdate"
	case OsuErrorReport:
		return "OsuErrorReport"
	case OsuCantSpectate:
		return "OsuCantSpectate"
	case BanchoSpectatorCantSpectate:
		return "BanchoSpectatorCantSpectate"
	case BanchoGetAttention:
		return "BanchoGetAttention"
	case BanchoAnnounce:
		return "BanchoAnnounce"
	case OsuSendIrcMessagePrivate:
		return "OsuSendIrcMessagePrivate"
	case BanchoMatchUpdate:
		return "BanchoMatchUpdate"
	case BanchoMatchNew:
		return "BanchoMatchNew"
	case BanchoMatchDisband:
		return "BanchoMatchDisband"
	case OsuLobbyPart:
		return "OsuLobbyPart"
	case OsuLobbyJoin:
		return "OsuLobbyJoin"
	case OsuMatchCreate:
		return "OsuMatchCreate"
	case OsuMatchJoin:
		return "OsuMatchJoin"
	case OsuMatchPart:
		return "OsuMatchPart"
	case BanchoLobbyJoin:
		return "BanchoLobbyJoin"
	case BanchoLobbyPart:
		return "BanchoLobbyPart"
	case BanchoMatchJoinSuccess:
		return "BanchoMatchJoinSuccess"
	case BanchoMatchJoinFail:
		return "BanchoMatchJoinFail"
	case OsuMatchChangeSlot:
		return "OsuMatchChangeSlot"
	case OsuMatchReady:
		return "OsuMatchReady"
	case OsuMatchLock:
		return "OsuMatchLock"
	case OsuMatchChangeSettings:
		return "OsuMatchChangeSettings"
	case BanchoFellowSpectatorJoined:
		return "BanchoFellowSpectatorJoined"
	case BanchoFellowSpectatorLeft:
		return "BanchoFellowSpectatorLeft"
	case OsuMatchStart:
		return "OsuMatchStart"
	case BanchoMatchStart:
		return "BanchoMatchStart"
	case OsuMatchScoreUpdate:
		return "OsuMatchScoreUpdate"
	case BanchoMatchScoreUpdate:
		return "BanchoMatchScoreUpdate"
	case OsuMatchComplete:
		return "OsuMatchComplete"
	case BanchoMatchTransferHost:
		return "BanchoMatchTransferHost"
	case OsuMatchChangeMods:
		return "OsuMatchChangeMods"
	case OsuMatchLoadComplete:
		return "OsuMatchLoadComplete"
	case BanchoMatchAllPlayersLoaded:
		return "BanchoMatchAllPlayersLoaded"
	case OsuMatchNoBeatmap:
		return "OsuMatchNoBeatmap"
	case OsuMatchNotReady:
		return "OsuMatchNotReady"
	case OsuMatchFailed:
		return "OsuMatchFailed"
	case BanchoMatchPlayerFailed:
		return "BanchoMatchPlayerFailed"
	case BanchoMatchComplete:
		return "BanchoMatchComplete"
	case OsuMatchHasBeatmap:
		return "OsuMatchHasBeatmap"
	case OsuMatchSkipRequest:
		return "OsuMatchSkipRequest"
	case BanchoMatchSkip:
		return "BanchoMatchSkip"
	case BanchoUnauthorized:
		return "BanchoUnauthorized"
	case OsuChannelJoin:
		return "OsuChannelJoin"
	case BanchoChannelJoinSuccess:
		return "BanchoChannelJoinSuccess"
	case BanchoChannelAvailable:
		return "BanchoChannelAvailable"
	case BanchoChannelRevoked:
		return "BanchoChannelRevoked"
	case BanchoChannelAvailableAutojoin:
		return "BanchoChannelAvailableAutojoin"
	case OsuBeatmapInfoRequest:
		return "OsuBeatmapInfoRequest"
	case BanchoBeatmapInfoReply:
		return "BanchoBeatmapInfoReply"
	case OsuMatchTransferHost:
		return "OsuMatchTransferHost"
	case BanchoLoginPermissions:
		return "BanchoLoginPermissions"
	case BanchoFriendsList:
		return "BanchoFriendsList"
	case OsuFriendsAdd:
		return "OsuFriendsAdd"
	case OsuFriendsRemove:
		return "OsuFriendsRemove"
	case BanchoProtocolNegotiation:
		return "BanchoProtocolNegotiation"
	case BanchoTitleUpdate:
		return "BanchoTitleUpdate"
	case OsuMatchChangeTeam:
		return "OsuMatchChangeTeam"
	case OsuChannelLeave:
		return "OsuChannelLeave"
	case OsuReceiveUpdates:
		return "OsuReceiveUpdates"
	case BanchoMonitor:
		return "BanchoMonitor"
	case BanchoMatchPlayerSkipped:
		return "BanchoMatchPlayerSkipped"
	case OsuSetIrcAwayMessage:
		return "OsuSetIrcAwayMessage"
	case BanchoUserPresence:
		return "BanchoUserPresence"
	case OsuUserStatsRequest:
		return "OsuUserStatsRequest"
	case BanchoRestart:
		return "BanchoRestart"
	case OsuInvite:
		return "OsuInvite"
	case BanchoInvite:
		return "BanchoInvite"
	case BanchoChannelInfoComplete:
		return "BanchoChannelInfoComplete"
	case OsuMatchChangePassword:
		return "OsuMatchChangePassword"
	case BanchoMatchChangePassword:
		return "BanchoMatchChangePassword"
	case BanchoSilenceInfo:
		return "BanchoSilenceInfo"
	case OsuTournamentMatchInfo:
		return "OsuTournamentMatchInfo"
	case BanchoUserSilenced:
		return "BanchoUserSilenced"
	case BanchoUserPresenceSingle:
		return "BanchoUserPresenceSingle"
	case BanchoUserPresenceBundle:
		return "BanchoUserPresenceBundle"
	case OsuPresenceRequest:
		return "OsuPresenceRequest"
	case OsuPresenceRequestAll:
		return "OsuPresenceRequestAll"
	case OsuChangeFriendOnlyDMs:
		return "OsuChangeFriendOnlyDMs"
	case BanchoUserDMsBlocked:
		return "BanchoUserDMsBlocked"
	case BanchoTargetIsSilenced:
		return "BanchoTargetIsSilenced"
	case BanchoVersionUpdateForced:
		return "BanchoVersionUpdateForced"
	case BanchoSwitchServer:
		return "BanchoSwitchServer"
	case BanchoAccountRestricted:
		return "BanchoAccountRestricted"
	case BanchoRTX:
		return "BanchoRTX"
	case BanchoMatchAbort:
		return "BanchoMatchAbort"
	case BanchoSwitchTournamentServer:
		return "BanchoSwitchTournamentServer"
	case OsuTournamentJoinMatchChannel:
		return "OsuTournamentJoinMatchChannel"
	case OsuTournamentLeaveMatchChannel:
		return "OsuTournamentLeaveMatchChannel"
	case BanchoHandleIrcJoin:
		return "BanchoHandleIrcJoin"
	case OsuMatchChangeBeatmap:
		return "OsuMatchChangeBeatmap"
	default:
		return "PacketId(" + strconv.FormatUint(uint64(id), 10) + ")"
	}
}
