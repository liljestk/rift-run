// PCG stream IDs for every seeded generator. Each consumer draws from its own
// stream, so adding randomness to one system never shifts another's layout.
// Append new streams; never renumber, or saved seeds stop reproducing worlds.
package main

const (
	worldStream     = 1   // terrain, caches and enemy placement
	bossLootStream  = 2   // Leviathan reward rolls
	layoutStream    = 102 // landmark template order
	supplyStream    = 103 // landmark weapon caches
	retryStream     = 104 // traversal-validation layout retries
	conditionStream = 105 // Frontier weather condition
	caveStream      = 106 // cave carving
)
