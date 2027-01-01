// PCG stream IDs for every seeded generator. Each consumer draws from its own
// stream, so adding randomness to one system never shifts another's layout.
// Append new streams; never renumber, or saved seeds stop reproducing worlds.
package main

const (
	worldStream          = 1   // terrain, caches and enemy placement
	bossLootStream       = 2   // Leviathan reward rolls
	layoutStream         = 102 // landmark template order
	supplyStream         = 103 // landmark weapon caches
	retryStream          = 104 // traversal-validation layout retries
	conditionStream      = 105 // Frontier weather condition
	caveStream           = 106 // cave carving
	eventStream          = 107 // Frontier dynamic events
	realLootStream       = 112 // Real weapon scarcity & tier/depth rolls
	exploreStream        = 113 // 4-stratum Terraria underground exploration
	sectorTerrainStream  = 114 // Sector sandbox topography & zones
	sectorPOIStream      = 115 // Sector unique Fallout POIs
	sectorEntrywayStream = 116 // Sector natural surface-to-underground entryways
	containerStream      = 117 // Sector multi-item loot containers
)
