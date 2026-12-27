package chio

// b20150826 adds the "Qualified" status to the beatmap info reply.

func b20150826_Init() {
	c := GetClient(20141104).clone(20150826)
	c.convertRankedStatus = b20150826_ConvertRankedStatus
	RegisterClient(20150826, c)
}

func b20150826_ConvertRankedStatus(status int8) int8 {
	if status == RankedStatusLoved {
		return RankedStatusApproved
	}
	return status
}
