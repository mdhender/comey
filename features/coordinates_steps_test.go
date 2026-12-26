// Copyright (c) 2026 Michael D Henderson.
// SPDX-License-Identifier: MIT

package features_test

import (
	"fmt"

	"github.com/cucumber/godog"
	"github.com/maloquacious/hexg"

	"github.com/mdhender/comey/internal/coords"
)

// coordsWorld is the part of a scenario's state that the coordinate steps
// share.
type coordsWorld struct {
	grid coords.Grid
}

// xy matches a hex as the feature files write it: (3,92).
const xy = `\((-?\d+),(-?\d+)\)`

func registerCoordinateSteps(sc *godog.ScenarioContext, w *world) {
	sc.Given(`^a map (\d+) columns wide and (\d+) rows high$`, w.aMap)
	sc.Then(`^`+xy+` is (on|off) the map$`, w.isOnTheMap)
	sc.Then(`^every \(x,y\) on the map names a different hex$`, w.everyCoordNamesADifferentHex)
	sc.Then(`^every hex on the map has the \(x,y\) that names it$`, w.everyHexHasTheCoordThatNamesIt)
	sc.Then(`^the hex (\w+) of `+xy+` is `+xy+`$`, w.theNeighbourIs)
	sc.Then(`^the hex (\w+) of `+xy+` is off the map$`, w.theNeighbourIsOffTheMap)
	sc.Then(`^a step (\w+) and then (\w+) from `+xy+` leads back to it$`, w.aStepAndBack)
	sc.Then(`^the distance from `+xy+` to `+xy+` is (\d+)$`, w.theDistanceIs)
}

func (w *world) aMap(columns, rows int) error {
	grid, err := coords.NewGrid(columns, rows)
	w.coords.grid = grid
	return err
}

func (w *world) isOnTheMap(x, y int, where string) error {
	c := coords.Coord{X: x, Y: y}
	if on := w.coords.grid.Contains(c); on != (where == "on") {
		return fmt.Errorf("%s: on the map is %t", c, on)
	}
	// The engine's coordinates must agree.
	if on := w.coords.grid.ContainsHex(w.coords.grid.Hex(c)); on != (where == "on") {
		return fmt.Errorf("%s: its hex on the map is %t", c, on)
	}
	return nil
}

func (w *world) everyCoordNamesADifferentHex() error {
	grid := w.coords.grid
	seen := map[hexg.Hex]coords.Coord{}
	for x := range grid.Columns() {
		for y := range grid.Rows() {
			c := coords.Coord{X: x, Y: y}
			h := grid.Hex(c)
			if other, ok := seen[h]; ok {
				return fmt.Errorf("%s and %s name the same hex", other, c)
			}
			seen[h] = c
		}
	}
	return nil
}

func (w *world) everyHexHasTheCoordThatNamesIt() error {
	grid := w.coords.grid
	for x := range grid.Columns() {
		for y := range grid.Rows() {
			c := coords.Coord{X: x, Y: y}
			if got := grid.Coord(grid.Hex(c)); got != c {
				return fmt.Errorf("the hex that %s names is %s", c, got)
			}
		}
	}
	return nil
}

// neighbour returns the (x,y) of the hex one step from (x,y).
func (w *world) neighbour(direction string, x, y int) (coords.Coord, error) {
	d, err := coords.ParseDirection(direction)
	if err != nil {
		return coords.Coord{}, err
	}
	grid := w.coords.grid
	return grid.Coord(coords.Neighbor(grid.Hex(coords.Coord{X: x, Y: y}), d)), nil
}

func (w *world) theNeighbourIs(direction string, x, y, wantX, wantY int) error {
	got, err := w.neighbour(direction, x, y)
	if err != nil {
		return err
	}
	if want := (coords.Coord{X: wantX, Y: wantY}); got != want {
		return fmt.Errorf("the hex %s of (%d,%d) is %s", direction, x, y, got)
	}
	return nil
}

func (w *world) theNeighbourIsOffTheMap(direction string, x, y int) error {
	got, err := w.neighbour(direction, x, y)
	if err != nil {
		return err
	}
	if w.coords.grid.Contains(got) {
		return fmt.Errorf("the hex %s of (%d,%d) is %s, which is on the map", direction, x, y, got)
	}
	return nil
}

func (w *world) aStepAndBack(direction, opposite string, x, y int) error {
	d, err := coords.ParseDirection(direction)
	if err != nil {
		return err
	}
	o, err := coords.ParseDirection(opposite)
	if err != nil {
		return err
	}
	if d.Opposite() != o {
		return fmt.Errorf("the opposite of %s is %s", d, d.Opposite())
	}
	grid := w.coords.grid
	start := coords.Coord{X: x, Y: y}
	if got := grid.Coord(coords.Neighbor(coords.Neighbor(grid.Hex(start), d), o)); got != start {
		return fmt.Errorf("the steps lead to %s", got)
	}
	return nil
}

func (w *world) theDistanceIs(fromX, fromY, toX, toY, want int) error {
	grid := w.coords.grid
	from := grid.Hex(coords.Coord{X: fromX, Y: fromY})
	to := grid.Hex(coords.Coord{X: toX, Y: toY})
	if got := from.Distance(to); got != want {
		return fmt.Errorf("the distance is %d", got)
	}
	return nil
}
