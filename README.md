# Commit Author Manager (cam)

A cross-platform CLI tool to seamlessly manage and switch local Git configurations to commit as different authors.

## Installation

### Method 1: Go Install
```bash
go install github.com/christianmz565/commit-author-manager/cmd/cam@latest
```

### Method 2: Nix
```bash
nix run github:christianmz565/commit-author-manager#cam -- --help
```

## Usage

Initialize the configuration inside a Git repository (creates `.cam.json` at the root):
```bash
cam init
```

Register your current Git user identity to a shorthand code (e.g., `jd`):
```bash
cam register jd
```

Remove a registered author:
```bash
cam remove jd
```

Commit as a registered author (passes all flags to `git commit`):
```bash
cam commit jd -m "Fix critical bug" --no-verify
```
