# tfin

A terminal user interface (TUI) for Wireshark, built in Go backed by `sharkd` as its primary backend.

[Demo](https://github.com/user-attachments/assets/676c1b75-02d9-4f68-9bd1-a691ec0cd1d3)

## About

`tfin` provides a terminal-based interface for inspecting network packets.
It uses `sharkd` as its analysis backend for loading files, filtering packets, and retrieving packet details and bytes.
`dumpcap` is used as the capture backend for listing interfaces and live capture.

> NOTE: Live capture is not yet implemented in the current version of tfin.

## Requirements

- Go 1.27+
- `sharkd` available in your `PATH`
- `dumpcap` available in your `PATH`

## Installation

```bash
go install ./cmd/tfin
```

Build:

```bash
go build -o tfin ./cmd/tfin
```

## CLI

```text
Usage:
  tfin [flags]

A terminal user interface for Wireshark using sharkd as its primary backend.

Flags:
  -h, --help                show help information
  -v, --version             show version information
  -D, --list-interfaces     show the list of all interfaces
  -r, --read-file           read packets from a capture file
  -Y, --display-filter      packet displaY filter as in wireshark display filter syntax
  -c, --config-file         read configuration from a TOML file
  --print-default-config    print the default configuration and exit
  --print-config            print the configuration and exit
```

See [CONFIG.md](CONFIG.md) for the configuration file location and default configuration.

## Keybinds

### Global

When the filter input is not focused:

- `q` - quit the application
- `/` - focus the filter input
- `1` - focus the packet list
- `2` - focus the packet details pane
- `3` - focus the packet bytes pane
- `Tab` - move focus to the next pane
- `Shift+Tab` - move focus to the previous pane
- `z` - toggle fullscreen for the focused pane
- `L` - switch to the next layout
- `P` - switch between recent profiles
- `?` - open the keybinds popup

> `Tab` and `Shift+Tab` cycle through the packet panes only. Use `/` to reach the filter input.

### Filter Input

While the filter input is focused:

- `Enter` - apply the display filter and return to the previous pane
- `Tab`, `Shift+Tab` - return to the previous pane without applying the filter

### Packet List

When the packet list pane is focused:

- `Enter` - focus the packet details pane
- `S` - open the follower stream picker for the selected packet and apply the chosen stream filter

### Packet Details

When the packet details pane is focused:

- `F` - apply the selected detail field as the display filter and reload packets
- `f` - open the prepare filter menu for the selected detail field and put the resulting filter in the filter input without applying it
- `C` - toggle the selected detail field as a custom column and reload the packet list

## Commands

`tfin` supports Vim-like commands. Press `:`, type a command, and press `Enter` to run it.
Press `Esc`, or `Backspace` when the input is empty, to cancel.

- `quit` - quit the application
- `fullscreen` - toggle fullscreen for the focused pane
- `keybinds` - open the keybinds popup
- `profiles` - switch between recent profiles
- `profiles <profile>` - switch to the named profile

Commands use prefix matching, so you don't need to type the full name.
Any unambiguous prefix works: `:q`, `:qu`, and `:quit` all run `quit`, while `:f` runs `fullscreen`, `:k` runs `keybinds`, and `:p <profile>` runs `profiles <profile>`.

## License

MIT License. See [LICENSE](LICENSE).
