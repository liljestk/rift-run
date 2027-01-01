// Static Frostline RC catalog definitions for Named Legendaries, skills and utilities.
package main

func namedWeapons() []Tool {
	return []Tool{
		{
			Name: "Last Avalanche", Kind: "meteor", Grade: "Legendary", Color: "#ffad42",
			Detail: "Seismic slug · dislodges loose snow and overhangs above impact",
			Effect: "avalanche", Reach: 76, Interval: 18, Damage: 48, Clip: 4, Reload: 45, Blast: 6, Pattern: 4, Base: namedStart,
		},
		{
			Name: "Landlord", Kind: "rocket", Grade: "Legendary", Color: "#ffad42",
			Detail: "Demolition cannon · 2× structural damage and debris ejection",
			Effect: "demolish", Reach: 72, Interval: 20, Damage: 42, Clip: 4, Reload: 50, Blast: 8, Pattern: 4, Base: namedStart + 1,
		},
		{
			Name: "Dinner Bell", Kind: "chicken", Grade: "Legendary", Color: "#ffad42",
			Detail: "Mechanical launcher · consecutive kills release explosive chickens",
			Effect: "feast", Reach: 68, Interval: 14, Damage: 36, Clip: 6, Reload: 38, Blast: 4, Pattern: 4, Base: namedStart + 2,
		},
	}
}

func catalogSkills() []skillDef {
	return []skillDef{
		{0, "Excavator", "cutting_edge", "Cutting Edge", "Faster terrain excavation", 3, "-1 tick dig delay"},
		{1, "Excavator", "reinforced_suit", "Reinforced Suit", "Reduced blast damage taken", 3, "-5% blast damage"},
		{2, "Excavator", "demolition", "Demolition", "Stronger structural collapse and cuts", 3, "+10% structural power"},
		{3, "Ranger", "rope_handling", "Rope Handling", "Faster rope throw and payout", 3, "+8% rope speed"},
		{4, "Ranger", "sure_footing", "Sure Footing", "Higher safe landing speed", 3, "+5% safe fall limit"},
		{5, "Ranger", "ascender", "Ascender", "Faster vertical rope climbing", 3, "+8% climb speed"},
		{6, "Enforcer", "quick_hands", "Quick Hands", "Faster weapon magazine reloads", 3, "-5% reload time"},
		{7, "Enforcer", "reinforcement", "Reinforcement", "Higher deployed armor plate strength", 3, "+5% plate strength"},
		{8, "Enforcer", "targeting", "Targeting", "Higher damage against exposed weak points", 3, "+5% weak-point damage"},
		{9, "Excavator", "deep_auger", "Deep Auger", "+12% container material yield; +1 cutter hardness at Rank 3", 3, "+12% yield / R3 +1 hardness"},
		{10, "Excavator", "ore_vein", "Vein Sense", "+15% amber ore payout & deeper dig efficiency", 3, "+15% ore value"},
		{11, "Ranger", "silent_tread", "Silent Tread", "-12% footstep & movement detection radius per rank", 3, "-12% stealth noise"},
		{12, "Ranger", "rebreather", "Rebreather", "+20% underwater O2 capacity & -10% Medkit channel time", 3, "+20% O2 / -10% med time"},
		{13, "Enforcer", "recoil_damp", "Recoil Control", "-10% weapon spread per rank", 3, "-10% spread"},
		{14, "Enforcer", "field_medic", "Combat Medic", "+15% Medkit heal & Downed revive speed per rank", 3, "+15% heal/revive"},
	}
}

func catalogGadgets() []gadgetDef {
	return []gadgetDef{
		{gadgetInjector, "g1", "Medical Injector", "Restore 30 HP (refuses at full HP)", 2},
		{gadgetSurvey, "g2", "Survey Pulse", "Reveal buried caches, ore and hatches for 6s", 3},
		{gadgetCharge, "g3", "Remote Charge", "Stick directional breach charge and detonate with G", 2},
	}
}

func catalogNamed() []namedDef {
	return []namedDef{
		{lastAvalancheID, "Last Avalanche", "The Warden wreckage", "Triggers overhead avalanche and overhang fracture"},
		{landlordID, "Landlord", "Machine depot cache", "2× structural collapse, masonry breach and gate damage"},
		{dinnerBellID, "Dinner Bell", "Research bunker cache", "2 kills within 6s spawn explosive mechanical chickens"},
	}
}
