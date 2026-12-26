// Copyright (c) 2026 Michael D Henderson.
// SPDX-License-Identifier: MIT

// Package coords converts between the two ways the game names a hex.
//
// Players and the gamemaster name a hex by its (x,y): orders, reports, and
// the data files all use it. (0,0) is the lower left corner of the map, x
// grows to the east, and y grows to the north. That is a Coord.
//
// The engine computes with a hexg.Hex, the (q,r) coordinates of
// github.com/maloquacious/hexg, because neighbours, distances, and lines
// are the same sums for every hex there. In (x,y) they depend on whether
// the column is odd or even, so nothing may do arithmetic on a Coord.
//
// The (q,r) frame is the one github.com/maloquacious/wxx gives the tiles of
// a column-oriented Worldographer map: flat-topped hexes in the odd-q
// layout, with rows numbered from the top. A Grid converts between the two
// by turning y into a row and applying hexg's odd-q conversion.
//
// Convert at the boundaries only: when reading orders or data files, and
// when writing reports or data files.
package coords

import (
	"fmt"

	"github.com/maloquacious/hexg"

	"github.com/mdhender/comey/internal/cerrs"
)

const (
	// ErrInvalidGridSize is returned for a grid with no columns or rows.
	ErrInvalidGridSize = cerrs.Error("invalid grid size")

	// ErrInvalidDirection is returned for a direction that has no name.
	ErrInvalidDirection = cerrs.Error("invalid direction")
)

// Coord is the (x,y) of a hex, as players and the gamemaster name it.
type Coord struct {
	X int `json:"x"`
	Y int `json:"y"`
}

// String returns the coordinates as they are written in reports: "(3,92)".
func (c Coord) String() string {
	return fmt.Sprintf("(%d,%d)", c.X, c.Y)
}

// Grid converts between Coord and hexg.Hex for a map of a given size. The
// conversion needs the number of rows, because y counts from the bottom of
// the map and rows count from the top.
type Grid struct {
	columns, rows int
}

// NewGrid returns the grid of a map columns wide and rows high.
func NewGrid(columns, rows int) (Grid, error) {
	if columns < 1 || rows < 1 {
		return Grid{}, fmt.Errorf("%d columns by %d rows: %w", columns, rows, ErrInvalidGridSize)
	}
	return Grid{columns: columns, rows: rows}, nil
}

// Columns returns the width of the map.
func (g Grid) Columns() int { return g.columns }

// Rows returns the height of the map.
func (g Grid) Rows() int { return g.rows }

// Hex returns the engine's coordinates of the hex at c. It converts any
// Coord, on the map or off it; use Contains to tell which.
func (g Grid) Hex(c Coord) hexg.Hex {
	return hexg.NewOffsetCoord(c.X, g.rows-1-c.Y).QOffsetToCube(false)
}

// Coord returns the (x,y) of the hex h. It converts any hex, on the map or
// off it; use ContainsHex to tell which.
func (g Grid) Coord(h hexg.Hex) Coord {
	oc := h.CubeToQOffset(false)
	return Coord{X: oc.Col, Y: g.rows - 1 - oc.Row}
}

// Contains reports whether c is on the map.
func (g Grid) Contains(c Coord) bool {
	return 0 <= c.X && c.X < g.columns && 0 <= c.Y && c.Y < g.rows
}

// ContainsHex reports whether h is on the map.
func (g Grid) ContainsHex(h hexg.Hex) bool {
	return g.Contains(g.Coord(h))
}

// Direction is one of the six directions from a hex to a neighbour. The
// hexes are flat-topped, so there is a north and a south but no east or
// west.
type Direction int

const (
	North Direction = iota
	NorthEast
	SouthEast
	South
	SouthWest
	NorthWest
)

// Directions lists the six directions, clockwise from north.
var Directions = [...]Direction{North, NorthEast, SouthEast, South, SouthWest, NorthWest}

var directionNames = [...]string{
	North:     "north",
	NorthEast: "northeast",
	SouthEast: "southeast",
	South:     "south",
	SouthWest: "southwest",
	NorthWest: "northwest",
}

// directionVectors is the step in (q,r) for each direction. Rows are
// numbered from the top, so north is toward smaller r.
var directionVectors = [...]hexg.Hex{
	North:     hexg.NewHex(0, -1),
	NorthEast: hexg.NewHex(1, -1),
	SouthEast: hexg.NewHex(1, 0),
	South:     hexg.NewHex(0, 1),
	SouthWest: hexg.NewHex(-1, 1),
	NorthWest: hexg.NewHex(-1, 0),
}

// ParseDirection returns the direction with the given name, such as
// "north" or "southwest".
func ParseDirection(name string) (Direction, error) {
	for d, n := range directionNames {
		if n == name {
			return Direction(d), nil
		}
	}
	return 0, fmt.Errorf("%q: %w", name, ErrInvalidDirection)
}

// String returns the name of the direction.
func (d Direction) String() string {
	if d < 0 || int(d) >= len(directionNames) {
		return fmt.Sprintf("Direction(%d)", int(d))
	}
	return directionNames[d]
}

// Opposite returns the direction that undoes a step in d.
func (d Direction) Opposite() Direction {
	return (d + 3) % 6
}

// Neighbor returns the hex one step from h in direction d. The neighbour
// may be off the map.
func Neighbor(h hexg.Hex, d Direction) hexg.Hex {
	return h.Add(directionVectors[d])
}
