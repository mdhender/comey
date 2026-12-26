Feature: Hex coordinates
  Players and the gamemaster name a hex by its (x,y).
  Orders, reports, and the data files all use (x,y).
  (0,0) is the lower left corner of the map and (99,99) is the upper right:
  x grows to the east and y grows to the north.
  The hexes are flat-topped, so every hex has a neighbour to the north and
  to the south, and two on each side.
  Odd columns sit half a hex lower than even columns.
  The map does not wrap.

  Background:
    Given a map 100 columns wide and 100 rows high

  Scenario Outline: The map runs from (0,0) to (99,99)
    Then <hex> is <where> the map

    Examples:
      | hex       | where |
      | (0,0)     | on    |
      | (99,0)    | on    |
      | (0,99)    | on    |
      | (99,99)   | on    |
      | (42,57)   | on    |
      | (-1,0)    | off   |
      | (0,-1)    | off   |
      | (100,99)  | off   |
      | (99,100)  | off   |

  Scenario: Every (x,y) on the map names its own hex
    Then every (x,y) on the map names a different hex
    And every hex on the map has the (x,y) that names it

  Scenario Outline: The neighbours of a hex in an even column
    Then the hex <direction> of (10,10) is <neighbour>

    Examples:
      | direction | neighbour |
      | north     | (10,11)   |
      | northeast | (11,11)   |
      | southeast | (11,10)   |
      | south     | (10,9)    |
      | southwest | (9,10)    |
      | northwest | (9,11)    |

  Scenario Outline: The neighbours of a hex in an odd column
    Then the hex <direction> of (11,10) is <neighbour>

    Examples:
      | direction | neighbour |
      | north     | (11,11)   |
      | northeast | (12,10)   |
      | southeast | (12,9)    |
      | south     | (11,9)    |
      | southwest | (10,9)    |
      | northwest | (10,10)   |

  Scenario Outline: A step and the opposite step lead back to the same hex
    Then a step <direction> and then <opposite> from <hex> leads back to it

    Examples:
      | direction | opposite  | hex     |
      | north     | south     | (10,10) |
      | northeast | southwest | (10,10) |
      | southeast | northwest | (10,10) |
      | north     | south     | (11,10) |
      | northeast | southwest | (11,10) |
      | southeast | northwest | (11,10) |

  Scenario Outline: The map does not wrap
    Then the hex <direction> of <hex> is off the map

    Examples:
      | direction | hex     |
      | north     | (0,99)  |
      | south     | (0,0)   |
      | northwest | (0,50)  |
      | southwest | (0,50)  |
      | northeast | (99,50) |
      | southeast | (99,50) |
      | northeast | (98,99) |
      | southeast | (99,0)  |

  Scenario Outline: Distance is the number of steps between two hexes
    Then the distance from <from> to <to> is <steps>

    Examples:
      | from    | to      | steps |
      | (10,10) | (10,10) | 0     |
      | (10,10) | (11,11) | 1     |
      | (11,10) | (12,11) | 2     |
      | (0,0)   | (0,99)  | 99    |
      | (0,0)   | (99,0)  | 99    |
      | (0,0)   | (99,99) | 148   |
