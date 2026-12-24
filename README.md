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

Flags:
  -h, --help         show help information
  -r, --read-file    read packets from a capture file
  -v, --version      show version information
```

## Keybindings

- `q` — quit the application (when the filter input is not focused)
- `/` — focus the filter input

## License

MIT License. See [LICENSE](LICENSE).
