package app

import "testing"

// TestPrepareFilter checks that each prepare filter option builds the expected
// display filter.
func TestPrepareFilter(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		option   prepareFilterOption
		current  string
		selected string
		want     string
	}{
		{
			name:     "selected",
			option:   prepareFilterSelected,
			current:  "tcp",
			selected: "ip.addr == 10.0.0.1",
			want:     "ip.addr == 10.0.0.1",
		},
		{
			name:     "not selected",
			option:   prepareFilterNotSelected,
			current:  "tcp",
			selected: "ip.addr == 10.0.0.1",
			want:     "!(ip.addr == 10.0.0.1)",
		},
		{
			name:     "and selected",
			option:   prepareFilterAndSelected,
			current:  "tcp",
			selected: "udp.port == 53",
			want:     "(tcp) && (udp.port == 53)",
		},
		{
			name:     "or selected",
			option:   prepareFilterOrSelected,
			current:  "tcp",
			selected: "udp.port == 53",
			want:     "(tcp) || (udp.port == 53)",
		},
		{
			name:     "and not selected",
			option:   prepareFilterAndNotSelected,
			current:  "tcp",
			selected: "udp.port == 53",
			want:     "(tcp) && (!(udp.port == 53))",
		},
		{
			name:     "or not selected",
			option:   prepareFilterOrNotSelected,
			current:  "tcp",
			selected: "udp.port == 53",
			want:     "(tcp) || (!(udp.port == 53))",
		},
		{
			name:     "and selected without current filter",
			option:   prepareFilterAndSelected,
			current:  "",
			selected: "udp.port == 53",
			want:     "udp.port == 53",
		},
		{
			name:     "or not selected with whitespace current filter",
			option:   prepareFilterOrNotSelected,
			current:  "   ",
			selected: "udp.port == 53",
			want:     "!(udp.port == 53)",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := prepareFilter(tt.option, tt.current, tt.selected); got != tt.want {
				t.Fatalf("prepareFilter() = %q, want %q", got, tt.want)
			}
		})
	}
}
