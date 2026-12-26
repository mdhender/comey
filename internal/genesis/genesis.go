// Copyright (c) 2026 Michael D Henderson.
// SPDX-License-Identifier: MIT

// Package genesis sets up a new game. It converts the map the gamemaster
// drew in Worldographer into the world map the engine uses.
package genesis

import (
	"bytes"
	"encoding/json/v2"
	"fmt"
	"os"
	"path/filepath"

	"github.com/maloquacious/hexg"
	"github.com/maloquacious/wxx"
	"github.com/maloquacious/wxx/xmlio"

	"github.com/mdhender/comey/internal/cerrs"
	"github.com/mdhender/comey/internal/coords"
)

const (
	// ErrInvalidMapSize is returned when the Worldographer map is not
	// MapColumns wide and MapRows high.
	ErrInvalidMapSize = cerrs.Error("invalid map size")

	// ErrInvalidOrientation is returned when the Worldographer map is not
	// oriented by columns.
	ErrInvalidOrientation = cerrs.Error("invalid map orientation")

	// ErrHexOffMap is returned when a world map file holds a hex that is
	// not on the map.
	ErrHexOffMap = cerrs.Error("hex is off the map")

	// ErrDuplicateHex is returned when a world map file holds a hex twice.
	ErrDuplicateHex = cerrs.Error("duplicate hex")

	// ErrMissingHex is returned when a world map to export lacks a hex.
	ErrMissingHex = cerrs.Error("missing hex")

	// ErrUnknownTerrain is returned when the configuration has no terrain
	// for a Worldographer terrain, or no Worldographer terrain for a
	// terrain of the world map.
	ErrUnknownTerrain = cerrs.Error("unknown terrain")

	// ErrInconsistentTerrain is returned when the configuration exports a
	// terrain as a Worldographer terrain that does not convert back to it.
	ErrInconsistentTerrain = cerrs.Error("inconsistent terrain")
)

const (
	// MapColumns and MapRows are the size every world map must have.
	MapColumns = 100
	MapRows    = 100

	// OrientationColumns is the hex orientation every Worldographer map
	// must have.
	OrientationColumns = "COLUMNS"

	// AnyTerrain is the key in the configuration's import table that
	// matches every Worldographer terrain the table does not name.
	AnyTerrain = "*"

	// WorldMapFile is the name of the world map in a game's data folder,
	// and WorldographerMapFile the name of its export in the game's
	// reports folder.
	WorldMapFile         = "world-map.json"
	WorldographerMapFile = "world-map.wxx"
)

// WorldographerConfiguration says how to convert a Worldographer map, and
// how to export the world map back to one.
type WorldographerConfiguration struct {
	// Import maps the name of a Worldographer terrain to the terrain of
	// the world map. The key AnyTerrain matches any terrain not named.
	Import map[string]string `json:"import"`

	// Export maps a terrain of the world map to the Worldographer terrain
	// that draws it in an exported map. Import must convert each of them
	// back to the same terrain.
	Export map[string]string `json:"export,omitempty"`
}

// LoadWorldographerConfiguration reads the configuration from a JSON file.
func LoadWorldographerConfiguration(path string) (*WorldographerConfiguration, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var cfg WorldographerConfiguration
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return &cfg, nil
}

// terrain returns the world map's terrain for a Worldographer terrain.
func (c *WorldographerConfiguration) terrain(name string) (string, bool) {
	if terrain, ok := c.Import[name]; ok {
		return terrain, true
	}
	terrain, ok := c.Import[AnyTerrain]
	return terrain, ok
}

// worldographerTerrain returns the Worldographer terrain that draws a
// terrain of the world map. It refuses one that would convert back to a
// different terrain, so that converting an exported map gives back the
// world map.
func (c *WorldographerConfiguration) worldographerTerrain(terrain string) (string, error) {
	name, ok := c.Export[terrain]
	if !ok {
		return "", fmt.Errorf("terrain %q is not in the configuration's export table: %w", terrain, ErrUnknownTerrain)
	}
	back, ok := c.terrain(name)
	if !ok {
		return "", fmt.Errorf("terrain %q exports as %q, which is not in the configuration: %w", terrain, name, ErrUnknownTerrain)
	}
	if back != terrain {
		return "", fmt.Errorf("terrain %q exports as %q, which converts to %q: %w", terrain, name, back, ErrInconsistentTerrain)
	}
	return name, nil
}

// WorldMap is the world map. The engine names its hexes by their hexg.Hex;
// Grid converts those to and from the (x,y) of orders, reports, and files.
type WorldMap struct {
	Grid  coords.Grid
	Hexes map[hexg.Hex]*Hex
}

// Hex is one hex of the world map.
type Hex struct {
	Hex     hexg.Hex
	Terrain string
}

// worldMapFile is the world map as it is stored: the hexes are named by
// their (x,y) and sorted by x and then y.
type worldMapFile struct {
	Columns int       `json:"columns"`
	Rows    int       `json:"rows"`
	Hexes   []hexFile `json:"hexes"`
}

type hexFile struct {
	coords.Coord
	Terrain string `json:"terrain"`
}

// ConvertMap converts a Worldographer map into the world map. The map must
// be oriented by columns and be MapColumns wide and MapRows high. The
// messages of its errors name hexes by Worldographer's column and row,
// because the gamemaster fixes them in Worldographer.
func ConvertMap(m *wxx.Map_t, cfg *WorldographerConfiguration) (*WorldMap, error) {
	if m.HexOrientation != OrientationColumns {
		return nil, fmt.Errorf("orientation %q, want %q: %w", m.HexOrientation, OrientationColumns, ErrInvalidOrientation)
	}
	if m.Tiles == nil {
		return nil, fmt.Errorf("no tiles: %w", ErrInvalidMapSize)
	}
	if m.Tiles.TilesWide != MapColumns || m.Tiles.TilesHigh != MapRows {
		return nil, fmt.Errorf("%d columns by %d rows, want %d by %d: %w",
			m.Tiles.TilesWide, m.Tiles.TilesHigh, MapColumns, MapRows, ErrInvalidMapSize)
	}

	names := map[int]string{}
	if m.TerrainMap != nil {
		for _, terrain := range m.TerrainMap.List {
			names[terrain.Index] = terrain.Label
		}
	}

	grid, err := coords.NewGrid(MapColumns, MapRows)
	if err != nil {
		return nil, err
	}
	world := &WorldMap{Grid: grid, Hexes: make(map[hexg.Hex]*Hex, MapColumns*MapRows)}
	for column := range MapColumns {
		for row := range MapRows {
			tile := m.Tiles.Tiles[column][row]
			name, ok := names[tile.Terrain]
			if !ok {
				return nil, fmt.Errorf("column %d row %d: terrain index %d is not in the map's terrain table: %w",
					column, row, tile.Terrain, ErrUnknownTerrain)
			}
			terrain, ok := cfg.terrain(name)
			if !ok {
				return nil, fmt.Errorf("column %d row %d: terrain %q is not in the configuration: %w",
					column, row, name, ErrUnknownTerrain)
			}
			// The tile's coordinates are the engine's: wxx derives them
			// from the tile's column and row in the odd-q layout.
			world.Hexes[tile.Coords] = &Hex{Hex: tile.Coords, Terrain: terrain}
		}
	}
	return world, nil
}

// ConvertMapFile converts the Worldographer map in the file input into a
// world map in the file output, as told by the configuration file. It
// creates the folder of output if need be, and replaces output if it
// exists. Nothing is written unless the whole map converts.
func ConvertMapFile(input, output, configuration string) error {
	cfg, err := LoadWorldographerConfiguration(configuration)
	if err != nil {
		return err
	}
	m, err := xmlio.ReadFile(input)
	if err != nil {
		return fmt.Errorf("%s: %w", input, err)
	}
	world, err := ConvertMap(m, cfg)
	if err != nil {
		return fmt.Errorf("%s: %w", input, err)
	}
	data, err := world.encode()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(output), 0o755); err != nil {
		return err
	}
	return os.WriteFile(output, data, 0o644)
}

// encode returns the world map as JSON with one hex on each line, which
// keeps the file readable and its diffs small.
func (w *WorldMap) encode() ([]byte, error) {
	var buf bytes.Buffer
	fmt.Fprintf(&buf, "{\"columns\":%d,\"rows\":%d,\"hexes\":[", w.Grid.Columns(), w.Grid.Rows())
	first := true
	for x := range w.Grid.Columns() {
		for y := range w.Grid.Rows() {
			c := coords.Coord{X: x, Y: y}
			hex, ok := w.Hexes[w.Grid.Hex(c)]
			if !ok {
				continue
			}
			if !first {
				buf.WriteByte(',')
			}
			first = false
			buf.WriteByte('\n')
			if err := json.MarshalWrite(&buf, hexFile{Coord: c, Terrain: hex.Terrain}); err != nil {
				return nil, err
			}
		}
	}
	buf.WriteString("\n]}\n")
	return buf.Bytes(), nil
}

// LoadWorldMap reads a world map from a file.
func LoadWorldMap(path string) (*WorldMap, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var file worldMapFile
	if err := json.Unmarshal(data, &file); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	grid, err := coords.NewGrid(file.Columns, file.Rows)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	world := &WorldMap{Grid: grid, Hexes: make(map[hexg.Hex]*Hex, len(file.Hexes))}
	for _, hex := range file.Hexes {
		if !grid.Contains(hex.Coord) {
			return nil, fmt.Errorf("%s: hex %s: %w", path, hex.Coord, ErrHexOffMap)
		}
		h := grid.Hex(hex.Coord)
		if _, ok := world.Hexes[h]; ok {
			return nil, fmt.Errorf("%s: hex %s: %w", path, hex.Coord, ErrDuplicateHex)
		}
		world.Hexes[h] = &Hex{Hex: h, Terrain: hex.Terrain}
	}
	return world, nil
}

// ExportMap exports the world map as a column-oriented Worldographer map of
// the same size, drawing each hex with the Worldographer terrain the
// configuration's export table gives its terrain. Every hex of the map must
// be present. Converting the result with the same configuration gives back
// the world map.
func ExportMap(world *WorldMap, cfg *WorldographerConfiguration) (*wxx.Map_t, error) {
	m, err := xmlio.NewMap(world.Grid.Columns(), world.Grid.Rows(), xmlio.WithHexOrientation(OrientationColumns))
	if err != nil {
		return nil, err
	}
	for _, column := range m.Tiles.Tiles {
		for _, tile := range column {
			// The tile's coordinates are the engine's, as in ConvertMap.
			hex, ok := world.Hexes[tile.Coords]
			if !ok {
				return nil, fmt.Errorf("hex %s: %w", world.Grid.Coord(tile.Coords), ErrMissingHex)
			}
			name, err := cfg.worldographerTerrain(hex.Terrain)
			if err != nil {
				return nil, fmt.Errorf("hex %s: %w", world.Grid.Coord(tile.Coords), err)
			}
			tile.Terrain = m.TerrainMap.EnsureTerrain(name)
		}
	}
	return m, nil
}

// ExportGameMap exports the world map of a game, WorldMapFile in the data
// folder of gamesDir/game, as told by the configuration file. It writes the
// Worldographer map to the file output, or, when output is empty, to
// WorldographerMapFile in the game's reports folder. It creates the folder
// of that file if need be and replaces the file if it exists. Nothing is
// written unless the whole map exports.
func ExportGameMap(gamesDir, game, output, configuration string) error {
	cfg, err := LoadWorldographerConfiguration(configuration)
	if err != nil {
		return err
	}
	input := filepath.Join(gamesDir, game, "data", WorldMapFile)
	world, err := LoadWorldMap(input)
	if err != nil {
		return err
	}
	if output == "" {
		output = filepath.Join(gamesDir, game, "reports", WorldographerMapFile)
	}
	return world.writeWorldographer(input, output, cfg)
}

// CreateMapFile draws each region's dominant terrain across its inclusive
// (x,y) bounds and writes the result as a Worldographer map.
func CreateMapFile(regions, output, configuration string) error {
	cfg, err := LoadWorldographerConfiguration(configuration)
	if err != nil {
		return err
	}
	data, err := os.ReadFile(regions)
	if err != nil {
		return err
	}
	// Distinguish a missing coordinate from a legitimate zero.
	type corner struct {
		X *int `json:"x"`
		Y *int `json:"y"`
	}
	var file struct {
		Regions []struct {
			Name   string `json:"name"`
			Bounds struct {
				Min corner `json:"min"`
				Max corner `json:"max"`
			} `json:"bounds"`
			Terrain string `json:"dominant-terrain"`
		} `json:"regions"`
	}
	if err := json.Unmarshal(data, &file); err != nil {
		return fmt.Errorf("%s: %w", regions, err)
	}
	grid, err := coords.NewGrid(MapColumns, MapRows)
	if err != nil {
		return err
	}
	world := &WorldMap{Grid: grid, Hexes: make(map[hexg.Hex]*Hex, MapColumns*MapRows)}
	for _, region := range file.Regions {
		lo, hi := region.Bounds.Min, region.Bounds.Max
		if lo.X == nil || lo.Y == nil || hi.X == nil || hi.Y == nil {
			return fmt.Errorf("%s: region %q: incomplete bounds", regions, region.Name)
		}
		from := coords.Coord{X: *lo.X, Y: *lo.Y}
		to := coords.Coord{X: *hi.X, Y: *hi.Y}
		if !grid.Contains(from) || !grid.Contains(to) {
			return fmt.Errorf("%s: region %q: %s to %s: %w", regions, region.Name, from, to, ErrHexOffMap)
		}
		if from.X > to.X || from.Y > to.Y {
			return fmt.Errorf("%s: region %q: reversed bounds %s to %s", regions, region.Name, from, to)
		}
		for x := from.X; x <= to.X; x++ {
			for y := from.Y; y <= to.Y; y++ {
				c := coords.Coord{X: x, Y: y}
				h := grid.Hex(c)
				if _, ok := world.Hexes[h]; ok {
					return fmt.Errorf("%s: region %q: hex %s: %w", regions, region.Name, c, ErrDuplicateHex)
				}
				world.Hexes[h] = &Hex{Hex: h, Terrain: region.Terrain}
			}
		}
	}
	return world.writeWorldographer(regions, output, cfg)
}

func (world *WorldMap) writeWorldographer(input, output string, cfg *WorldographerConfiguration) error {
	m, err := ExportMap(world, cfg)
	if err != nil {
		return fmt.Errorf("%s: %w", input, err)
	}
	if err := os.MkdirAll(filepath.Dir(output), 0o755); err != nil {
		return err
	}
	return xmlio.WriteFile(output, m, xmlio.CurrentApp())
}
