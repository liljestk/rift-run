// Static Field Codex catalog definitions matching journal.go bit positions.
import type { NamedDef } from "./rc_hooks";

export type Entry = readonly [id: string, name: string, detail: string];

export const ENEMIES: readonly Entry[] = [
  ["mite", "Mite", "Swarming subterranean crawler"],
  ["scout", "Scout", "Fast alpine reconnaissance drone"],
  ["leaper", "Leaper", "Spring-legged ambush hunter"],
  ["walker", "Walker", "Bipedal patrol automaton"],
  ["digger", "Digger", "Burrowing rock-excavation rig"],
  ["sentry", "Sentry", "Hovering perimeter gunship"],
  ["striker", "Striker", "Heavy twin-cannon assault flyer"],
  ["sniper", "Sniper", "Long-range railgun marksman"],
  ["turret", "Turret", "Armored floor or ceiling emplacement"],
  ["colossus", "Colossus", "Siege walker with heavy plating"],
  ["drifter", "Drifter", "Neutral ore-scanning alpine nomad"],
  ["leviathan", "Leviathan", "Vault hovering siege guardian"],
  ["shield_carrier", "Shield Carrier", "Directional energy-barrier unit"],
  ["repair_drone", "Repair Drone", "Aerial field-repair support unit"],
  ["warden", "The Warden", "Frostline depot walker guardian"],
  ["sweeper", "Sweeper", "Fast Surge perimeter interceptor"],
  ["stalker", "Stalker", "Relentless Surge ambush hunter"],
  [
    "outpost_turret",
    "Outpost Turret",
    "Automated safe-hub defense emplacement",
  ],
  ["skitter", "Skitter", "Agile pack-hunting subterranean crawler"],
  ["wraith", "Wraith", "Optically cloaked cavern ambush predator"],
  ["wyrm", "Dune Wyrm", "Colossal vibration-sensing tunnel leviathan"],
];

export const LANDMARKS: readonly Entry[] = [
  ["relay_station", "Relay Station", "Village · Transmitter or control room"],
  ["mining_camp", "Mining Camp", "Quarry · Hut supplies or buried store"],
  ["freight_bridge", "Freight Bridge", "Pass · Carriage or severed cables"],
  ["machine_depot", "Machine Depot", "Facility · Gantry or cut supports"],
  [
    "research_bunker",
    "Research Bunker",
    "Facility · Hatch power or roof breach",
  ],
  ["excavation_pit", "Excavation Pit", "Quarry · Drill shaft or side tunnel"],
];

export const DYNAMIC_EVENTS: readonly Entry[] = [
  ["supply_drop", "Crashed Supply Transport", "Escorted surface drop & parts"],
  ["exposed_vault", "Exposed Underground Vault", "Cracked cavern vault & Core"],
  ["escaped_elite", "Escaped Elite Machine", "Roaming named high-value target"],
];

export const FALLBACK_NAMED: readonly NamedDef[] = [
  {
    ID: 343,
    Name: "Last Avalanche",
    Source: "The Warden wreckage",
    Detail: "Triggers overhead avalanche and overhang fracture",
  },
  {
    ID: 344,
    Name: "Landlord",
    Source: "Machine depot cache",
    Detail: "2× structural collapse, masonry breach and gate damage",
  },
  {
    ID: 345,
    Name: "Dinner Bell",
    Source: "Research bunker cache",
    Detail: "2 kills within 6s spawn explosive mechanical chickens",
  },
];

export const GRADES = [
  "Common",
  "Uncommon",
  "Rare",
  "Epic",
  "Legendary",
] as const;
