Feature: Genesis exports the world map of a game to Worldographer
  The gamemaster checks a game's world map by opening it in Worldographer.
  Genesis reads the world map from the game's data folder and writes it as a
  Worldographer map in the game's reports folder, or to the file the
  gamemaster names.
  The export table of the Worldographer configuration says which Worldographer
  terrain draws each terrain of the world map.
  Each of those must convert back to the same terrain, so that converting the
  exported map gives back the world map.

  Background:
    Given a Worldographer configuration with the terrain:
      | Worldographer          | world map |
      | Blank                  | voids     |
      | Classic/Flat Grassland | plains    |
      | Classic/Flat Savanna   | plains    |
      | Classic/Water Ocean    | seas      |
      | Classic/Water Sea      | lakes     |
      | *                      | unknown   |
    And the Worldographer configuration exports the terrain:
      | world map | Worldographer          |
      | voids     | Blank                  |
      | plains    | Classic/Flat Grassland |
      | seas      | Classic/Water Ocean    |
      | lakes     | Classic/Water Sea      |
      | unknown   | Classic/Mountains      |
    And a world map 100 columns wide and 100 rows high filled with "plains"

  Scenario: Every hex of the world map becomes a hex of the Worldographer map
    When genesis exports the world map
    Then the exported map is 100 columns wide and 100 rows high, oriented by columns
    And every hex of the exported map is "Classic/Flat Grassland"

  Scenario: The gamemaster can name the file the exported map is written to
    When genesis exports the world map to "elsewhere/world-export.wxx"
    Then the exported map is 100 columns wide and 100 rows high, oriented by columns
    And nothing is written to the game's reports folder

  Scenario: The world map counts y from the bottom, and Worldographer counts rows from the top
    Given the world map has "seas" at (0,99)
    And the world map has "lakes" at (99,0)
    And the world map has "voids" at (3,92)
    When genesis exports the world map
    Then the exported map has "Classic/Water Ocean" at column 0 row 0
    And the exported map has "Classic/Water Sea" at column 99 row 99
    And the exported map has "Blank" at column 3 row 7
    And the exported map has "Classic/Flat Grassland" at column 0 row 99
    And the exported map has "Classic/Flat Grassland" at column 3 row 92

  Scenario: Converting the exported map gives back the world map
    Given a Worldographer map 100 columns wide and 100 rows high, oriented by columns, filled with "Classic/Flat Savanna"
    And the Worldographer map has "Classic/Water Ocean" at column 0 row 0
    And the Worldographer map has "Classic/Water Sea" at column 99 row 99
    And the Worldographer map has "Blank" at column 3 row 7
    And the Worldographer map has "Classic/Hills" at column 50 row 1
    And the Worldographer map has "Classic/Flat Grassland" at column 51 row 1
    When genesis converts the map
    And genesis exports the world map
    And genesis converts the exported map
    Then the world map is the same as before the export

  Scenario: A terrain the export table does not name is an error
    Given the Worldographer configuration exports no terrain for "lakes"
    And the world map has "lakes" at (5,5)
    When genesis exports the world map
    Then genesis fails because a terrain is not in the configuration
    And no Worldographer map is written

  Scenario: Each terrain must export as a Worldographer terrain that converts back to it
    Given the Worldographer configuration exports "plains" as "Classic/Water Ocean"
    When genesis exports the world map
    Then genesis fails because a terrain would not convert back to itself
    And no Worldographer map is written

  Scenario: Every hex of the world map must be present
    Given the world map has no hex at (5,5)
    When genesis exports the world map
    Then genesis fails because the world map is missing a hex
    And no Worldographer map is written
