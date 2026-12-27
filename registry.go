package chio

import (
	"maps"
	"slices"
)

var clients = make(map[int]*Client)
var sortedVersions []int

// RegisterClient registers a client instance for a specific version.
func RegisterClient(version int, client *Client) {
	clients[version] = client
	sortedVersions = slices.Sorted(maps.Keys(clients))
}

// GetClient returns the newest registered client at or below version.
// Versions older than the first registered client use that earliest client.
func GetClient(version int) *Client {
	if len(sortedVersions) == 0 {
		return nil
	}

	index, found := slices.BinarySearch(sortedVersions, version)
	if found {
		return clients[version]
	}
	if index == 0 {
		return clients[sortedVersions[0]]
	}
	return clients[sortedVersions[index-1]]
}

func init() {
	b282_Init()
	b291_Init()
	b294_Init()
	b296_Init()
	b298_Init()
	b312_Init()
	b320_Init()
	b323_Init()
	b334_Init()
	b338_Init()
	b340_Init()
	b342_Init()
	b349_Init()
	b354_Init()
	b365_Init()
	b374_Init()
	b388_Init()
	b402_Init()
	b425_Init()
	b452_Init()
	b470_Init()
	b487_Init()
	b489_Init()
	b490_Init()
	b504_Init()
	b535_Init()
	b558_Init()
	b591_Init()
	b613_Init()
	b634_Init()
	b659_Init()
	b695_Init()
	b1183_Init()
	b1365_Init()
	b1600_Init()
	b1788_Init()
	b1796_Init()
	b1797_Init()
	b1800_Init()
	b1817_Init()
	b1820_Init()
	b20120518_Init()
	b20120703_Init()
	b20120723_Init()
	b20120725_Init()
	b20120806_Init()
	b20120818_Init()
	b20121023_Init()
	b20121028_Init()
	b20121203_Init()
	b20121207_Init()
	b20121211_Init()
	b20121212_Init()
	b20121221_Init()
	b20121224_Init()
	b20121225_Init()
	b20130118_Init()
	b20130131_Init()
	b20130209_Init()
	b20130303_Init()
	b20130418_Init()
	b20130509_Init()
	b20130604_Init()
	b20130801_Init()
	b20140528_Init()
	b20140716_Init()
	b20140731_Init()
	b20141104_Init()
	b20150826_Init()
	b20151106_Init()
	b20151107_Init()
	b20160404_Init()
	b20161101_Init()
	b20250306_Init()
}
