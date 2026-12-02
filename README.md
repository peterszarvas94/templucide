# Templucide

A focused CLI for managing a pinned Lucide icon set and generating type-safe [Templ](https://templ.guide) components.

Originally forked from [riclib/lucide-templ-gen](https://github.com/riclib/lucide-templ-gen) — thanks to the original authors for their work.

## Install

```bash
go install github.com/peterszarvas94/templucide/cmd/templucide@latest
```

## Quick Start

```bash
# Create templucide.json pinned to the latest Lucide release
templucide init --output internal/shared/icons

# Add icons (space- or comma-separated)
templucide add arrow-left arrow-right mail

# List configured icons (or --available for upstream)
templucide list

# Remove icon(s)
templucide remove arrow-left

# Regenerate icons.templ from templucide.json
templucide sync

# Bump pinned Lucide release and regenerate
templucide update
```

Then run `templ generate` as usual.

## Commands

```text
templucide init [-o dir] [-p pkg] [--lucide ver] [--registry]
templucide add <icons...> | --all
templucide remove <icons...> | --all
templucide list [--available]
templucide sync
templucide update [version]
templucide migrate <dir> [-p pkg] [--lucide ver] [--registry] [--keep-registry]
templucide version
```

Global flag:

- `-c, --config <path>` — path to `templucide.json` (default: `templucide.json`)

## Config (`templucide.json`)

```json
{
  "output": "internal/shared/icons",
  "package": "icons",
  "lucide": "1.86.0",
  "icons": [
    "arrow-right",
    "mail"
  ]
}
```

- Set `"registry": true` (or pass `--registry` to `init` / `migrate`) to also generate `var ByName = map[string]Icon{...}`.
- Release tarballs are fetched directly over HTTP (no `git` dependency) and cached under your user cache directory.

## Generated Usage

`templucide` writes a single `icons.templ` file with variadic `templ.Attributes` and a first-class `Icon` function type:

```templ
package ui

import "your-module/internal/shared/icons"

// Static usage — attributes are optional
templ Header() {
	@icons.Search()
	@icons.Mail(templ.Attributes{"class": "icon", "aria-hidden": "true"})
}

// Dynamic usage — pass icons as values, no enum or switch needed
templ Button(icon icons.Icon, label string) {
	<button>
		@icon(templ.Attributes{"class": "icon"})
		<span>{ label }</span>
	</button>
}

templ Actions() {
	@Button(icons.ArrowRight, "Next")
}
```

## Migrating from `registry.templ`

If you have an existing directory with a legacy `registry.templ`:

```bash
templucide migrate internal/shared/icons
```

This reads your icon names and package name from `registry.templ`, creates `templucide.json`, writes the new `icons.templ`, and removes the obsolete `registry.templ` / `registry_templ.go` files. Pass `--lucide <version>` to pin a specific Lucide release.

## Testing

```bash
go test -race ./...

# Live GitHub integration test
go test -tags=integration ./cmd/templucide -run TestCLIWorkflowIntegration -count=1
```

## License

MIT — see [LICENSE](LICENSE). The original `riclib/lucide-templ-gen` license is preserved in [licenses/riclib/lucide-templ-gen/LICENSE](licenses/riclib/lucide-templ-gen/LICENSE).
