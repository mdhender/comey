// Copyright (c) 2026 Michael D Henderson.
// SPDX-License-Identifier: MIT

// Package features_test runs the Gherkin feature files in this folder
// against the engine with godog. The feature files are the specification;
// the step definitions beside them give each line its meaning.
package features_test

import (
	"context"
	"os"
	"testing"

	"github.com/cucumber/godog"
)

// TestFeatures runs every feature file in this folder. Each scenario is a
// subtest, so one can be run alone:
//
//	go test ./features -run 'TestFeatures/A_new_game'
func TestFeatures(t *testing.T) {
	suite := godog.TestSuite{
		ScenarioInitializer: initializeScenario,
		Options: &godog.Options{
			Format:   "pretty",
			Paths:    []string{"."},
			TestingT: t,
			// A step with no definition fails the run.
			Strict: true,
		},
	}
	if suite.Run() != 0 {
		t.Fatal("feature tests failed")
	}
}

// world is the state of one scenario. Every scenario gets a new one, with
// its own directory for the files it reads and writes.
type world struct {
	dir string

	coords  coordsWorld
	genesis genesisWorld
}

// initializeScenario gives the scenario a new world and registers the step
// definitions against it.
func initializeScenario(sc *godog.ScenarioContext) {
	w := &world{}
	sc.Before(func(ctx context.Context, _ *godog.Scenario) (context.Context, error) {
		dir, err := os.MkdirTemp("", "comey-features-")
		w.dir = dir
		return ctx, err
	})
	sc.After(func(ctx context.Context, _ *godog.Scenario, _ error) (context.Context, error) {
		return ctx, os.RemoveAll(w.dir)
	})

	registerCoordinateSteps(sc, w)
	registerGenesisSteps(sc, w)
	registerGenesisCreateSteps(sc, w)
	registerGenesisExportSteps(sc, w)
}
