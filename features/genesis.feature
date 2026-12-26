Feature: Genesis converts a Worldographer map into the world map
  The gamemaster draws the world in Worldographer.
  Genesis converts that map into the world map the engine uses.
  The Worldographer configuration says which terrain of the world map each
  Worldographer terrain becomes.

  Background:
    Given a Worldographer configuration with the terrain:
      | Worldographer        | world map |
      | Blank                | void      |
      | Classic/Flat Savanna | plains    |
      | Classic/Water Ocean  | seas      |
      | Classic/Water Sea    | lakes     |
      | *                    | unknown   |
    And a Worldographer map 100 columns wide and 100 rows high, oriented by columns, filled with "Classic/Flat Savanna"

  Scenario: Every hex of the Worldographer map becomes a hex of the world map
    When genesis converts the map
    Then the world map is 100 columns wide and 100 rows high
    And the world map has 10000 hexes
    And every column from 0 to 99 and row from 0 to 99 has exactly one hex
    And every hex of the world map is "plains"

  Scenario: Each hex takes the terrain the configuration gives its Worldographer terrain
    Given the Worldographer map has "Classic/Water Ocean" at column 3 row 7
    And the Worldographer map has "Classic/Water Sea" at column 99 row 0
    And the Worldographer map has "Blank" at column 0 row 99
    When genesis converts the map
    Then the hex at column 3 row 7 is "seas"
    And the hex at column 99 row 0 is "lakes"
    And the hex at column 0 row 99 is "void"
    And the hex at column 7 row 3 is "plains"

  Scenario: A terrain the configuration does not name takes the terrain of "*"
    Given the Worldographer map has "Classic/Mountains" at column 3 row 7
    When genesis converts the map
    Then the hex at column 3 row 7 is "unknown"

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
