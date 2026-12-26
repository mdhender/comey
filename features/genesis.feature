Feature: Genesis converts a Worldographer map into the world map
  The gamemaster draws the world in Worldographer.
  Genesis converts that map into the world map the engine uses.
  The Worldographer configuration says which terrain of the world map each
  Worldographer terrain becomes.
  Worldographer names a hex by its column and row, with row 0 at the top.
  The world map names a hex by its (x,y), with (0,0) at the lower left.

  Background:
    Given a Worldographer configuration with the terrain:
      | Worldographer        | world map |
      | Blank                | voids     |
      | Classic/Flat Savanna | plains    |
      | Classic/Water Ocean  | seas      |
      | Classic/Water Sea    | lakes     |
      | *                    | unknown   |
    And a Worldographer map 100 columns wide and 100 rows high, oriented by columns, filled with "Classic/Flat Savanna"

  Scenario: Every hex of the Worldographer map becomes a hex of the world map
    When genesis converts the map
    Then the world map is 100 columns wide and 100 rows high
    And the world map has 10000 hexes
    And every x from 0 to 99 and y from 0 to 99 has exactly one hex
    And every hex of the world map is "plains"

  Scenario: Worldographer counts rows from the top of the map, and the world map counts y from the bottom
    Given the Worldographer map has "Classic/Water Ocean" at column 0 row 0
    And the Worldographer map has "Classic/Water Sea" at column 99 row 99
    And the Worldographer map has "Blank" at column 3 row 7
    When genesis converts the map
    Then the hex at (0,99) is "seas"
    And the hex at (99,0) is "lakes"
    And the hex at (3,92) is "voids"
    And the hex at (0,0) is "plains"
    And the hex at (3,7) is "plains"
    And the hex at (7,3) is "plains"

  Scenario: Each hex takes the terrain the configuration gives its Worldographer terrain
    Given the Worldographer map has "Classic/Water Ocean" at column 10 row 20
    And the Worldographer map has "Classic/Water Sea" at column 11 row 20
    And the Worldographer map has "Blank" at column 12 row 20
    When genesis converts the map
    Then the hex at (10,79) is "seas"
    And the hex at (11,79) is "lakes"
    And the hex at (12,79) is "voids"
    And the hex at (13,79) is "plains"

  Scenario: A terrain the configuration does not name takes the terrain of "*"
    Given the Worldographer map has "Classic/Mountains" at column 3 row 7
    When genesis converts the map
    Then the hex at (3,92) is "unknown"

  Scenario: Without a "*" terrain, a terrain the configuration does not name is an error
    Given the Worldographer configuration has no terrain for "*"
    And the Worldographer map has "Classic/Mountains" at column 3 row 7
    When genesis converts the map
    Then genesis fails because a terrain is not in the configuration
    And no world map is written

  Scenario Outline: The Worldographer map must be 100 columns wide and 100 rows high
    Given a Worldographer map <columns> columns wide and <rows> rows high, oriented by columns, filled with "Classic/Flat Savanna"
    When genesis converts the map
    Then genesis fails because the map is the wrong size
    And no world map is written

    Examples:
      | columns | rows |
      | 99      | 100  |
      | 100     | 99   |
      | 101     | 100  |
      | 100     | 101  |

  Scenario: The Worldographer map must be oriented by columns
    Given a Worldographer map 100 columns wide and 100 rows high, oriented by rows, filled with "Classic/Flat Savanna"
    When genesis converts the map
    Then genesis fails because the map is not oriented by columns
    And no world map is written
