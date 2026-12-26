// Copyright (c) 2026 Michael D Henderson.
// SPDX-License-Identifier: MIT

package config_test

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"

	"github.com/maloquacious/dotenv"
	"github.com/peterbourgon/ff/v4"

	"github.com/mdhender/comey/internal/config"
)

const gamesDirVar = "COMEY_GAMES_DIR"

// unsetenv removes the variables for the length of the test. The dotenv
// package writes to the process environment, so every variable a test may
// touch has to be listed for the original value to be restored.
func unsetenv(t *testing.T, keys ...string) {
	t.Helper()
	for _, key := range keys {
		t.Setenv(key, "") // registers the restore of the original value
		if err := os.Unsetenv(key); err != nil {
			t.Fatal(err)
		}
	}
}

// parse loads the settings from fsys and parses args the way a command will.
func parse(t *testing.T, fsys fs.FS, args ...string) (*config.Config, error) {
	t.Helper()
	cfg, err := config.LoadFS(fsys)
	if err != nil {
		t.Fatalf("LoadFS: %v", err)
	}
	flags := ff.NewFlagSet("comey")
	cfg.Register(flags)
	return cfg, ff.Parse(flags, args, config.Options()...)
}

// writeConfig writes a JSON config file and returns its path.
func writeConfig(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "comey.json")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestDefaults(t *testing.T) {
	unsetenv(t, config.EnvVar, gamesDirVar, "COMEY_CONFIG")
	cfg, err := parse(t, fstest.MapFS{})
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Env != config.DefaultEnv {
		t.Errorf("Env = %q, want %q", cfg.Env, config.DefaultEnv)
	}
	if cfg.GamesDir != config.DefaultGamesDir {
		t.Errorf("GamesDir = %q, want %q", cfg.GamesDir, config.DefaultGamesDir)
	}
	if cfg.ConfigFile != "" {
		t.Errorf("ConfigFile = %q, want empty", cfg.ConfigFile)
	}
}

func TestPrecedence(t *testing.T) {
	dotenvFiles := fstest.MapFS{
		".env": &fstest.MapFile{Data: []byte(gamesDirVar + "=from-dotenv\n")},
	}
	configFile := writeConfig(t, `{"games-dir": "from-config"}`)

	for _, tc := range []struct {
		name   string
		fsys   fs.FS
		setenv string // value of the process environment variable, if any
		args   []string
		want   string
	}{
		{
			name: "config file beats the default",
			fsys: fstest.MapFS{},
			args: []string{"--config", configFile},
			want: "from-config",
		},
		{
			name: "environment file beats the config file",
			fsys: dotenvFiles,
			args: []string{"--config", configFile},
			want: "from-dotenv",
		},
		{
			name:   "process environment beats the environment file",
			fsys:   dotenvFiles,
			setenv: "from-environ",
			args:   []string{"--config", configFile},
			want:   "from-environ",
		},
		{
			name:   "flag beats everything",
			fsys:   dotenvFiles,
			setenv: "from-environ",
			args:   []string{"--config", configFile, "--games-dir", "from-flag"},
			want:   "from-flag",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			unsetenv(t, config.EnvVar, gamesDirVar, "COMEY_CONFIG")
			if tc.setenv != "" {
				t.Setenv(gamesDirVar, tc.setenv)
			}
			cfg, err := parse(t, tc.fsys, tc.args...)
			if err != nil {
				t.Fatal(err)
			}
			if cfg.GamesDir != tc.want {
				t.Errorf("GamesDir = %q, want %q", cfg.GamesDir, tc.want)
			}
		})
	}
}

func TestConfigFileFromEnvironment(t *testing.T) {
	unsetenv(t, config.EnvVar, gamesDirVar)
	configFile := writeConfig(t, `{"games-dir": "from-config"}`)
	t.Setenv("COMEY_CONFIG", configFile)
	cfg, err := parse(t, fstest.MapFS{})
	if err != nil {
		t.Fatal(err)
	}
	if cfg.ConfigFile != configFile {
		t.Errorf("ConfigFile = %q, want %q", cfg.ConfigFile, configFile)
	}
	if cfg.GamesDir != "from-config" {
		t.Errorf("GamesDir = %q, want from-config", cfg.GamesDir)
	}
}

func TestConfigFileErrors(t *testing.T) {
	for _, tc := range []struct {
		name string
		path func(t *testing.T) string
	}{
		{
			name: "missing file",
			path: func(t *testing.T) string { return filepath.Join(t.TempDir(), "missing.json") },
		},
		{
			name: "unknown key",
			path: func(t *testing.T) string { return writeConfig(t, `{"no-such-setting": "x"}`) },
		},
		{
			name: "not JSON",
			path: func(t *testing.T) string { return writeConfig(t, `games-dir = x`) },
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			unsetenv(t, config.EnvVar, gamesDirVar, "COMEY_CONFIG")
			if _, err := parse(t, fstest.MapFS{}, "--config", tc.path(t)); err == nil {
				t.Fatal("parse succeeded, want an error")
			}
		})
	}
}

func TestEnvSelectsFiles(t *testing.T) {
	unsetenv(t, gamesDirVar, "COMEY_CONFIG")
	t.Setenv(config.EnvVar, "test")
	fsys := fstest.MapFS{
		".env.test":        &fstest.MapFile{Data: []byte(gamesDirVar + "=from-test\n")},
		".env.development": &fstest.MapFile{Data: []byte(gamesDirVar + "=from-development\n")},
	}
	cfg, err := parse(t, fsys)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Env != "test" {
		t.Errorf("Env = %q, want test", cfg.Env)
	}
	if cfg.GamesDir != "from-test" {
		t.Errorf("GamesDir = %q, want from-test", cfg.GamesDir)
	}
}

func TestUnknownEnv(t *testing.T) {
	t.Setenv(config.EnvVar, "staging")
	_, err := config.LoadFS(fstest.MapFS{})
	if !errors.Is(err, dotenv.ErrUnknownEnvironment) {
		t.Fatalf("LoadFS error = %v, want %v", err, dotenv.ErrUnknownEnvironment)
	}
}
