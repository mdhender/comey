# Comey

Comey is the engine for the game medokh.
It will include a command line interface for the GM (gamemaster) to create new games, manage players, run turns, and distribute turn results.

## Status: vaporware

None of that exists yet.
Comey is currently vaporware, created by a programmer who specializes in vaporware and in wandering off to pursue shiny things.
Expect a slow pace and late deliveries.

What is actually here today:

- a package that reports the version;
- a constant error type;
- a configuration package;
- a command line that can print its own version and nothing else;
- a `genesis` command line that creates Worldographer maps from regions and converts between Worldographer and the game's world map.

## The plan

All game data will be stored as flat files, either JSON or JSONL.
There is no database.

Each game keeps one folder per turn:

```text
games/{gameID}/{turnNo}/data
games/{gameID}/{turnNo}/orders
games/{gameID}/{turnNo}/reports
```

- Turn 0 is the setup and initialization turn.
- The data in a turn's folder is the state at the start of that turn.
- Reports are generated against that data, and orders execute against it.
- The results of running Turn N are stored in Turn N+1's folder.

## Building

Comey needs Go 1.27.5 or later.

```sh
go build ./...
go test ./...
```

The `comey` command can only print its version:

```sh
go build -o tmp/comey ./cmd/comey
tmp/comey version           # the short version
tmp/comey version --full    # with the build metadata
```

To create a starting map for the designer, build Genesis and run:

```sh
go build -o tmp/genesis ./cmd/genesis
tmp/genesis create map \
    --regions games/tidepool/data/regions.json \
    --worldographer-configuration games/tidepool/data/worldographer.json \
    --output games/tidepool/reports/tidepool.wxx
```

Genesis fills each region with its `dominant-terrain` using the configuration's `export` table.
The regions must cover the 100 by 100 map exactly once, including both `bounds.min` and `bounds.max` in each region.
Open the result in Worldographer and save edits under a different name if you plan to rerun the command.

Genesis converts a 100 by 100, column-oriented Worldographer map into the world map:

```sh
tmp/genesis convert map \
    --input games/maps/comey-flat-savanna.wxx \
    --output games/tidepool/data/world-map.json \
    --worldographer-configuration games/maps/worldographer.json
```

The Worldographer configuration maps Worldographer terrain names to the terrain of the world map; `*` matches any terrain not named:

```json
{
  "import": {
    "Blank": "voids",
    "Classic/Flat Savanna": "plains",
    "*": "unknown"
  },
  "export": {
    "plains": "Classic/Flat Savanna",
    "voids": "Blank",
    "unknown": "Classic/Mountains Lava"
  }
}
```

Genesis can also export a game's world map back to Worldographer, to check it there.
It reads `games/{gameID}/data/world-map.json` and writes `games/{gameID}/reports/world-map.wxx`, or the file `--output` names:

```sh
tmp/genesis export map --game tidepool --worldographer-configuration games/maps/worldographer.json
```

The `export` table of the configuration names the Worldographer terrain that draws each terrain of the world map.
Each must convert back to the same terrain through the `import` table, so that converting the exported map gives back the world map.

The behaviour is specified by the feature files in `features`, which `go test ./...` runs.

## Configuration

Settings will come from command line flags, environment variables with a `COMEY_` prefix, `.env` files, or a JSON config file, in that order of precedence.
`COMEY_ENV` selects which `.env` files are loaded: `development` (the default), `test`, `production`, or `agent`.
The `.env` files in the repository are checked in and never hold secrets; secrets go in the `.local` variants, which git ignores.

## Contributing

Coding agents should read [AGENTS.md](AGENTS.md).

## License

MIT.
See [LICENSE](LICENSE).
