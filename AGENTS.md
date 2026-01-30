# AGENTS.md

Instructions for AI agents working on this codebase.

## Project Overview

This is a Go CLI tool (`sprite-files`) that provides file upload and download functionality for the Sprites.dev API.

## Structure

```
.
├── main.go          # All application code (single-file CLI)
├── go.mod           # Go module definition
├── Taskfile.yml     # Task runner configuration
├── LICENSE.txt      # MIT License
└── .gitignore
```

## Key Components

- **main.go** - Contains all logic:
  - `main()` - Entry point, parses command and routes to handlers
  - `uploadCmd()` - Handles upload subcommand with flags
  - `uploadFile()` - Uploads a single file via PUT to `/v1/sprites/{name}/fs/write`
  - `uploadDirectory()` - Walks directory tree and uploads each file
  - `downloadCmd()` - Handles download subcommand
  - Downloads via GET from `/v1/sprites/{name}/fs/read`

## API

The tool interacts with `https://api.sprites.dev/v1/sprites/{sprite-name}/fs/`:
- `PUT /write?path=<path>&mkdir=true` - Upload file
- `GET /read?path=<path>` - Download file

Authentication is via Bearer token in the `Authorization` header.

## Building

```bash
task build    # Builds ./sprite-files binary
task install  # Installs to GOPATH/bin
```

## Testing

```bash
task test     # Runs go test
```

Note: Integration tests require a valid `SPRITE_TOKEN` environment variable.

## Code Style

- Use `go fmt` for formatting (`task fmt`)
- Run `golangci-lint` before commits (`task lint`)
- Keep all code in `main.go` unless complexity warrants splitting

## Dependencies

- `github.com/spf13/pflag` - POSIX-compliant flag parsing
