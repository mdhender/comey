// Copyright (c) 2026 Michael D Henderson.
// SPDX-License-Identifier: MIT

package features_test

import (
	"os"
	"path/filepath"

	"github.com/cucumber/godog"

	"github.com/mdhender/comey/internal/genesis"
)

func registerGenesisCreateSteps(sc *godog.ScenarioContext, w *world) {
	sc.Given(`^a regions file:$`, func(data *godog.DocString) error {
		return os.WriteFile(filepath.Join(w.dir, "regions.json"), []byte(data.Content), 0o644)
	})
	sc.When(`^genesis creates the map from the regions$`, func() error {
		if err := w.writeConfiguration(); err != nil {
			return err
		}
		w.genesis.output = filepath.Join(w.dir, "designer.wxx")
		w.genesis.err = genesis.CreateMapFile(filepath.Join(w.dir, "regions.json"), w.genesis.output, w.configurationPath())
		return nil
	})
	sc.Then(`^genesis fails because two regions cover the same hex$`, w.genesisFailsWith(genesis.ErrDuplicateHex))
}
