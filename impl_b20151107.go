package chio

// b20151107 adds tournament client chat support.

func b20151107_Init() {
	c := GetClient(20151106).clone(20151107)
	c.readers[OsuTournamentJoinMatchChannel] = readBanchoInt
	c.readers[OsuTournamentLeaveMatchChannel] = readBanchoInt
	RegisterClient(20151107, c)
}
