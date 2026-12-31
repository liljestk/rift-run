// Archetype tuning table: size, hitbox radius, sight/attack ranges, speed and intelligence.
package main

type enemySpec struct {
	HP          int
	Radius      float64 // collision hitbox radius in tiles
	Scale       float64 // visual size multiplier
	Mass        float64 // knockback resistance multiplier
	SightRange  float64 // target acquisition range in tiles
	AttackRange float64 // firing or lunge range in tiles
	MinRange    float64 // preferred standoff floor in tiles
	Speed       float64 // top movement speed in tiles/tick
	Accel       float64 // steering acceleration per tick
	LeadFactor  float64 // 0..1 velocity-lead accuracy for shots
	MemoryTicks int     // ticks to hunt last-known target position
	AlertRadius float64 // radius to alert nearby allies on contact
	Neutral     bool    // non-aggressive unless provoked
}

var enemySpecs = loadEnemySpecs()

var (
	specMite      = enemySpecs["mite"]
	specScout     = enemySpecs["scout"]
	specLeaper    = enemySpecs["leaper"]
	specWalker    = enemySpecs["walker"]
	specDigger    = enemySpecs["digger"]
	specSentry    = enemySpecs["sentry"]
	specStriker   = enemySpecs["striker"]
	specSniper    = enemySpecs["sniper"]
	specTurret    = enemySpecs["turret"]
	specColossus  = enemySpecs["colossus"]
	specDrifter   = enemySpecs["drifter"]
	specLeviathan = enemySpecs["leviathan"]
)

func loadEnemySpecs() map[string]enemySpec {
	specs := make(map[string]enemySpec)
	for _, e := range content.Enemies.Entries {
		specs[e.ID] = e.enemySpec
	}
	return specs
}

func specFor(kind string) enemySpec {
	switch kind {
	case "mite":
		return specMite
	case "scout":
		return specScout
	case "leaper":
		return specLeaper
	case "walker":
		return specWalker
	case "digger":
		return specDigger
	case "sentry":
		return specSentry
	case "striker":
		return specStriker
	case "sniper":
		return specSniper
	case "turret":
		return specTurret
	case "colossus":
		return specColossus
	case "drifter":
		return specDrifter
	case "leviathan":
		return specLeviathan
	}
	if s, ok := enemySpecs[kind]; ok {
		return s
	}
	return specScout
}

// enemyArmor returns flat ballistic plating for heavy mechanical enemies.
// Thermal hazards, collapse impacts, and Static lightning bypass this plating.
func enemyArmor(kind string) int {
	switch kind {
	case "colossus":
		return 9
	case "turret":
		return 6
	default:
		return 0
	}
}
