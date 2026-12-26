// Copyright (c) 2026 Michael D Henderson.
// SPDX-License-Identifier: MIT

// Command genesis sets up new games for the Comey engine.
//
// Application output is written to stdout. Logging is written to stderr
// with log/slog.
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"

	"github.com/peterbourgon/ff/v4"
	"github.com/peterbourgon/ff/v4/ffhelp"

	"github.com/mdhender/comey/internal/config"
	"github.com/mdhender/comey/internal/genesis"
)

func main() {
	os.Exit(run(context.Background(), os.Args[1:], os.Stdout, os.Stderr))
}

// run executes the command line and returns the process exit code: 0 for
// success or a request for help, 1 for a failure, and 2 for a usage error.
func run(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	logger := slog.New(slog.NewTextHandler(stderr, nil))
	slog.SetDefault(logger)

	cfg, err := config.Load()
	if err != nil {
		logger.Error("load configuration", "err", err)
		return 1
	}

	rootFlags := ff.NewFlagSet("genesis")
	cfg.Register(rootFlags)
	root := &ff.Command{
		Name:      "genesis",
		Usage:     "genesis [FLAGS] <SUBCOMMAND> ...",
		ShortHelp: "set up new games for the Comey engine",
		Flags:     rootFlags,
		Subcommands: []*ff.Command{
			newConvertCommand(rootFlags),
			newCreateCommand(rootFlags),
			newExportCommand(rootFlags, cfg),
		},
	}

	err = root.Parse(args, config.Options()...)
	if err == nil {
		err = root.Run(ctx)
	}
	switch {
	case err == nil:
		return 0
	case errors.Is(err, ff.ErrHelp):
		fmt.Fprintf(stderr, "%s\n", ffhelp.Command(root.GetSelected()))
		return 0
	case errors.Is(err, ff.ErrNoExec):
		// A command that only groups subcommands was run without one.
		fmt.Fprintf(stderr, "%s\n", ffhelp.Command(root.GetSelected()))
		return 2
	default:
		logger.Error("command failed", "err", err)
		return 1
	}
}

// newConvertCommand returns the command that groups the conversions.
func newConvertCommand(parent *ff.FlagSet) *ff.Command {
	flags := ff.NewFlagSet("convert").SetParent(parent)
	return &ff.Command{
		Name:      "convert",
		Usage:     "genesis convert <SUBCOMMAND> ...",
		ShortHelp: "convert the gamemaster's files into game data",
		Flags:     flags,
		Subcommands: []*ff.Command{
			newConvertMapCommand(flags),
		},
	}
}

// newConvertMapCommand returns the command that converts a Worldographer
// map into the world map.
func newConvertMapCommand(parent *ff.FlagSet) *ff.Command {
	flags := ff.NewFlagSet("map").SetParent(parent)
	input := flags.StringLong("input", "", "path of the Worldographer map (.wxx) to convert")
	output := flags.StringLong("output", "", "path of the world map (.json) to write")
	configuration := flags.StringLong("worldographer-configuration", "", "path of the Worldographer configuration (.json)")
	return &ff.Command{
		Name:      "map",
		Usage:     "genesis convert map --input <PATH> --output <PATH> --worldographer-configuration <PATH>",
		ShortHelp: "convert a Worldographer map into the world map",
		Flags:     flags,
		Exec: func(ctx context.Context, args []string) error {
			if len(args) != 0 {
				return fmt.Errorf("convert map: unexpected argument %q", args[0])
			}
			for _, required := range []struct{ name, value string }{
				{"input", *input},
				{"output", *output},
				{"worldographer-configuration", *configuration},
			} {
				if required.value == "" {
					return fmt.Errorf("convert map: --%s is required", required.name)
				}
			}
			if err := genesis.ConvertMapFile(*input, *output, *configuration); err != nil {
				return fmt.Errorf("convert map: %w", err)
			}
			return nil
		},
	}
}

func newCreateCommand(parent *ff.FlagSet) *ff.Command {
	flags := ff.NewFlagSet("create").SetParent(parent)
	return &ff.Command{
		Name:      "create",
		Usage:     "genesis create <SUBCOMMAND> ...",
		ShortHelp: "create files for the game designer",
		Flags:     flags,
		Subcommands: []*ff.Command{
			newCreateMapCommand(flags),
		},
	}
}

func newCreateMapCommand(parent *ff.FlagSet) *ff.Command {
	flags := ff.NewFlagSet("map").SetParent(parent)
	regions := flags.StringLong("regions", "", "path of the regions file (.json)")
	configuration := flags.StringLong("worldographer-configuration", "", "path of the Worldographer configuration (.json)")
	output := flags.StringLong("output", "", "path of the Worldographer map (.wxx) to write")
	return &ff.Command{
		Name:      "map",
		Usage:     "genesis create map --regions <PATH> --worldographer-configuration <PATH> --output <PATH>",
		ShortHelp: "create a Worldographer map from each region's dominant terrain",
		Flags:     flags,
		Exec: func(ctx context.Context, args []string) error {
			if len(args) != 0 {
				return fmt.Errorf("create map: unexpected argument %q", args[0])
			}
			for _, required := range []struct{ name, value string }{
				{"regions", *regions},
				{"worldographer-configuration", *configuration},
				{"output", *output},
			} {
				if required.value == "" {
					return fmt.Errorf("create map: --%s is required", required.name)
				}
			}
			if err := genesis.CreateMapFile(*regions, *output, *configuration); err != nil {
				return fmt.Errorf("create map: %w", err)
			}
			return nil
		},
	}
}

// newExportCommand returns the command that groups the exports of game
// data. The games are in cfg.GamesDir, which is set when the command line
// is parsed.
func newExportCommand(parent *ff.FlagSet, cfg *config.Config) *ff.Command {
	flags := ff.NewFlagSet("export").SetParent(parent)
	return &ff.Command{
		Name:      "export",
		Usage:     "genesis export <SUBCOMMAND> ...",
		ShortHelp: "export game data for the gamemaster's tools",
		Flags:     flags,
		Subcommands: []*ff.Command{
			newExportMapCommand(flags, cfg),
		},
	}
}

// newExportMapCommand returns the command that exports the world map of a
// game as a Worldographer map in the game's reports folder.
func newExportMapCommand(parent *ff.FlagSet, cfg *config.Config) *ff.Command {
	flags := ff.NewFlagSet("map").SetParent(parent)
	game := flags.StringLong("game", "", "ID of the game whose world map to export")
	output := flags.StringLong("output", "", "path of the Worldographer map (.wxx) to write (default: world-map.wxx in the game's reports folder)")
	configuration := flags.StringLong("worldographer-configuration", "", "path of the Worldographer configuration (.json)")
	return &ff.Command{
		Name:      "map",
		Usage:     "genesis export map --game <ID> [--output <PATH>] --worldographer-configuration <PATH>",
		ShortHelp: "export the world map of a game as a Worldographer map",
		Flags:     flags,
		Exec: func(ctx context.Context, args []string) error {
			if len(args) != 0 {
				return fmt.Errorf("export map: unexpected argument %q", args[0])
			}
			for _, required := range []struct{ name, value string }{
				{"game", *game},
				{"worldographer-configuration", *configuration},
			} {
				if required.value == "" {
					return fmt.Errorf("export map: --%s is required", required.name)
				}
			}
			if err := genesis.ExportGameMap(cfg.GamesDir, *game, *output, *configuration); err != nil {
				return fmt.Errorf("export map: %w", err)
			}
			return nil
		},
	}
}
