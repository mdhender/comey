// Copyright (c) 2026 Michael D Henderson.
// SPDX-License-Identifier: MIT

package features_test

import (
	"encoding/json/v2"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/cucumber/godog"
	"github.com/maloquacious/wxx"
	"github.com/maloquacious/wxx/xmlio"

	"github.com/mdhender/comey/internal/genesis"
)

// genesisWorld is the part of a scenario's state that the genesis steps
// share.
type genesisWorld struct {
	// terrain is the terrain table of the Worldographer configuration.
	terrain map[string]string

	// source is the Worldographer map that genesis will convert.
	source *wxx.Map_t

	// err is the result of the "When genesis converts the map" step. That
	// step never fails itself, so that a Then step can state the outcome.
	err error
}

func registerGenesisSteps(sc *godog.ScenarioContext, w *world) {
	sc.Given(`^a Worldographer configuration with the terrain:$`, w.aWorldographerConfiguration)
	sc.Given(`^the Worldographer configuration has no terrain for "([^"]*)"$`, w.theConfigurationHasNoTerrainFor)
	sc.Given(`^a Worldographer map (\d+) columns wide and (\d+) rows high, oriented by (columns|rows), filled with "([^"]*)"$`, w.aWorldographerMap)
	sc.Given(`^the Worldographer map has "([^"]*)" at column (\d+) row (\d+)$`, w.theWorldographerMapHas)
	sc.When(`^genesis converts the map$`, w.genesisConvertsTheMap)
	sc.Then(`^the world map is (\d+) columns wide and (\d+) rows high$`, w.theWorldMapIs)
	sc.Then(`^the world map has (\d+) hexes$`, w.theWorldMapHasHexes)
	sc.Then(`^every column from 0 to (\d+) and row from 0 to (\d+) has exactly one hex$`, w.everyColumnAndRowHasOneHex)
	sc.Then(`^every hex of the world map is "([^"]*)"$`, w.everyHexIs)
	sc.Then(`^the hex at column (\d+) row (\d+) is "([^"]*)"$`, w.theHexIs)
	sc.Then(`^genesis fails because a terrain is not in the configuration$`, w.genesisFailsWith(genesis.ErrUnknownTerrain))
	sc.Then(`^genesis fails because the map is the wrong size$`, w.genesisFailsWith(genesis.ErrInvalidMapSize))
	sc.Then(`^genesis fails because the map is not oriented by columns$`, w.genesisFailsWith(genesis.ErrInvalidOrientation))
	sc.Then(`^no world map is written$`, w.noWorldMapIsWritten)
}

// The files of a scenario, all in its own directory.
func (w *world) worldographerMapPath() string { return filepath.Join(w.dir, "map.wxx") }
func (w *world) configurationPath() string    { return filepath.Join(w.dir, "worldographer.json") }
func (w *world) worldMapPath() string         { return filepath.Join(w.dir, "game", "data", "world-map.json") }

func (w *world) aWorldographerConfiguration(table *godog.Table) error {
	w.genesis.terrain = map[string]string{}
	for _, row := range table.Rows[1:] { // the first row is the heading
		w.genesis.terrain[row.Cells[0].Value] = row.Cells[1].Value
	}
	return nil
}

func (w *world) theConfigurationHasNoTerrainFor(name string) error {
	delete(w.genesis.terrain, name)
	return nil
}

func (w *world) aWorldographerMap(columns, rows int, orientation, terrain string) error {
	hexOrientation := map[string]string{"columns": "COLUMNS", "rows": "ROWS"}[orientation]
	m, err := xmlio.NewMap(columns, rows, xmlio.WithHexOrientation(hexOrientation))
	if err != nil {
		return err
	}
	index := m.TerrainMap.EnsureTerrain(terrain)
	for _, column := range m.Tiles.Tiles {
		for _, tile := range column {
			tile.Terrain = index
		}
	}
	w.genesis.source = m
	return nil
}

func (w *world) theWorldographerMapHas(terrain string, column, row int) error {
	m := w.genesis.source
	m.Tiles.Tiles[column][row].Terrain = m.TerrainMap.EnsureTerrain(terrain)
	return nil
}

// genesisConvertsTheMap writes the scenario's Worldographer map and
// configuration to files and has genesis convert them, as the command line
// does.
func (w *world) genesisConvertsTheMap() error {
	if err := xmlio.WriteFile(w.worldographerMapPath(), w.genesis.source, xmlio.CurrentApp()); err != nil {
		return err
	}
	cfg := genesis.WorldographerConfiguration{Terrain: w.genesis.terrain}
	data, err := json.Marshal(cfg)
	if err != nil {
		return err
	}
	if err := os.WriteFile(w.configurationPath(), data, 0o644); err != nil {
		return err
	}
	w.genesis.err = genesis.ConvertMapFile(w.worldographerMapPath(), w.worldMapPath(), w.configurationPath())
	return nil
}

// theWorldMap reads the world map that genesis wrote.
func (w *world) theWorldMap() (*genesis.WorldMap, error) {
	if w.genesis.err != nil {
		return nil, fmt.Errorf("genesis failed: %w", w.genesis.err)
	}
	return genesis.LoadWorldMap(w.worldMapPath())
}

func (w *world) theWorldMapIs(columns, rows int) error {
	m, err := w.theWorldMap()
	if err != nil {
		return err
	}
	if m.Columns != columns || m.Rows != rows {
		return fmt.Errorf("the world map is %d columns wide and %d rows high", m.Columns, m.Rows)
	}
	return nil
}

func (w *world) theWorldMapHasHexes(want int) error {
	m, err := w.theWorldMap()
	if err != nil {
		return err
	}
	if got := len(m.Hexes); got != want {
		return fmt.Errorf("the world map has %d hexes", got)
	}
	return nil
}

func (w *world) everyColumnAndRowHasOneHex(lastColumn, lastRow int) error {
	m, err := w.theWorldMap()
	if err != nil {
		return err
	}
	type place struct{ column, row int }
	count := map[place]int{}
	for _, hex := range m.Hexes {
		count[place{hex.Column, hex.Row}]++
	}
	for column := range lastColumn + 1 {
		for row := range lastRow + 1 {
			p := place{column, row}
			if count[p] != 1 {
				return fmt.Errorf("column %d row %d has %d hexes", column, row, count[p])
			}
			delete(count, p)
		}
	}
	if len(count) != 0 {
		return fmt.Errorf("the world map has %d hexes outside those columns and rows", len(count))
	}
	return nil
}

func (w *world) everyHexIs(terrain string) error {
	m, err := w.theWorldMap()
	if err != nil {
		return err
	}
	for _, hex := range m.Hexes {
		if hex.Terrain != terrain {
			return fmt.Errorf("the hex at column %d row %d is %q", hex.Column, hex.Row, hex.Terrain)
		}
	}
	return nil
}

func (w *world) theHexIs(column, row int, terrain string) error {
	m, err := w.theWorldMap()
	if err != nil {
		return err
	}
	for _, hex := range m.Hexes {
		if hex.Column == column && hex.Row == row {
			if hex.Terrain != terrain {
				return fmt.Errorf("the hex at column %d row %d is %q", column, row, hex.Terrain)
			}
			return nil
		}
	}
	return fmt.Errorf("the world map has no hex at column %d row %d", column, row)
}

func (w *world) genesisFailsWith(want error) func() error {
	return func() error {
		if !errors.Is(w.genesis.err, want) {
			return fmt.Errorf("genesis returned %v, want %v", w.genesis.err, want)
		}
		return nil
	}
}

func (w *world) noWorldMapIsWritten() error {
	_, err := os.Stat(w.worldMapPath())
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	return errors.New("a world map was written")
}
