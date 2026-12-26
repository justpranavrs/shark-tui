package app

import (
	"reflect"
	"testing"

	"github.com/justpranavrs/shark-tui/pkg/sharkd"
)

func TestFollowerOptions(t *testing.T) {
	t.Parallel()

	got := followerOptions([]sharkd.Follower{
		{Protocol: "TCP", Filter: "tcp.stream eq 0"},
		{Protocol: "HTTP/2", Filter: "http2.stream eq 1", Stream: 1, SubStream: 2},
		{Protocol: "QUIC", Filter: ""},
	})
	want := []string{
		"TCP: tcp.stream eq 0",
		"HTTP/2: http2.stream eq 1",
	}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("followerOptions() = %v, want %v", got, want)
	}
}
