package chio

// adjustedMatchView adjusts a match to the number of slots a client supports.
//
// Every osu! client has a hardcoded, fixed slot count for multiplayer.
// That slot count used to be 8, but was later changed to 16, which makes
// it difficult to add interoperabilitiy between clients.
//
// We account for this by making slots appear locked if missing (e.g. for clients that support 16 players),
// and skipping extra slots that the client can't display (e.g. for clients that support only 8 players).
type adjustedMatchView struct {
	Match
	size int
}

func (v adjustedMatchView) SlotCount() int {
	return v.size
}

func (v adjustedMatchView) Slot(index int) MatchSlot {
	if index < v.Match.SlotCount() {
		return v.Match.Slot(index)
	}
	return lockedSlot
}

var lockedSlot = &matchSlot{userId: -1, status: SlotStatusLocked}

type statusUpdateOverride struct {
	UserInfo

	// sometimes we need to set the "updateStats" flag ourselves
	// see b323 as an example
	updateStats bool
}

func (v statusUpdateOverride) UpdateStats() bool {
	return v.updateStats
}

type totalScoreOverride struct {
	UserInfo

	// we need to cap the total score on some
	// older versions in order to avoid crashes
	totalScore uint64
}

func (v totalScoreOverride) TotalScore() uint64 {
	return v.totalScore
}
