# Templucide

A focused CLI for managing a persistent Lucide icon set and generating Templ components.

This project is a fork of [riclib/lucide-templ-gen](https://github.com/riclib/lucide-templ-gen) — thanks to the original authors for their work.

## Install

```bash
go install github.com/peterszarvas94/templucide/cmd/templucide@latest
```

## Usage

```text
Usage:
  templucide <command> [arg]
Commands:
  add <icons>       Add icon(s) to current set
  add --all         Add all Lucide icons
  remove <icons>    Remove icon(s) from current set
  remove --all      Remove all icons
  list              List current icons
  sync              Regenerate files from current icon set
  help              Show help
  version           Show version
Arg:
  <icons>           Comma-separated icon names
                    Example: "arrow-left,arrow-right"
Options:
  --output <dir>    Output folder (default: ./icons)
```

## Quick Start

```bash
# Start with an empty set
templucide list

# Add icons
templucide add "arrow-left,arrow-right"

# See current set
templucide list

# Remove one icon
templucide remove "arrow-left"

# Regenerate from current registry set
templucide sync
```

## The registry

- The current icon set is read from `registry.templ` in `--output`.
- `add` and `remove` update that set, then regenerate files.
- `sync` regenerates from the registry set only.
- If `registry.templ` is malformed, commands fail and stop.

## Generated Files

By default (`--output ./icons`), generation writes:

- `icons.templ`
- `registry.templ`

## Testing

Run fast unit tests:

```bash
go test ./...
```

Run CLI integration test (real temp folder + real command execution):

```bash
go test -tags=integration ./cmd/templucide -run TestCLIWorkflowIntegration -count=1
```

## License

This project is licensed under the MIT License — see `LICENSE`.

The original [riclib/lucide-templ-gen](https://github.com/riclib/lucide-templ-gen) is also MIT licensed; a copy of its license is preserved in `licenses/riclib/lucide-templ-gen/LICENSE`.
