# ForgeZero Documentation & Blog Site (NEXUS)

The official high-performance, lightweight documentation site for [ForgeZero](https://github.com/forgezero-cli/ForgeZero).

Built with *Go*, *HTMX*, and *Tailwind CSS*. Designed for the NEXUS 2.0.0 release.

## Features

- *Zero-overhead:* Single statically linked binary.
- *Embedded Content:* Documentation is embedded directly into the binary using `go:embed`.
- *Modern UI:* Dark-mode primary, optimized JetBrains Mono typography.
- *Performant:* BLAKE3-fast (okay, maybe just fast Go `http` server).

## Quick Start

1. Ensure `forgezero-complete.md` is in the root (or embedded).
2. Build the binary:
