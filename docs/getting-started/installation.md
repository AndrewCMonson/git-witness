# Installation

## Go Install

The quickest way to install git-witness:

```bash
go install github.com/andrewmonson/git-witness/cmd/git-witness@latest
```

This places the binary in your `$GOPATH/bin`. Ensure that directory is on your `PATH`.

## Build from Source

```bash
git clone https://github.com/andrewmonson/git-witness.git
cd git-witness
make build
export PATH="$(pwd)/bin:$PATH"
```

Or install to a system-wide location:

```bash
make install
```

This copies the binary to `$GOPATH/bin` or `/usr/local/bin`.

## Homebrew

!!! note "Coming soon"
    A Homebrew tap is configured but not yet published. Once available:

    ```bash
    brew install andrewmonson/tap/git-witness
    ```

## Verify Installation

After installing, verify git-witness is working:

```bash
git witness --version
```

You should see output like:

```
git-witness dev (commit: abc1234, built: 2026-02-17T00:00:00Z)
```

Since git-witness installs as a git porcelain extension, you can also run:

```bash
git witness --help
```

This lists all available subcommands.

## Requirements

- **Go 1.25.0+** (for building from source)
- **Git** (git-witness operates on git repositories)
