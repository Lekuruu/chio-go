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
