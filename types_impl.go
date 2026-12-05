package chio

import "fmt"

/*
*  This contains structs to hold data sent by the
*  client, which implement our type interfaces.
*  Really nothing special, I wish we wouldn't need this.
 */

type userInfo struct {
	id   int32
	name string
	userPresence
	userStatus
	userStats
}

func (s *userInfo) Id() int32              { return s.id }
func (s *userInfo) Name() string           { return s.name }
func (s *userInfo) AvatarFilename() string { return fmt.Sprintf("%d_000.png", s.id) }

type userPresence struct {
	isIrc        bool
	timezone     int8
	countryIndex uint8
	permissions  uint8
	longitude    float32
	latitude     float32
	city         string
}

func (s *userPresence) IsIrc() bool         { return s.isIrc }
func (s *userPresence) Timezone() int8      { return s.timezone }
func (s *userPresence) CountryIndex() uint8 { return s.countryIndex }
func (s *userPresence) Permissions() uint8  { return s.permissions }
func (s *userPresence) Longitude() float32  { return s.longitude }
func (s *userPresence) Latitude() float32   { return s.latitude }
func (s *userPresence) City() string        { return s.city }

type userStats struct {
	rank      int32
	rscore    uint64
	tscore    uint64
	accuracy  float64
	playcount int32
	pp        uint16
}

func (s *userStats) Rank() int32         { return s.rank }
func (s *userStats) RankedScore() uint64 { return s.rscore }
func (s *userStats) TotalScore() uint64  { return s.tscore }
func (s *userStats) Accuracy() float64   { return s.accuracy }
func (s *userStats) Playcount() int32    { return s.playcount }
func (s *userStats) PP() uint16          { return s.pp }

type userStatus struct {
	action          uint8
	text            string
	mods            uint32
	mode            uint8
	beatmapChecksum string
	beatmapId       int32
	updateStats     bool
}

func (s *userStatus) Action() uint8           { return s.action }
func (s *userStatus) Text() string            { return s.text }
func (s *userStatus) Mods() uint32            { return s.mods }
func (s *userStatus) Mode() uint8             { return s.mode }
func (s *userStatus) BeatmapChecksum() string { return s.beatmapChecksum }
func (s *userStatus) BeatmapId() int32        { return s.beatmapId }
func (s *userStatus) UpdateStats() bool       { return s.updateStats }

type userQuit struct {
	info      *userInfo
	quitState uint8
}

func (s *userQuit) Info() UserInfo   { return s.info }
func (s *userQuit) QuitState() uint8 { return s.quitState }

type message struct {
	sender   string
	content  string
	target   string
	senderId int32
}

func (s *message) Sender() string  { return s.sender }
func (s *message) Content() string { return s.content }
func (s *message) Target() string  { return s.target }
func (s *message) SenderId() int32 { return s.senderId }

type channel struct {
	name      string
	topic     string
	owner     string
	userCount int16
}

func (s *channel) Name() string     { return s.name }
func (s *channel) Topic() string    { return s.topic }
func (s *channel) Owner() string    { return s.owner }
func (s *channel) UserCount() int16 { return s.userCount }

type beatmapInfo struct {
	index        int16
	beatmapId    int32
	beatmapSetId int32
	threadId     int32
	rankedStatus int8
	osuRank      int8
	taikoRank    int8
	fruitsRank   int8
	maniaRank    int8
	checksum     string
}

func (s *beatmapInfo) Index() int16        { return s.index }
func (s *beatmapInfo) BeatmapId() int32    { return s.beatmapId }
func (s *beatmapInfo) BeatmapSetId() int32 { return s.beatmapSetId }
func (s *beatmapInfo) ThreadId() int32     { return s.threadId }
func (s *beatmapInfo) RankedStatus() int8  { return s.rankedStatus }
func (s *beatmapInfo) OsuRank() int8       { return s.osuRank }
func (s *beatmapInfo) TaikoRank() int8     { return s.taikoRank }
func (s *beatmapInfo) FruitsRank() int8    { return s.fruitsRank }
func (s *beatmapInfo) ManiaRank() int8     { return s.maniaRank }
func (s *beatmapInfo) Checksum() string    { return s.checksum }

type beatmapInfoReply struct {
	beatmaps []beatmapInfo
}

func (s *beatmapInfoReply) BeatmapCount() int             { return len(s.beatmaps) }
func (s *beatmapInfoReply) Beatmap(index int) BeatmapInfo { return &s.beatmaps[index] }

type beatmapInfoRequest struct {
	filenames []string
	ids       []int32
}

func (s *beatmapInfoRequest) FilenameCount() int        { return len(s.filenames) }
func (s *beatmapInfoRequest) Filename(index int) string { return s.filenames[index] }
func (s *beatmapInfoRequest) IdCount() int              { return len(s.ids) }
func (s *beatmapInfoRequest) Id(index int) int32        { return s.ids[index] }

type replayFrame struct {
	buttonState uint8
	mouseX      float32
	mouseY      float32
	time        int32
}

func (s *replayFrame) ButtonState() uint8 { return s.buttonState }
func (s *replayFrame) MouseX() float32    { return s.mouseX }
func (s *replayFrame) MouseY() float32    { return s.mouseY }
func (s *replayFrame) Time() int32        { return s.time }

type replayFrameBundle struct {
	action   uint8
	extra    int32
	frames   []ReplayFrame
	frame    ScoreFrame
	sequence uint16
}

func (s *replayFrameBundle) Action() uint8                  { return s.action }
func (s *replayFrameBundle) Extra() int32                   { return s.extra }
func (s *replayFrameBundle) Sequence() uint16               { return s.sequence }
func (s *replayFrameBundle) FrameCount() int                { return len(s.frames) }
func (s *replayFrameBundle) Frame(index int) ReplayFrame    { return s.frames[index] }
func (s *replayFrameBundle) ScoreFrame() (ScoreFrame, bool) { return s.frame, s.frame != nil }

type scoreFrame struct {
	time         int32
	id           uint8
	total300     uint16
	total100     uint16
	total50      uint16
	totalGeki    uint16
	totalKatu    uint16
	totalMiss    uint16
	totalScore   uint32
	maxCombo     uint16
	currentCombo uint16
	perfect      bool
	hp           uint8
	tagByte      uint8
	usingScoreV2 bool
	comboPortion float64
	bonusPortion float64
}

func (s *scoreFrame) Time() int32           { return s.time }
func (s *scoreFrame) Id() uint8             { return s.id }
func (s *scoreFrame) Total300() uint16      { return s.total300 }
func (s *scoreFrame) Total100() uint16      { return s.total100 }
func (s *scoreFrame) Total50() uint16       { return s.total50 }
func (s *scoreFrame) TotalGeki() uint16     { return s.totalGeki }
func (s *scoreFrame) TotalKatu() uint16     { return s.totalKatu }
func (s *scoreFrame) TotalMiss() uint16     { return s.totalMiss }
func (s *scoreFrame) TotalScore() uint32    { return s.totalScore }
func (s *scoreFrame) MaxCombo() uint16      { return s.maxCombo }
func (s *scoreFrame) CurrentCombo() uint16  { return s.currentCombo }
func (s *scoreFrame) Perfect() bool         { return s.perfect }
func (s *scoreFrame) Hp() uint8             { return s.hp }
func (s *scoreFrame) TagByte() uint8        { return s.tagByte }
func (s *scoreFrame) UsingScoreV2() bool    { return s.usingScoreV2 }
func (s *scoreFrame) ComboPortion() float64 { return s.comboPortion }
func (s *scoreFrame) BonusPortion() float64 { return s.bonusPortion }

type match struct {
	id              int32
	inProgress      bool
	matchType       uint8
	mods            uint32
	name            string
	password        string
	beatmapText     string
	beatmapId       int32
	beatmapChecksum string
	slots           []*matchSlot
	hostId          int32
	mode            uint8
	scoringType     uint8
	teamType        uint8
	freemod         bool
	seed            int32
}

func (s *match) Id() int32                { return s.id }
func (s *match) InProgress() bool         { return s.inProgress }
func (s *match) Type() uint8              { return s.matchType }
func (s *match) Mods() uint32             { return s.mods }
func (s *match) Name() string             { return s.name }
func (s *match) Password() string         { return s.password }
func (s *match) BeatmapText() string      { return s.beatmapText }
func (s *match) BeatmapId() int32         { return s.beatmapId }
func (s *match) BeatmapChecksum() string  { return s.beatmapChecksum }
func (s *match) HostId() int32            { return s.hostId }
func (s *match) Mode() uint8              { return s.mode }
func (s *match) ScoringType() uint8       { return s.scoringType }
func (s *match) TeamType() uint8          { return s.teamType }
func (s *match) Freemod() bool            { return s.freemod }
func (s *match) Seed() int32              { return s.seed }
func (s *match) SlotCount() int           { return len(s.slots) }
func (s *match) Slot(index int) MatchSlot { return s.slots[index] }

type matchSlot struct {
	userId int32
	status uint8
	team   uint8
	mods   uint32
}

func (s *matchSlot) UserId() int32 { return s.userId }
func (s *matchSlot) Status() uint8 { return s.status }
func (s *matchSlot) Team() uint8   { return s.team }
func (s *matchSlot) Mods() uint32  { return s.mods }

type matchJoin struct {
	matchId  int32
	password string
}

func (s *matchJoin) MatchId() int32   { return s.matchId }
func (s *matchJoin) Password() string { return s.password }

type userInfoList []userInfo

func (s userInfoList) UserCount() int          { return len(s) }
func (s userInfoList) User(index int) UserInfo { return &s[index] }

type ircUsernameChange struct {
	oldName string
	newName string
}

type titleUpdate struct {
	imageUrl    string
	redirectUrl string
}
