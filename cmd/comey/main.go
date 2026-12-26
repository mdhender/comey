// Copyright (c) 2026 Michael D Henderson.
// SPDX-License-Identifier: MIT

// Command comey is the gamemaster's command line for the Comey engine.
//
// Application output, such as the version, is written to stdout. Logging is
// written to stderr with log/slog.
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

	"github.com/mdhender/comey"
	"github.com/mdhender/comey/internal/config"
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

	rootFlags := ff.NewFlagSet("comey")
	cfg.Register(rootFlags)
	root := &ff.Command{
		Name:      "comey",
		Usage:     "comey [FLAGS] <SUBCOMMAND> ...",
		ShortHelp: "the gamemaster's command line for the Comey engine",
		Flags:     rootFlags,
		Subcommands: []*ff.Command{
			newVersionCommand(rootFlags, stdout),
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

// newVersionCommand returns the command that prints the version to stdout.
func newVersionCommand(parent *ff.FlagSet, stdout io.Writer) *ff.Command {
	flags := ff.NewFlagSet("version").SetParent(parent)
	full := flags.BoolLong("full", "show the full version, including the build metadata")
	return &ff.Command{
		Name:      "version",
		Usage:     "comey version [--full]",
		ShortHelp: "print the version",
		Flags:     flags,
		Exec: func(ctx context.Context, args []string) error {
			if len(args) != 0 {
				return fmt.Errorf("version: unexpected argument %q", args[0])
			}
			v := comey.Version()
			text := v.Short()
			if *full {
				text = v.String()
			}
			_, err := fmt.Fprintln(stdout, text)
			return err
		},
	}
}
