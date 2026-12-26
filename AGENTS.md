# AGENTS.md

This file provides guidance to coding agents when working in this repository.

## What Comey is

Comey is the engine for the game medokh.
It includes a command line interface for the GM (gamemaster) to create new games, manage players, run turns, and distribute turn results.

## Status

This repository is at its very beginning: a root package that reports the version, and one internal helper package.
The CLI, the turn engine, and the data storage described below are not implemented yet.
There is no README.

## Data model

All data is stored as flat files, either JSON or JSONL.
There is no database.

The folder structure is `games/{gameID}/{turnNo}/{data,orders,reports}`.

- Turn 0 is the setup and initialization turn.
- The data in Turn N's folder (for example `games/1/4/data`) is the state at the start of Turn N.
- Reports for Turn N are generated against that data.
- Orders for Turn N execute against that data.
- The results of running Turn N are stored in Turn N+1's folder (`games/1/5/data`).

Running a turn therefore reads from Turn N and writes to Turn N+1; it never rewrites Turn N's data.

## Commands

```sh
go build ./...
go vet ./...
go test ./...
go test ./internal/cerrs -run TestError    # a single test
```

Go 1.27.5 (see `go.mod`).
There is no Makefile or linter configuration.

## Workflow

This project does not use CI or GitHub Actions, so the local test run is the only gate.
We do not use branches: commit to `main` only.
Agents may commit directly to `main` and push, provided both of these hold:

- Semver rules are followed: `version.go` is bumped for code changes.
  A bump for documentation-only changes is optional.
- All tests are green (`go test ./...`).

## Layout

- Module `github.com/mdhender/comey`; the root package is `comey`.
- `version.go` holds the version as a `github.com/maloquacious/semver` `Version` value, exposed through `comey.Version()`.
  Bump the version there.
- `internal/cerrs` defines `cerrs.Error`, a string type implementing `error`.
  Declare sentinel errors as constants of this type rather than with `errors.New`:

  ```go
  const ErrInvalidOrder = cerrs.Error("invalid order")
  ```

  They work with `errors.Is` through `%w` wrapping.

## Conventions

- Markdown files have one sentence per line, to make diffs easier to read.
- Every Go file starts with the licence header:

  ```go
  // Copyright (c) 2026 Michael D Henderson.
  // SPDX-License-Identifier: MIT
  ```

- Tests live in the external test package (`package cerrs_test`).
- `.gitignore` excludes `.claude/`, `.codex/`, `.cursor/`, `tmp/`, and `go.work`; anything put there stays local.
