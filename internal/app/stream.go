package app

import (
	"fmt"

	"github.com/justpranavrs/tfin/pkg/sharkd"
)

// showFollowerModal displays the available follower streams for the packet at
// index and applies the selected stream's filter.
func (t *TuiApp) showFollowerModal(index int) {
	if index < 0 || index >= len(t.packets) {
		return
	}

	followers, options := followerOptions(t.packets[index].Followers)
	if len(followers) == 0 {
		return
	}

	onSelect := func(selected int) {
		if err := t.ApplyDisplayFilter(followers[selected].Filter); err != nil {
			t.showErrorModal(err)
		}
	}

	t.showListModal("Followers", options, onSelect)
}

// followerOptions returns the followers with a filter and their display labels.
func followerOptions(followers []sharkd.Follower) ([]sharkd.Follower, []string) {
	filtered := make([]sharkd.Follower, 0, len(followers))
	options := make([]string, 0, len(followers))
	for _, follower := range followers {
		if follower.Filter == "" {
			continue
		}
		filtered = append(filtered, follower)
		options = append(options, fmt.Sprintf("%s: %s", follower.Protocol, follower.Filter))
	}

	return filtered, options
}
