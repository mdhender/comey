// Copyright (c) 2026 Michael D Henderson.
// SPDX-License-Identifier: MIT

// Package config holds the application settings and wires them to ff/v4.
//
// A setting can come from four places. The first one that supplies a value
// wins:
//
//	Priority  Source
//	Highest   command line flag           --games-dir
//	2nd       process environment         COMEY_GAMES_DIR
//	3rd       environment files (.env)    COMEY_GAMES_DIR
//	4th       JSON config file            {"games-dir": "..."}
//	Lowest    the default in Default
//
// The environment files are loaded by github.com/maloquacious/dotenv, which
// copies them into the process environment without overwriting anything
// already set there. ff then reads the flags, the environment, and the
// config file, in that order of precedence.
//
// The environment files to load are chosen by the COMEY_ENV variable, which
// must be "development", "test", "production", or "agent". It defaults to
// "development". It can only be set in the process environment: it has to be
// known before any environment file is read, so it is neither a flag nor a
// key in the config file.
//
// A command uses the package like this:
//
//	cfg, err := config.Load()
//	if err != nil {
//		return err
//	}
//	fs := ff.NewFlagSet("comey")
//	cfg.Register(fs)
//	if err := ff.Parse(fs, os.Args[1:], config.Options()...); err != nil {
//		return err
//	}
//
// The same options can be passed to ff.Command.Parse or ParseAndRun.
package config

import (
	"cmp"
	"errors"
	"fmt"
	"io/fs"
	"os"

	"github.com/maloquacious/dotenv"
	"github.com/peterbourgon/ff/v4"
	"github.com/peterbourgon/ff/v4/ffjson"
)

const (
	// EnvVarPrefix is prepended to a flag's name to make the name of its
	// environment variable: the games-dir flag is COMEY_GAMES_DIR.
	EnvVarPrefix = "COMEY"

	// EnvVar names the variable that selects the environment files to load.
	EnvVar = EnvVarPrefix + "_ENV"

	// DefaultEnv is the environment used when EnvVar is unset or empty.
	DefaultEnv = "development"

	// FlagConfigFile is the flag that names the JSON config file.
	FlagConfigFile = "config"

	// FlagGamesDir is the flag that names the directory holding the games.
	FlagGamesDir = "games-dir"

	// DefaultGamesDir is the default directory holding the games.
	DefaultGamesDir = "games"
)

// Config holds the application settings.
type Config struct {
	// Env is the environment whose files were loaded. Load sets it from
	// EnvVar. It is not a flag.
	Env string

	// ConfigFile is the path of the JSON config file, or empty for none.
	ConfigFile string

	// GamesDir is the directory holding the games, the root of
	// games/{gameID}/{turnNo}.
	GamesDir string
}

// Default returns the settings used when no source supplies a value.
func Default() *Config {
	return &Config{
		Env:      DefaultEnv,
		GamesDir: DefaultGamesDir,
	}
}

// Load loads the environment files from the working directory into the
// process environment and returns the default settings. Call Register and
// then parse with Options to apply the flags, the environment, and the
// config file.
func Load() (*Config, error) {
	return LoadFS(os.DirFS("."))
}

// LoadFS is Load with the environment files read from the root of fsys.
//
// A directory that may not be searched is not an error: the settings then
// come from the process environment, the flags, and the config file alone.
func LoadFS(fsys fs.FS) (*Config, error) {
	cfg := Default()
	cfg.Env = cmp.Or(os.Getenv(EnvVar), DefaultEnv)
	err := dotenv.New(fsys).Load(cfg.Env)
	if err != nil && !errors.Is(err, dotenv.ErrClosedDirectory) {
		return nil, fmt.Errorf("%s=%q: %w", EnvVar, cfg.Env, err)
	}
	return cfg, nil
}

// Register adds a flag to fs for each setting. The current value of each
// setting is the flag's default, and parsing fs writes the result back into
// c.
func (c *Config) Register(fs *ff.FlagSet) {
	fs.StringVar(&c.ConfigFile, 0, FlagConfigFile, c.ConfigFile, "path of a JSON config file")
	fs.StringVar(&c.GamesDir, 0, FlagGamesDir, c.GamesDir, "directory holding the games")
}

// Options returns the ff options that make a parse read the environment
// variables and the JSON config file. A config file that is named but
// missing, or that holds a key that is not a flag, fails the parse.
func Options() []ff.Option {
	return []ff.Option{
		ff.WithEnvVarPrefix(EnvVarPrefix),
		ff.WithConfigFileFlag(FlagConfigFile),
		ff.WithConfigFileParser(ffjson.Parse),
	}
}
