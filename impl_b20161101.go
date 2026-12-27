package chio

// b20161101 adds the "Loved" status to the beatmap info reply.

func b20161101_Init() {
	c := GetClient(20160404).clone(20161101)
	c.convertRankedStatus = b20161101_ConvertRankedStatus
	RegisterClient(20161101, c)
}

func b20161101_ConvertRankedStatus(status int8) int8 {
	return status
}
