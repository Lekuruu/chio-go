package chio

type UserInfo interface {
	Id() int32
	Name() string
	UserPresence
	UserStatus
	UserStats
}

type UserPresence interface {
	IsIrc() bool
	Timezone() int8
	CountryIndex() uint8
	Permissions() uint8
	Longitude() float32
	Latitude() float32
	City() string
}

type UserStats interface {
	Rank() int32
	RankedScore() uint64
	TotalScore() uint64
	Accuracy() float64
	Playcount() int32
	PP() uint16
}

type UserStatus interface {
	Action() uint8
	Text() string
	Mods() uint32
	Mode() uint8
	BeatmapChecksum() string
	BeatmapId() int32
	UpdateStats() bool
}

type Message interface {
	Sender() string
	Content() string
	Target() string
	SenderId() int32
}

func NewMessage(sender, content, target string, senderId int32) *message {
	return &message{
		sender:   sender,
		target:   target,
		content:  content,
		senderId: senderId,
	}
}

type Channel interface {
	Name() string
	Topic() string
	Owner() string
	UserCount() int
}

type ReplayFrame interface {
	ButtonState() uint8
	MouseX() float32
	MouseY() float32
	Time() int32
}

type ReplayFrameBundle interface {
	Action() uint8
	Extra() int32
	Sequence() uint16
	FrameCount() int
	Frame(index int) ReplayFrame

	ScoreFrame() (frame ScoreFrame, present bool)
}

type ScoreFrame interface {
	Time() int32
	Id() uint8
	Total300() uint16
	Total100() uint16
	Total50() uint16
	TotalGeki() uint16
	TotalKatu() uint16
	TotalMiss() uint16
	TotalScore() uint32
	MaxCombo() uint16
	CurrentCombo() uint16
	Perfect() bool
	Hp() uint8
	TagByte() uint8
	UsingScoreV2() bool
	ComboPortion() float64
	BonusPortion() float64
}

type Match interface {
	Id() int32
	InProgress() bool
	Type() uint8
	Mods() uint32
	Name() string
	Password() string
	BeatmapText() string
	BeatmapId() int32
	BeatmapChecksum() string
	HostId() int32
	Mode() uint8
	ScoringType() uint8
	TeamType() uint8
	Freemod() bool
	Seed() int32
	SlotCount() int
	Slot(index int) MatchSlot
}

type MatchSlot interface {
	UserId() int32
	Status() uint8
	Team() uint8
	Mods() uint32
}

type UserInfoList interface {
	UserCount() int
	User(index int) UserInfo
}

type MatchJoin interface {
	MatchId() int32
	Password() string
}

type BeatmapInfo interface {
	Index() int16
	BeatmapId() int32
	BeatmapSetId() int32
	ThreadId() int32
	RankedStatus() int8
	OsuRank() int8
	TaikoRank() int8
	FruitsRank() int8
	ManiaRank() int8
	Checksum() string
}

type BeatmapInfoRequest interface {
	FilenameCount() int
	Filename(index int) string
	IdCount() int
	Id(index int) int32
}

type BeatmapInfoReply interface {
	BeatmapCount() int
	Beatmap(index int) BeatmapInfo
}

func NewBeatmapInfo(
	index int16,
	beatmapId int32,
	beatmapSetId int32,
	threadId int32,
	rankedStatus int8,
	osuRank int8,
	taikoRank int8,
	fruitsRank int8,
	maniaRank int8,
	checksum string,
) *beatmapInfo {
	return &beatmapInfo{
		index,
		beatmapId,
		beatmapSetId,
		threadId,
		rankedStatus,
		osuRank,
		taikoRank,
		fruitsRank,
		maniaRank,
		checksum,
	}
}

func NewBeatmapInfoReply(beatmaps ...BeatmapInfo) *beatmapInfoReply {
	return &beatmapInfoReply{beatmaps: beatmaps}
}
