# Product

<!-- impeccable:product-schema 1 -->

## Platform

web

## Users

PC desktop players (keyboard/mouse and couch gamepad on 1280×720–2560×1440 displays) playing fast 2D side-view PvPvE extraction raids, plus mobile/iPad touch players on local Wi-Fi or offline P2P.

## Product Purpose

Rift Run: Frostline is a browser-hosted destructible-terrain extraction shooter. Its lobby, deployment map, loadout armory, workshop/supply shop, skill trees, and field codex let pilots prepare kits, compare risk vs. reward, track persistent Real career progression, and drop straight into live raids without friction.

## Positioning

Combines Liero-inspired destructible 2D terrain, elemental physics, and four-stratum subterranean exploration with real persistent extraction stakes (physical gear custody, research blueprints, 7-sector mission map, and zero-server offline WebRTC P2P).

## Operating Context

Players spend focused 15–120 second bursts between raids scanning Sector threats, swapping weapons/armor/utilities, researching or crafting Workshop recipes, allocating Real skill ranks, checking Codex progress, and launching back into action. Desktop widescreen is the primary command-deck workspace; phone and tablet layouts collapse cleanly without losing access.

## Capabilities and Constraints

- Authoritative 30 Hz Go simulation (`main.go` + WASM `sim.wasm` for offline P2P); browser renders lobby UI and 1080p WebGL2/Canvas2D playfield.
- Two distinct rule sets: **Fast** (free loaner arsenal, hourly prize case, no gear loss) and **Real** (persistent SQLite stash/locker/rank/research/skills, carried gear lost on death).
- Root `DESIGN.md` owns Go gameplay rules and architecture and must never be overwritten with frontend visual tokens.
- Strict engineering limits (`CODING_STANDARDS.md`): max 300 lines per file (target <= 260), max 160 chars/line, zero ESLint warnings, full 65-test Playwright E2E and Go test suite.
- Must preserve live-raid HUD isolation, W3C Gamepad spatial menu navigation (`L1/R1`, D-pad, `Options` Drop In), and touch mobile/iPad playability.

## Brand Commitments

- **Name:** Rift Run · Frostline.
- **World & Assets:** Photorealistic dark twilight alpine mountain vista (`web/frostline.png`) and biome vistas; grounded industrial extraction tone.
- **Canonical Semantic Colors (`DESIGN.md`):** Frost cyan/ice (player, active route), amber/gold (primary Drop In CTA, Amber currency, upgrades), mint (exits, extracted/researched), hazard pink/crimson (danger, locks, gear at risk).

## Product Principles

1. **Desktop-first spatial clarity:** Use full widescreen real estate with purposeful multi-column workspaces instead of cramped vertical scroll drawers.
2. **Stakes and readiness at a glance:** Mode (Fast vs. Real), selected Sector/Contract, equipped kit, and Drop In CTA stay readable from every tab.
3. **Visual browse over dropdown hunting:** Show blueprints, weapon silhouettes, armor grades, costs, and skill deltas directly instead of burying them in bare `<select>` menus.
4. **Cohesive world integration:** Lobby chrome should belong to the dark alpine Frostline atmosphere, never clash with it.

## Accessibility & Inclusion

- WCAG AA text contrast (`>= 4.5:1` body, `>= 3:1` large text/UI boundaries), `>= 44px` touch/click targets, visible `:focus-visible` and `.pad-focus` indicators, semantic sequential headings (`h1 → h2 → h3`), and `prefers-reduced-motion` / Reduced Flashes support.
