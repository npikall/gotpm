<p align="center">
  <img src="docs/content/assets/logo.svg" width="260" alt="GoTPM logo">
</p>

# GoTPM

[![Go Test](https://github.com/npikall/gotpm/actions/workflows/test.yml/badge.svg)](https://github.com/npikall/gotpm/actions/workflows/test.yml)
[![golangci-lint](https://github.com/npikall/gotpm/actions/workflows/lint.yml/badge.svg)](https://github.com/npikall/gotpm/actions/workflows/lint.yml)

A minimal Typst Package Manager written in Go.

---

This tool is for developers working on packages for [Typst]. It will make
testing your package easy, as it allows you to install the package locally and
use it.

## Features

- Install, uninstall and list local packages, from a directory or git repository
- Pin git dependencies in a `gotpm.lock` and reproduce them with `gotpm sync`
- Install and pin fonts from Google Fonts
- Run a project's pinned Typst compiler with `gotpm run`
- Check that imports resolve and bump package versions
- Publish packages to the Typst Universe, also from GitHub Actions

---

<img class="shadow" src="https://github.com/npikall/gotpm/raw/master/docs/content/assets/casette.gif">

## Installation

<!-- --8<-- [start:installation] -->

### Unix

**Homebrew:**

```bash
# Short form
brew install npikall/tap/gotpm

# Long form
brew tap npikall/tap && brew install gotpm
```

**Shell:**

```bash
curl -sSfL https://github.com/npikall/gotpm/releases/latest/download/install.sh | sh
```

### Windows

```powershell
powershell -ExecutionPolicy ByPass -c "irm https://github.com/npikall/gotpm/releases/latest/download/install.ps1 | iex"
```

### Install with Go

```bash
go install github.com/npikall/gotpm@latest
```

### Download Binary

Download the binary from
[GitHub Releases](https://github.com/npikall/gotpm/releases/latest) and place it
in your `$PATH`.

### Build from Source

```bash
git clone https://github.com/npikall/gotpm.git
cd gotpm
task install # or read the Taskfile.yml to do build and install manually
```

<!-- --8<-- [end:installation] -->

## Comparison

See how GoTPM [compares with other tools](docs/content/comparison.md), including
benchmarks.

![Gopher](https://raw.githubusercontent.com/egonelbre/gophers/master/.thumb/vector/projects/network-side.png)

[Typst]: https://typst.app
