package app

import (
	"fmt"

	"github.com/justpranavrs/shark-tui/pkg/sharkd"
)

// showFollowerModal displays the available follower streams for the packet at
// index and applies the selected stream's filter.
func (t *TuiApp) showFollowerModal(index int) {
	if index < 0 || index >= len(t.packets) {
		return
	}

	followers := t.packets[index].Followers
	if len(followers) == 0 {
		return
	}

	onSelect := func(selected int) {
		t.filter.SetDisplayFilter(followers[selected].Filter)
		t.LoadPackets(-1)
	}

	t.showListModal("Followers", followerOptions(followers), onSelect)
}

// followerOptions returns display labels for the follower streams.
func followerOptions(followers []sharkd.Follower) []string {
	options := make([]string, 0, len(followers))
	for _, follower := range followers {
		if follower.Filter != "" {
			options = append(options, fmt.Sprintf("%s: %s", follower.Protocol, follower.Filter))
		}
	}

	return options
}
