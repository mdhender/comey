Feature: Genesis creates a designer's Worldographer map from regions
  Each region covers both corners of its bounds and all hexes between them.
  Every hex takes the dominant terrain of exactly one region.

  Background:
    Given a Worldographer configuration with the terrain:
      | Worldographer        | world map |
      | Classic/Flat Savanna | plains    |
      | Classic/Water Sea    | lakes     |
    And the Worldographer configuration exports the terrain:
      | world map | Worldographer        |
      | plains    | Classic/Flat Savanna |
      | lakes     | Classic/Water Sea    |

  Scenario: Region bounds count from the bottom left
    Given a regions file:
      """
      {"regions":[
        {"name":"Northwest","bounds":{"min":{"x":0,"y":90},"max":{"x":9,"y":99}},"dominant-terrain":"plains"},
        {"name":"East","bounds":{"min":{"x":10,"y":0},"max":{"x":99,"y":99}},"dominant-terrain":"lakes"},
        {"name":"Southwest","bounds":{"min":{"x":0,"y":0},"max":{"x":9,"y":89}},"dominant-terrain":"lakes"}
      ]}
      """
    When genesis creates the map from the regions
    Then the exported map is 100 columns wide and 100 rows high, oriented by columns
    And the exported map has "Classic/Flat Savanna" at column 0 row 0
    And the exported map has "Classic/Flat Savanna" at column 9 row 9
    And the exported map has "Classic/Water Sea" at column 9 row 10
    And the exported map has "Classic/Water Sea" at column 10 row 9

  Scenario: Regions cannot overlap
    Given a regions file:
      """
      {"regions":[
        {"bounds":{"min":{"x":0,"y":0},"max":{"x":99,"y":99}},"dominant-terrain":"plains"},
        {"bounds":{"min":{"x":9,"y":90},"max":{"x":9,"y":90}},"dominant-terrain":"lakes"}
      ]}
      """
    When genesis creates the map from the regions
    Then genesis fails because two regions cover the same hex
    And no Worldographer map is written
