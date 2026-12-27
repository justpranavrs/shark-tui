# shark-tui

A terminal user interface (TUI) for Wireshark, built in Go backed by `sharkd` as its primary backend.

[Demo](https://github.com/user-attachments/assets/f3fb4548-39d4-49f4-bf4a-973112677015)

## About

`shark-tui` provides a terminal-based interface for inspecting network packets.
It uses `sharkd` as its analysis backend for loading files, filtering packets, and retrieving packet details and bytes.
`dumpcap` is used as the capture backend for listing interfaces and live capture.

## Requirements

- Go 1.27+
- `sharkd` available in your `PATH`
- `dumpcap` available in your `PATH`

## Installation

```bash
go install ./cmd/shark
```

Build:

```bash
go build -o shark ./cmd/shark
```

## CLI

```text
Usage:
  shark [flags]

A terminal user interface for Wireshark using sharkd as its primary backend.

Flags:
  -h, --help                show help information
  -v, --version             show version information
  -D, --list-interfaces     show the list of all interfaces
  -r, --read-file           read packets from a capture file
  -Y, --display-filter      packet displaY filter as in wireshark display filter syntax
```

## Keybinds

### Global

When the filter input is not focused:

- `q` — quit the application
- `/` — focus the filter input
- `1` — focus the packet list
- `2` — focus the packet details pane
- `3` — focus the packet bytes pane
- `Tab` — move focus to the next pane
- `Shift+Tab` — move focus to the previous pane
- `z` — toggle fullscreen for the focused pane
- `L` — switch to the next layout
- `?` — open the keybinds popup

> `Tab` and `Shift+Tab` cycle through the packet panes only. Use `/` to reach the filter input.

### Filter Input

While the filter input is focused:

- `Enter` — apply the display filter and return to the previous pane
- `Tab`, `Shift+Tab` — return to the previous pane without applying the filter

### Packet List

When the packet list pane is focused:

- `Enter` — focus the packet details pane
- `S` — open the follower stream picker for the selected packet and apply the chosen stream filter

### Packet Details

When the packet details pane is focused:

- `F` — apply the selected detail field as the display filter and reload packets
- `P` — open the prepare filter menu for the selected detail field and put the resulting filter in the filter input without applying it

## License

MIT License. See [LICENSE](LICENSE).
