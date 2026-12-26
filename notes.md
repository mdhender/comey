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
Only `genesis` sees these, when it reads or writes Worldographer maps.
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

## Regions

The map is divided into 100 regions.
The grid uses the lower-left hex of each 10×10 region along with the name of the region.
Read x from the column and y from the row.

For example, The Great Plains spans (20, 90) through (29, 99).
When the designer creates a starting map with `genesis create map`, every hex in those bounds takes the region's dominant terrain.
In Worldographer, The Great Plains fills columns 20 through 29 and rows 0 through 9.
`features/genesis_create.feature` is the specification.

| y/x | 00                  | 10                   | 20                | 30                   | 40                        | 50                  | 60             | 70                            | 80                    | 90                  |
|---- |---------------------|----------------------|-------------------|----------------------|---------------------------|---------------------|----------------|-------------------------------|-----------------------|---------------------|
|  90 | Chasm of the Undead       | Valley of the Damned | The Great Plains  | The Forgotten Wastes | The Great Northern Forest | The Forbidden Land  | Northern Peaks | Northern Plains of the Farmer | Northern Highreaches  | The Great Abyss     |
|  80 | The Sacred Woods          | The High Lands of Balgor | Northern Ironrock Mountains  | The Land of the Slayer | The Dragon's Eye | Land of the Fenrith  | Whispering Dale | The Borderlands | Balziboah Savannah  | Valley of the Kings     |
|  70 | Oakendale Valley          | The Badlands | Ironrock Mountains | Eastern Lake Esgaroth | Hills of Malakai | Grimdale Downs | Sanganoori Wastes  | Lowlands of the Bachurai | Woodlands of Greenholm | Deadrock Flatlands     |
|  60 | Valley of the Ancients    | Kaliharai Steppes | Lowlands of Crete  | Riverrun Forests | Malakai's Triumph | Mountains of the Moon  | Reaper's Dale | Kyocerian Ridge | Vale of the Lost River  | Howling Valley     |
|  50 | The Great Western Forest    | Northern Redrun Downs | Grasslands of Angar  | Eastern Angar | The Devil's Eye | The Devil's Horn | Goldenmist Vale  | The Elder Forest | Warrior Plains | Highpeak Range     |
|  40 | The Great Divide    | Redrun Downs | Down's Edge  | Barrens of Mount Crimson | The Mouth of Hell | The Devil's Fang  | Northern Karigar | Gorganzola Highlands | Kaliharai Lakelands  | Lowlands of Logal     |
|  30 | Forest of Eiderdale | Dale of Mystics | Highridge Peaks  | Land of the Dragonmen | Hills of Baligor | The Wilderness  | Land of the Karigar | Battleground Valley | Riverlands of the Haruchai  | The Great Salt Flats     |
|  20 | Ravenhead Peaks | Northern Plains of Skar  | Valley of the Blue Lakes | Silverdale Forestlands  | Hills of Marne the Mighty | High Rock Mountains  | The Sacred Sea | Barrenrock Downs | The Creeping Desert  | Wastelands of Khar     |
|  10 | Western Plains of Skar | Plains of Skar | Land of the Faruchai | Silverdale | Sea of Grass | Vale of Lake Galurath | Valley of Uleanean  | The Golden Savannah | Razorteeth Mountains | Southern Wastelands of Khar     |
|  00 | Death's Gorge | Southern Plains of Skar | Valley of the Giants  | Darkmoor Ridges | Eastern Darkmoor | The Great Barrens  | Gareck's Desolation | Hills of Belcanun the Bold | Valley of the Four Winds  | The Black Lagoon     |

## Races

### Regions

| y / x |      00      |    10     |      20      |     30     |    40     |      50      |     60     |      70      |      80      |     90     |
|-------|-------|-------|-------|-------|-------|-------|-------|-------|-------|-------|
| 90    |              |           | 01 Humans    |            | 02 Elves  |              | 03 Dwarves |              |              |            |
| 80    |              | 04 Orcs   |              | 05 Kobolds |           | 06 Halflings |            | 07 Humans    |              |            |
| 70    | 08 Elves     |           | 09 Dwarves   |            | 10 Orcs   |              | 11 Kobolds |              | 12 Halflings |            |
| 60    |              | 13 Humans |              | 14 Elves   |           | 15 Dwarves   |            | 16 Orcs      |              | 17 Kobolds |
| 50    | 18 Halflings |           | 19 Humans    |            |           |              | 20 Elves   |              | 21 Dwarves   |            |
| 40    |              | 22 Orcs   |              | 23 Kobolds |           |              |            | 24 Halflings |              | 25 Humans  |
| 30    | 26 Elves     |           | 27 Dwarves   |            | 28 Orcs   |              | 29 Kobolds |              | 30 Halflings |            |
| 20    |              | 31 Humans |              | 32 Elves   |           | 33 Dwarves   |            | 34 Orcs      |              | 35 Kobolds |
| 10    |              |           | 36 Halflings |            | 37 Humans |              | 38 Elves   |              | 39 Dwarves   |            |
| 00    |              |           |              | 40 Orcs    |           | 41 Kobolds   |            | 42 Halflings |              |            |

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
