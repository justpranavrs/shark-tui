# shark-tui

A terminal user interface (TUI) for Wireshark, built in Go backed by `tshark`.

## About

`shark-tui` provides a terminal-based interface for inspecting network packets.

## Requirements

- Go 1.27+
- `tshark` available in your `PATH`

## Installation

```bash
go install ./cmd/shark
```

Build:

```bash
go build -o shark ./cmd
```

## CLI

```text
Usage:
  shark [flags]

A terminal user interface for Wireshark using tshark as backend.

Flags:
  -h, --help                show help information
  -v, --version             show version information
  -D, --list-interfaces     show the list of all interfaces
  -r, --read-file           read packets from a capture file
  -Y, --display-filter      packet displaY filter as in wireshark display filter syntax
```

## Keybindings

- `q` — quit the application (when the filter input is not focused)
- `/` — focus the filter input

## License

MIT License. See [LICENSE](LICENSE).
