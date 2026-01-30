# sprite-files

A Go CLI tool for uploading and downloading files to/from [Sprites.dev](https://sprites.dev).

Inspired by [sprite-files.ts](https://gist.github.com/rsaksida/a0484418dd562d2bc1fd310d5a108e20).

## Installation

```bash
go install github.com/neomantra/sprite-files@latest
```

Or build from source:

```bash
task build
```

## Usage

### Environment

Set your Sprite API token:

```bash
export SPRITE_TOKEN=your_token_here
```

### Upload

Upload a single file:

```bash
sprite-files upload <sprite-name> <local-path> [remote-path]
```

Upload a directory recursively:

```bash
sprite-files upload -r <sprite-name> <local-directory> [remote-path]
```

### Download

Download a file:

```bash
sprite-files download <sprite-name> <remote-path> [local-file]
```

### Options

- `-r, --recursive` - Recursively upload a directory
- `-v, --verbose` - Show detailed progress

### Examples

```bash
# Upload a file (remote path defaults to filename)
sprite-files upload my-sprite ./data.json

# Upload a file to a specific remote path
sprite-files upload my-sprite ./data.json config/data.json

# Upload a directory recursively
sprite-files upload -r my-sprite ./dist assets/

# Download a file (local path defaults to remote filename)
sprite-files download my-sprite config.json

# Download a file to a specific local path
sprite-files download my-sprite config.json ./local-config.json

# Verbose output
sprite-files upload -v my-sprite ./data.json
```

## Development

This project uses [Task](https://taskfile.dev) for build automation.

```bash
task build    # Build the binary
task install  # Install to GOPATH/bin
task test     # Run tests
task fmt      # Format code
task lint     # Run linter
task clean    # Remove build artifacts
```

## License

Copyright (c) 2026 Evan Wies.

MIT License - see [LICENSE.txt](LICENSE.txt) for details.
