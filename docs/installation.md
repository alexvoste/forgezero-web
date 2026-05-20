## Installation

### Option 1 – Go install (recommended)

```bash
go install github.com/forgezero-cli/ForgeZero/cmd/fz@latest
```

#### Make sure $GOPATH/bin is in your PATH

### Option 2 – Download pre‑built binary

Download the latest release for your OS from GitHub Releases.

Extract the archive and move the fz binary to a directory in your PATH, e.g.:

```bash
sudo mv fz /usr/local/bin/
```

### Option 3 – Build from source

```bash
git clone https://github.com/forgezero-cli/ForgeZero.git
cd ForgeZero
go build -o fz ./cmd/fz
sudo mv fz /usr/local/bin/
```

### Verify installation

```bash
fz -v
```

### Should output fz version 2.1.0 (or later)

Quick start

```bash

fz -asm hello.asm
./hello
```

