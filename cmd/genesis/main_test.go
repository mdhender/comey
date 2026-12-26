// Copyright (c) 2026 Michael D Henderson.
// SPDX-License-Identifier: MIT

package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/maloquacious/wxx/xmlio"

	"github.com/mdhender/comey/internal/genesis"
)

func TestRun(t *testing.T) {
	// The settings come from the environment files in the working
	// directory, so run in an empty one.
	dir := t.TempDir()
	t.Chdir(dir)

	// A Worldographer map of the right size, every hex Blank, and one that
	// is too small.
	writeMap(t, "map.wxx", genesis.MapColumns, genesis.MapRows)
	writeMap(t, "small.wxx", 10, 10)
	if err := os.WriteFile("worldographer.json", []byte(`{"terrain":{"Blank":"voids"}}`), 0o644); err != nil {
		t.Fatal(err)
	}

	convert := func(input, output, configuration string) []string {
		return []string{"convert", "map", "--input", input, "--output", output, "--worldographer-configuration", configuration}
	}
	for _, tc := range []struct {
		name       string
		args       []string
		wantCode   int
		wantStderr string // a substring; empty means stderr must be empty
		wantOutput string // a file that must exist afterwards
	}{
		{name: "convert map", args: convert("map.wxx", "out/data/world-map.json", "worldographer.json"), wantOutput: "out/data/world-map.json"},
		{name: "wrong size", args: convert("small.wxx", "small.json", "worldographer.json"), wantCode: 1, wantStderr: "invalid map size"},
		{name: "missing map", args: convert("nope.wxx", "nope.json", "worldographer.json"), wantCode: 1, wantStderr: "nope.wxx"},
		{name: "missing configuration", args: convert("map.wxx", "nope.json", "nope.json"), wantCode: 1, wantStderr: "nope.json"},
		{name: "no input", args: []string{"convert", "map", "--output", "x.json", "--worldographer-configuration", "worldographer.json"}, wantCode: 1, wantStderr: "--input is required"},
		{name: "no output", args: []string{"convert", "map", "--input", "map.wxx", "--worldographer-configuration", "worldographer.json"}, wantCode: 1, wantStderr: "--output is required"},
		{name: "no configuration", args: []string{"convert", "map", "--input", "map.wxx", "--output", "x.json"}, wantCode: 1, wantStderr: "--worldographer-configuration is required"},
		{name: "unexpected argument", args: append(convert("map.wxx", "x.json", "worldographer.json"), "extra"), wantCode: 1, wantStderr: "unexpected argument"},
		{name: "convert map help", args: []string{"convert", "map", "--help"}, wantStderr: "--worldographer-configuration"},
		{name: "convert without subcommand", args: []string{"convert"}, wantCode: 2, wantStderr: "SUBCOMMAND"},
		{name: "no subcommand", wantCode: 2, wantStderr: "SUBCOMMAND"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			code := run(t.Context(), tc.args, &stdout, &stderr)
			if code != tc.wantCode {
				t.Errorf("exit code = %d, want %d", code, tc.wantCode)
			}
			if got := stdout.String(); got != "" {
				t.Errorf("stdout = %q, want empty", got)
			}
			got := stderr.String()
			if tc.wantStderr == "" && got != "" {
				t.Errorf("stderr = %q, want empty", got)
			}
			if !strings.Contains(got, tc.wantStderr) {
				t.Errorf("stderr = %q, want it to contain %q", got, tc.wantStderr)
			}
			if tc.wantOutput != "" {
				world, err := genesis.LoadWorldMap(filepath.FromSlash(tc.wantOutput))
				if err != nil {
					t.Fatal(err)
				}
				if got, want := len(world.Hexes), genesis.MapColumns*genesis.MapRows; got != want {
					t.Errorf("world map has %d hexes, want %d", got, want)
				}
			}
		})
	}

	// A failed conversion must not leave a world map behind.
	for _, name := range []string{"small.json", "nope.json", "x.json"} {
		if _, err := os.Stat(name); err == nil {
			t.Errorf("%s was written by a failed conversion", name)
		}
	}
}

// writeMap writes a Worldographer map with every hex Blank.
func writeMap(t *testing.T, path string, columns, rows int) {
	t.Helper()
	m, err := xmlio.NewMap(columns, rows)
	if err != nil {
		t.Fatal(err)
	}
	if err := xmlio.WriteFile(path, m, xmlio.CurrentApp()); err != nil {
		t.Fatal(err)
	}
}
