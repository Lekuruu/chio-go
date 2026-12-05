package chio

const (
	StatusIdle         uint8 = 0
	StatusAfk          uint8 = 1
	StatusPlaying      uint8 = 2
	StatusEditing      uint8 = 3
	StatusModding      uint8 = 4
	StatusMultiplayer  uint8 = 5
	StatusWatching     uint8 = 6
	StatusUnknown      uint8 = 7
	StatusTesting      uint8 = 8
	StatusSubmitting   uint8 = 9
	StatusPaused       uint8 = 10
	StatusLobby        uint8 = 11
	StatusMultiplaying uint8 = 12
	StatusOsuDirect    uint8 = 13

	// Unused in later versions, but required for compatibility
	StatusStatsUpdate uint8 = 10
)

const (
	ModeOsu   uint8 = 0
	ModeTaiko uint8 = 1
	ModeCatch uint8 = 2
	ModeMania uint8 = 3
)

const (
	InvalidLogin          int32 = -1
	InvalidVersion        int32 = -2
	UserBanned            int32 = -3
	UserInactive          int32 = -4
	ServerError           int32 = -5
	UnauthorizedTestBuild int32 = -6
	PasswordReset         int32 = -7
	VerificationRequired  int32 = -8
)

const (
	PermissionsNone       = 0
	PermissionsRegular    = 1 << 0
	PermissionsBAT        = 1 << 1
	PermissionsSupporter  = 1 << 2
	PermissionsFriend     = 1 << 3
	PermissionsPeppy      = 1 << 4
	PermissionsTournament = 1 << 5
)

const (
	QuitStateGone         uint8 = 0
	QuitStateOsuRemaining uint8 = 1
	QuitStateIrcRemaining uint8 = 2
)

const (
	AvatarExtensionNone = 0
	AvatarExtensionPng  = 1
	AvatarExtensionJpg  = 2
)

const (
	PresenceFilterNone    uint8 = 0
	PresenceFilterAll     uint8 = 1
	PresenceFilterFriends uint8 = 2
)

const (
	CompletenessStatusOnly uint8 = 0
	CompletenessStatistics uint8 = 1
	CompletenessFull       uint8 = 2
)

const (
	ReplayActionStandard      uint8 = 0
	ReplayActionNewSong       uint8 = 1
	ReplayActionSkip          uint8 = 2
	ReplayActionCompletion    uint8 = 3
	ReplayActionFail          uint8 = 4
	ReplayActionPause         uint8 = 5
	ReplayActionUnpause       uint8 = 6
	ReplayActionSongSelect    uint8 = 7
	ReplayActionWatchingOther uint8 = 8
)

const (
	ButtonStateNoButton uint8 = 0
	ButtonStateLeft1    uint8 = 1 << 0
	ButtonStateRight1   uint8 = 1 << 1
	ButtonStateLeft2    uint8 = 1 << 2
	ButtonStateRight2   uint8 = 1 << 3
	ButtonStateSmoke    uint8 = 1 << 4
)

const (
	OsuRankXH int8 = 0
	OsuRankSH int8 = 1
	OsuRankX  int8 = 2
	OsuRankS  int8 = 3
	OsuRankA  int8 = 4
	OsuRankB  int8 = 5
	OsuRankC  int8 = 6
	OsuRankD  int8 = 7
	OsuRankF  int8 = 8
	OsuRankN  int8 = 9
)

const (
	NoMod       uint32 = 0
	NoFail      uint32 = 1 << 0
	Easy        uint32 = 1 << 1
	NoVideo     uint32 = 1 << 2
	Hidden      uint32 = 1 << 3
	HardRock    uint32 = 1 << 4
	SuddenDeath uint32 = 1 << 5
	DoubleTime  uint32 = 1 << 6
	Relax       uint32 = 1 << 7
	HalfTime    uint32 = 1 << 8
	Nightcore   uint32 = 1 << 9
	Flashlight  uint32 = 1 << 10
	Autoplay    uint32 = 1 << 11
	SpunOut     uint32 = 1 << 12
	Autopilot   uint32 = 1 << 13
	Perfect     uint32 = 1 << 14
	Key4        uint32 = 1 << 15
	Key5        uint32 = 1 << 16
	Key6        uint32 = 1 << 17
	Key7        uint32 = 1 << 18
	Key8        uint32 = 1 << 19
	FadeIn      uint32 = 1 << 20
	Random      uint32 = 1 << 21
	Cinema      uint32 = 1 << 22
	Target      uint32 = 1 << 23
	Key9        uint32 = 1 << 24
	KeyCoop     uint32 = 1 << 25
	Key1        uint32 = 1 << 26
	Key3        uint32 = 1 << 27
	Key2        uint32 = 1 << 28
	ScoreV2     uint32 = 1 << 29
	Mirror      uint32 = 1 << 30
)

const (
	MatchTypeStandard  uint8 = 0
	MatchTypePowerplay uint8 = 1
)

const (
	ScoringTypeScore    uint8 = 0
	ScoringTypeAccuracy uint8 = 1
	ScoringTypeCombo    uint8 = 2
	ScoringTypeScoreV2  uint8 = 3
)

const (
	TeamTypeHeadToHead uint8 = 0
	TeamTypeTagCoop    uint8 = 1
	TeamTypeTeamVs     uint8 = 2
	TeamTypeTagTeam    uint8 = 3
)

const (
	SlotStatusOpen      uint8 = 1 << 0
	SlotStatusLocked    uint8 = 1 << 1
	SlotStatusNotReady  uint8 = 1 << 2
	SlotStatusReady     uint8 = 1 << 3
	SlotStatusNoMap     uint8 = 1 << 4
	SlotStatusPlaying   uint8 = 1 << 5
	SlotStatusComplete  uint8 = 1 << 6
	SlotStatusQuit      uint8 = 1 << 7
	SlotStatusHasPlayer uint8 = SlotStatusNotReady | SlotStatusReady | SlotStatusNoMap | SlotStatusPlaying | SlotStatusComplete
)

const (
	SlotTeamNeutral uint8 = 0
	SlotTeamBlue    uint8 = 1
	SlotTeamRed     uint8 = 2
)

const (
	RankedStatusNotSubmitted int8 = -1
	RankedStatusPending      int8 = 0
	RankedStatusRanked       int8 = 1
	RankedStatusApproved     int8 = 2
	RankedStatusQualified    int8 = 3
	RankedStatusLoved        int8 = 4
)
