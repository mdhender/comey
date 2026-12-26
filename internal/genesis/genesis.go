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

	"github.com/maloquacious/wxx"
	"github.com/maloquacious/wxx/xmlio"

	"github.com/mdhender/comey/internal/cerrs"
)

const (
	// ErrInvalidMapSize is returned when the Worldographer map is not
	// MapColumns wide and MapRows high.
	ErrInvalidMapSize = cerrs.Error("invalid map size")

	// ErrInvalidOrientation is returned when the Worldographer map is not
	// oriented by columns.
	ErrInvalidOrientation = cerrs.Error("invalid map orientation")

	// ErrUnknownTerrain is returned when the configuration has no terrain
	// for a Worldographer terrain.
	ErrUnknownTerrain = cerrs.Error("unknown terrain")
)

const (
	// MapColumns and MapRows are the size every world map must have.
	MapColumns = 100
	MapRows    = 100

	// OrientationColumns is the hex orientation every Worldographer map
	// must have.
	OrientationColumns = "COLUMNS"

	// AnyTerrain is the key in the configuration's terrain table that
	// matches every Worldographer terrain the table does not name.
	AnyTerrain = "*"
)

// WorldographerConfiguration says how to convert a Worldographer map.
type WorldographerConfiguration struct {
	// Terrain maps the name of a Worldographer terrain to the terrain of
	// the world map. The key AnyTerrain matches any terrain not named.
	Terrain map[string]string `json:"terrain"`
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
	if terrain, ok := c.Terrain[name]; ok {
		return terrain, true
	}
	terrain, ok := c.Terrain[AnyTerrain]
	return terrain, ok
}

// WorldMap is the world map: a grid of hexes, Columns wide and Rows high.
type WorldMap struct {
	Columns int   `json:"columns"`
	Rows    int   `json:"rows"`
	Hexes   []Hex `json:"hexes"`
}

// Hex is one hex of the world map. Columns and rows are numbered from 0.
type Hex struct {
	Column  int    `json:"column"`
	Row     int    `json:"row"`
	Terrain string `json:"terrain"`
}

// ConvertMap converts a Worldographer map into the world map. The map must
// be oriented by columns and be MapColumns wide and MapRows high.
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

	world := &WorldMap{Columns: MapColumns, Rows: MapRows, Hexes: make([]Hex, 0, MapColumns*MapRows)}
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
			world.Hexes = append(world.Hexes, Hex{Column: column, Row: row, Terrain: terrain})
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
	fmt.Fprintf(&buf, "{\"columns\":%d,\"rows\":%d,\"hexes\":[", w.Columns, w.Rows)
	for i, hex := range w.Hexes {
		if i != 0 {
			buf.WriteByte(',')
		}
		buf.WriteByte('\n')
		if err := json.MarshalWrite(&buf, hex); err != nil {
			return nil, err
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
	var w WorldMap
	if err := json.Unmarshal(data, &w); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return &w, nil
}
