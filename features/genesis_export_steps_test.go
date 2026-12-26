// Copyright (c) 2026 Michael D Henderson.
// SPDX-License-Identifier: MIT

package features_test

import (
	"bytes"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"

	"github.com/cucumber/godog"
	"github.com/maloquacious/wxx"
	"github.com/maloquacious/wxx/xmlio"

	"github.com/mdhender/comey/internal/genesis"
)

// The game whose world map the export feature exports. Its folders are in
// the scenario's directory, which stands in for the games folder.
const exportGame = "game"

func registerGenesisExportSteps(sc *godog.ScenarioContext, w *world) {
	sc.Given(`^the Worldographer configuration exports the terrain:$`, w.theConfigurationExports)
	sc.Given(`^the Worldographer configuration exports no terrain for "([^"]*)"$`, w.theConfigurationExportsNoTerrainFor)
	sc.Given(`^the Worldographer configuration exports "([^"]*)" as "([^"]*)"$`, w.theConfigurationExportsAs)
	sc.Given(`^a world map (\d+) columns wide and (\d+) rows high filled with "([^"]*)"$`, w.aWorldMap)
	sc.Given(`^the world map has "([^"]*)" at `+xy+`$`, w.theWorldMapHas)
	sc.Given(`^the world map has no hex at `+xy+`$`, w.theWorldMapHasNoHexAt)
	sc.When(`^genesis exports the world map$`, w.genesisExportsTheWorldMap)
	sc.When(`^genesis exports the world map to "([^"]*)"$`, w.genesisExportsTheWorldMapTo)
	sc.When(`^genesis converts the exported map$`, w.genesisConvertsTheExportedMap)
	sc.Then(`^the exported map is (\d+) columns wide and (\d+) rows high, oriented by columns$`, w.theExportedMapIs)
	sc.Then(`^every hex of the exported map is "([^"]*)"$`, w.everyHexOfTheExportedMapIs)
	sc.Then(`^the exported map has "([^"]*)" at column (\d+) row (\d+)$`, w.theExportedMapHas)
	sc.Then(`^the world map is the same as before the export$`, w.theWorldMapIsTheSame)
	sc.Then(`^genesis fails because a terrain would not convert back to itself$`, w.genesisFailsWith(genesis.ErrInconsistentTerrain))
	sc.Then(`^genesis fails because the world map is missing a hex$`, w.genesisFailsWith(genesis.ErrMissingHex))
	sc.Then(`^no Worldographer map is written$`, w.noWorldographerMapIsWritten)
	sc.Then(`^nothing is written to the game's reports folder$`, w.nothingIsWrittenToTheReportsFolder)
}

func (w *world) reportsPath() string { return filepath.Join(w.dir, exportGame, "reports") }

// exportedMapPath is the file the exported map is written to: the one the
// scenario named, or the default in the game's reports folder.
func (w *world) exportedMapPath() string {
	if w.genesis.output != "" {
		return w.genesis.output
	}
	return filepath.Join(w.reportsPath(), "world-map.wxx")
}

func (w *world) theConfigurationExports(table *godog.Table) error {
	w.genesis.export = map[string]string{}
	for _, row := range table.Rows[1:] { // the first row is the heading
		w.genesis.export[row.Cells[0].Value] = row.Cells[1].Value
	}
	return nil
}

func (w *world) theConfigurationExportsNoTerrainFor(terrain string) error {
	delete(w.genesis.export, terrain)
	return nil
}

func (w *world) theConfigurationExportsAs(terrain, name string) error {
	w.genesis.export[terrain] = name
	return nil
}

// aWorldMap writes a world map to the game's data folder, as genesis would.
func (w *world) aWorldMap(columns, rows int, terrain string) error {
	m := &worldMapFile{Columns: columns, Rows: rows}
	for x := range columns {
		for y := range rows {
			m.Hexes = append(m.Hexes, worldMapHex{X: x, Y: y, Terrain: terrain})
		}
	}
	w.genesis.worldMap = m
	return w.writeWorldMap()
}

func (w *world) theWorldMapHas(terrain string, x, y int) error {
	i, err := w.worldMapHex(x, y)
	if err != nil {
		return err
	}
	w.genesis.worldMap.Hexes[i].Terrain = terrain
	return w.writeWorldMap()
}

func (w *world) theWorldMapHasNoHexAt(x, y int) error {
	i, err := w.worldMapHex(x, y)
	if err != nil {
		return err
	}
	w.genesis.worldMap.Hexes = slices.Delete(w.genesis.worldMap.Hexes, i, i+1)
	return w.writeWorldMap()
}

// worldMapHex returns the index of the hex at (x,y) in the scenario's world
// map.
func (w *world) worldMapHex(x, y int) (int, error) {
	i := slices.IndexFunc(w.genesis.worldMap.Hexes, func(h worldMapHex) bool { return h.X == x && h.Y == y })
	if i < 0 {
		return 0, fmt.Errorf("the world map has no hex at (%d,%d)", x, y)
	}
	return i, nil
}

func (w *world) writeWorldMap() error {
	data, err := json.Marshal(w.genesis.worldMap)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(w.worldMapPath()), 0o755); err != nil {
		return err
	}
	return os.WriteFile(w.worldMapPath(), data, 0o644)
}

// genesisExportsTheWorldMap writes the configuration and has genesis export
// the game's world map, as the command line does.
func (w *world) genesisExportsTheWorldMap() error {
	return w.genesisExportsTheWorldMapTo("")
}

// genesisExportsTheWorldMapTo is genesisExportsTheWorldMap with the file to
// write named by its path in the scenario's directory, or empty for the
// default.
func (w *world) genesisExportsTheWorldMapTo(output string) error {
	if output != "" {
		w.genesis.output = filepath.Join(w.dir, filepath.FromSlash(output))
	}
	if w.genesis.err != nil {
		return fmt.Errorf("an earlier step failed: %w", w.genesis.err)
	}
	if err := w.writeConfiguration(); err != nil {
		return err
	}
	w.genesis.err = genesis.ExportGameMap(w.dir, exportGame, w.genesis.output, w.configurationPath())
	return nil
}

// genesisConvertsTheExportedMap keeps the world map as it was and converts
// the exported map into a new one in its place.
func (w *world) genesisConvertsTheExportedMap() error {
	if w.genesis.err != nil {
		return fmt.Errorf("an earlier step failed: %w", w.genesis.err)
	}
	before, err := os.ReadFile(w.worldMapPath())
	if err != nil {
		return err
	}
	w.genesis.before = before
	w.genesis.err = genesis.ConvertMapFile(w.exportedMapPath(), w.worldMapPath(), w.configurationPath())
	return nil
}

// theExportedMap reads the Worldographer map that genesis wrote, and the
// names of its terrains by index.
func (w *world) theExportedMap() (*wxx.Map_t, map[int]string, error) {
	if w.genesis.err != nil {
		return nil, nil, fmt.Errorf("genesis failed: %w", w.genesis.err)
	}
	m, err := xmlio.ReadFile(w.exportedMapPath())
	if err != nil {
		return nil, nil, err
	}
	names := map[int]string{}
	for _, terrain := range m.TerrainMap.List {
		names[terrain.Index] = terrain.Label
	}
	return m, names, nil
}

func (w *world) theExportedMapIs(columns, rows int) error {
	m, _, err := w.theExportedMap()
	if err != nil {
		return err
	}
	if m.Tiles.TilesWide != columns || m.Tiles.TilesHigh != rows {
		return fmt.Errorf("the exported map is %d columns wide and %d rows high", m.Tiles.TilesWide, m.Tiles.TilesHigh)
	}
	if m.HexOrientation != "COLUMNS" {
		return fmt.Errorf("the exported map is oriented by %q", m.HexOrientation)
	}
	return nil
}

func (w *world) everyHexOfTheExportedMapIs(terrain string) error {
	m, names, err := w.theExportedMap()
	if err != nil {
		return err
	}
	for column, tiles := range m.Tiles.Tiles {
		for row, tile := range tiles {
			if got := names[tile.Terrain]; got != terrain {
				return fmt.Errorf("column %d row %d is %q", column, row, got)
			}
		}
	}
	return nil
}

func (w *world) theExportedMapHas(terrain string, column, row int) error {
	m, names, err := w.theExportedMap()
	if err != nil {
		return err
	}
	if got := names[m.Tiles.Tiles[column][row].Terrain]; got != terrain {
		return fmt.Errorf("column %d row %d is %q", column, row, got)
	}
	return nil
}

func (w *world) theWorldMapIsTheSame() error {
	if w.genesis.err != nil {
		return fmt.Errorf("genesis failed: %w", w.genesis.err)
	}
	after, err := os.ReadFile(w.worldMapPath())
	if err != nil {
		return err
	}
	if !bytes.Equal(w.genesis.before, after) {
		return errors.New("the world map changed")
	}
	return nil
}

func (w *world) noWorldographerMapIsWritten() error {
	_, err := os.Stat(w.exportedMapPath())
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	return errors.New("a Worldographer map was written")
}

func (w *world) nothingIsWrittenToTheReportsFolder() error {
	_, err := os.Stat(w.reportsPath())
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	return errors.New("the game's reports folder was created")
}
