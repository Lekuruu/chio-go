package chio

// b20121207 allows tourney clients to request multiplayer match information.

func b20121207_Init() {
	c := GetClient(20121203).clone(20121207)
	c.readers[OsuTournamentMatchInfo] = readBanchoInt
	RegisterClient(20121207, c)
}
