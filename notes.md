# Notes

The feature files in `features` are the authoritative statement of the rules.
These notes are a summary for people; where the two disagree, the feature files win.

## Coordinates

The world is a 100x100 grid of hexes (flat top, odd-q layout).
`features/coordinates.feature` is the specification.

### Game coordinates: (x,y)

Hexes are identified by their coordinates - (x,y) with (0,0) in the lower left corner of the map and (99,99) in the upper right.
North is the top edge of the map (y == 99).
West is the left edge of the map (x == 0).
The map does not wrap in any direction.

Everything a person reads or writes uses (x,y): orders, reports, and the data files.

The hexes are flat-topped, so a hex has six neighbours: north, northeast, southeast, south, southwest, and northwest.
There is no east or west neighbour.
Odd columns sit half a hex lower than even columns, so the neighbours to the side depend on the column:

| Direction | From even x, such as (10,10) | From odd x, such as (11,10) |
| --------- | ---------------------------- | --------------------------- |
| north     | (10,11)                      | (11,11)                     |
| northeast | (11,11)                      | (12,10)                     |
| southeast | (11,10)                      | (12,9)                      |
| south     | (10,9)                       | (11,9)                      |
| southwest | (9,10)                       | (10,9)                      |
| northwest | (9,11)                       | (10,10)                     |

### Engine coordinates: (q,r)

Because of that odd and even difference, the engine never does arithmetic on (x,y).
In memory it names a hex by the (q,r) coordinates of the `hexg` package, where a neighbour, a distance, or a line is the same sum for every hex.
(q,r) never appears in orders, reports, or data files.

The engine converts at its edges only: (x,y) to (q,r) when it reads orders and data files, and (q,r) to (x,y) when it writes reports and data files.
The conversion lives in one place, `internal/coords`.

### Worldographer coordinates: column and row

Worldographer names a hex by its column and row, with row 0 at the top of the map.
Only `genesis` sees these, when it converts the gamemaster's map.
A hex keeps its column as x, and its row is turned over to give y:

    x = column
    y = 99 - row

So the top left hex in Worldographer, column 0 row 0, is (0,99), and the bottom left hex, column 0 row 99, is (0,0).
`features/genesis.feature` is the specification.

## Terrain

Every hex has a terrain and status.

* Terrain is forested hills, forests, hills, lakes, mountains, plains, seas, wastelands, and voids.
  It is immutable.
* The status of each hex starts at normal.
  As the game progress, the status can change to frozen or volcanic.

### Descriptions

This section is not normative - it contains notes for the map designer.
The names in bold are the terrains of the game, which are always plural.
The other names, such as grassland, are singular: they are not terrains of the game, only kinds of land the designer can draw to make the input map look more interesting.

* grassland:
* **forested hills**:
* **forests**:
* **hills**:
* **lakes**:
* **mountains**:
* **plains**:
* savanna:
  A mixed grassland-woodland biome—often called a tropical grassland—where trees are spaced far enough apart that their canopies don't form a closed roof, letting plenty of sunlight reach a continuous layer of grasses below.
  It sits ecologically between forests and deserts or treeless grasslands.
  (Wikipedia)
* **seas**:
* **wastelands**:
* woodland:
* **voids**:
  Impenetrable, unpassable, unknowable hexes.

## Races

### Terrain Preferences

| Race        | Prefer         | Like            | Despise        |
| ----------- | -------------- | --------------- | -------------- |
| Human       | plains         | wastelands      | mountains      |
| Elven       | forests        | forested hills  | wastelands     |
| Dwarven     | mountains      | hills           | forests        |
| Orcish      | hills          | mountains       | forests        |
| Kobold      | wastelands     | mountains       | plains         |
| Halfling    | forested hills | forests         | mountains      |
| Centaur     | plains         | wastelands      | mountains      |
| Drow        | forests        | forested hills  | hills          |
| Dryad       | forested hills | forests         | wastelands     |
| Minotaur    | wastelands     | plains          | forested hills |
| Ogre        | hills          | mountains       | forests        |
| Rock Troll  | mountains      | hills           | plains         |

Racial Terrain Bonuses: +20%, +10%, +5%, 0%, -5%, -10%.
