# AGENTS.md

This is a guidance to AI agents on this project `shark-tui`.

## About this Project

This project is a TUI version of wireshark, written in `Go`, which uses `tshark` as the backend of this application.

### Documentation

- Always refer to the documentation if any doubts arise on the syntax.
- The documentation for go modules can be found at [`pkg.go.dev`](https://pkg.go.dev/).
- Use `gopls mcp` to refer to the documentation.

### Rules

- DO NOT make your own decisions or infer something yourself, ask the developer before making any changes to the code.
- Keep the changes only limited to the task assigned.
- If changes to plans are made, DO NOT proceed immediately, ask for another confirmation from the developer.

### Commands

- Build: `go build ./...`
- Test: `go test ./...`
- Format: `goimports -w .`
- Lint: `golangci-lint run ./...`
- Vulnerabilities: `govulncheck ./...`

> Always run these before reporting a task as done.
> Fix any findings caused by your changes and report the rest.

### Dependencies

- `tshark` is the main backend of this application. Use `man tshark` for flags and filters syntax.
- For help on capture filter syntax, check `man pcap-filter`.
- It uses [`tview`](https://github.com/rivo/tview/wiki) to build the UI layouts.

### File Layout

- `cmd/` contains the command line tool and entrypoint of the application
- `internal/` contains the code private to this project. Below are the subdirectories.
  - `app/` contains the `TuiApp` struct which is the root of the entire application.
  - `cli/` containss the cli options and when it hands over to the application.
  - `config/` holds the configuration of the application which can be changed by the users.
  - `dto/` contains the objects and structs defined for the entire repository.
  - `tshark/` contains backend calls to tshark.
  - `ui/` contains the ui components of the project.
