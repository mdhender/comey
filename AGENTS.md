# AGENTS.md

This file provides guidance to coding agents when working in this repository.

## What Comey is

Comey is the engine for the game medokh.
It includes a command line interface for the GM (gamemaster) to create new games, manage players, run turns, and distribute turn results.

## Status

This repository is at its very beginning: a root package that reports the version, two internal helper packages, the `comey` command line with only a `version` command, and the `genesis` command line, which converts a Worldographer map into the world map and exports a game's world map back to Worldographer.
The rest of the CLI, the turn engine, and the data storage described below are not implemented yet.
`README.md` describes the project for people.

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
go test ./features -v                      # the feature files, step by step
go test ./features -run 'TestFeatures/A_new_game'    # a single scenario
go build -o tmp/comey ./cmd/comey          # tmp/ is ignored by git
go build -o tmp/genesis ./cmd/genesis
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
  The build metadata is `semver.Commit()`, the short commit hash that `go build` stamps into the binary.
  It is empty under `go run` and `go test`, which do not stamp, so the full version then equals the short one.
- `cmd/comey` is the gamemaster's command line, built on `ff.Command`.
  `run` in `main.go` takes the arguments and the two writers and returns the exit code, which is how the tests drive it.
  Application output, such as the version, goes to stdout.
  Logging goes to stderr through `log/slog`; do not print diagnostics with `fmt`.
  A subcommand's flag set is created with `SetParent` on the root flag set, so it inherits the settings from `internal/config`.
- `features` holds the behaviour specifications: Gherkin `.feature` files run by `github.com/cucumber/godog` through `go test`.
  The feature files are the specification of the engine's rules, so write the scenario first and then the code that makes it pass.
  `features_test.go` holds the suite and the `world` struct, the state of one scenario; every scenario gets a new one with its own temporary directory.
  Step definitions live beside it in one `{feature}_steps_test.go` file per feature, and call the engine packages directly rather than the command line.
  The suite is strict: a step with no definition fails the run.
  A `When` step that may fail records its error in the world and returns nil, so that a `Then` step can state the expected outcome.
- `internal/coords` owns hex coordinates.
  People name a hex by its (x,y), a `coords.Coord`: (0,0) is the lower left corner of the map, x grows east and y grows north.
  Orders, reports, and data files all use (x,y).
  The engine names a hex by its `hexg.Hex`, the (q,r) coordinates of `github.com/maloquacious/hexg`, and does all hex arithmetic there.
  Never do arithmetic on (x,y): the neighbours of a hex depend on whether its column is odd or even.
  Convert only at the boundaries, with a `coords.Grid`: when reading orders and data files, and when writing reports and data files.
  Step to a neighbour with `coords.Neighbor` and a `coords.Direction`, and test for the edge of the map with `Grid.Contains` or `Grid.ContainsHex`.
  The (q,r) frame is the one `wxx` gives a column-oriented map (odd-q, rows numbered from the top), so `genesis` takes `Tile_t.Coords` as it is.
- `cmd/genesis` is the command line that sets up new games, built the same way as `cmd/comey`.
  Its commands so far are `genesis convert map --input <map.wxx> --output <world-map.json> --worldographer-configuration <worldographer.json>` and `genesis export map --game <gameID> [--output <map.wxx>] --worldographer-configuration <worldographer.json>`.
- `internal/genesis` holds what `cmd/genesis` does.
  `ConvertMapFile` reads a Worldographer map with `github.com/maloquacious/wxx` (`xmlio.ReadFile`) and writes the world map as JSON, one hex per line, each named by its (x,y) and sorted by x and then y.
  In memory the world map is keyed by `hexg.Hex`.
  The Worldographer map must be 100 columns by 100 rows and oriented by columns.
  The Worldographer configuration is a JSON file whose `import` object maps Worldographer terrain names to world map terrain; the key `*` matches any terrain not named, and without it an unnamed terrain is an error.
  Nothing is written unless the whole map converts.
  `ExportGameMap` goes the other way: it reads `{games-dir}/{gameID}/data/world-map.json` and writes `{games-dir}/{gameID}/reports/world-map.wxx`, or the file `--output` names.
  The configuration's `export` object maps each world map terrain to the Worldographer terrain that draws it, and each of those must convert back to the same terrain, so that converting an export gives back the world map.
  Tests build their Worldographer maps with `xmlio.NewMap` and `xmlio.WriteFile` rather than checked-in `.wxx` files.
  The `wxx` dependency is pinned to a beta release, because the last stable release cannot read Worldographer 2.09 files.
- `internal/cerrs` defines `cerrs.Error`, a string type implementing `error`.
  Declare sentinel errors as constants of this type rather than with `errors.New`:

  ```go
  const ErrInvalidOrder = cerrs.Error("invalid order")
  ```

  They work with `errors.Is` through `%w` wrapping.
- `internal/config` holds the application settings in `config.Config` and wires them to `github.com/peterbourgon/ff/v4`.
  It is ready for the command line utilities, which do not exist yet.
  A command calls `config.Load()`, then `cfg.Register(fs)` on its `ff.FlagSet`, then parses with `config.Options()...`.
  The precedence is flag, process environment, `.env` files, JSON config file (`--config`), default.
  `config.Load` reads the `.env` files with `github.com/maloquacious/dotenv`; `COMEY_ENV` selects which ones and defaults to `development`.
  Environment variables are the flag name with a `COMEY_` prefix (`--games-dir` is `COMEY_GAMES_DIR`), and config file keys are the flag names.
  To add a setting, add a field to `Config`, a default in `Default`, and a flag in `Register`.
  The tests change the process environment, so they must not use `t.Parallel`.

## Conventions

- Markdown files have one sentence per line, to make diffs easier to read.
- Every Go file starts with the licence header:

  ```go
  // Copyright (c) 2026 Michael D Henderson.
  // SPDX-License-Identifier: MIT
  ```

- The environment files `.env` and `.env.{development,test,production,agent}` are checked in and must never hold secrets.
  Secrets go in `.env.local` or `.env.{env}.local`, which git ignores.
  The `agent` environment (`COMEY_ENV=agent`) is reserved for coding agents.
  Agents are allowed to read and write `.env.agent`, and to read and write secrets in `.env.agent.local`.
- Tests live in the external test package (`package cerrs_test`).
- The terrains of the game are always named in the plural: forested hills, forests, hills, lakes, mountains, plains, seas, wastelands, and voids.
- `notes.md` holds the designer's notes on the game for people.
  The feature files are authoritative; keep the notes in step with them when a rule changes.
- Feature files speak in the game's terms, so they name hexes by (x,y).
  Step definitions for a data file read the file itself rather than loading it through the engine, so that they check what was written.
- `.gitignore` excludes `.claude/`, `.codex/`, `.cursor/`, `tmp/`, and `go.work`; anything put there stays local.
