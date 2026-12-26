// Copyright (c) 2026 Michael D Henderson.
// SPDX-License-Identifier: MIT

package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/mdhender/comey"
)

func TestRun(t *testing.T) {
	// The settings come from the environment files in the working
	// directory, so run in an empty one.
	t.Chdir(t.TempDir())

	v := comey.Version()
	for _, tc := range []struct {
		name       string
		args       []string
		wantCode   int
		wantStdout string
		wantStderr string // a substring; empty means stderr must be empty
	}{
		{name: "short version", args: []string{"version"}, wantStdout: v.Short() + "\n"},
		{name: "full version", args: []string{"version", "--full"}, wantStdout: v.String() + "\n"},
		{name: "version help", args: []string{"version", "--help"}, wantStderr: "--full"},
		{name: "root help", args: []string{"--help"}, wantStderr: "version"},
		{name: "no subcommand", wantCode: 2, wantStderr: "SUBCOMMAND"},
		{name: "unexpected argument", args: []string{"version", "extra"}, wantCode: 1, wantStderr: "unexpected argument"},
		{name: "unknown flag", args: []string{"version", "--nope"}, wantCode: 1, wantStderr: "unknown flag"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			code := run(t.Context(), tc.args, &stdout, &stderr)
			if code != tc.wantCode {
				t.Errorf("exit code = %d, want %d", code, tc.wantCode)
			}
			if got := stdout.String(); got != tc.wantStdout {
				t.Errorf("stdout = %q, want %q", got, tc.wantStdout)
			}
			got := stderr.String()
			if tc.wantStderr == "" && got != "" {
				t.Errorf("stderr = %q, want empty", got)
			}
			if !strings.Contains(got, tc.wantStderr) {
				t.Errorf("stderr = %q, want it to contain %q", got, tc.wantStderr)
			}
		})
	}
}
