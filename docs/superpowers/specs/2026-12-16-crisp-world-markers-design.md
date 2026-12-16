# Crisp Icon-First World Markers Design

**Intent:** Replace blurry, text-heavy world labels (`CORE +5`, `EXTRACT`, distant loot tags, stat lines, edge words) with a sharp, icon-first visual language suited to fast-paced play.

## Goals, Non-Goals & Anti-Goals
- **Goals:** Render all in-world markers, edge pointers, proximity pickup prompts, and pilot callsigns at native display DPI so text and icons are razor-sharp at any viewport size. Communicate cores, exits, targets, and distant loot via color and shape without requiring reading.
- **Non-Goals:** Changing gameplay rules, pickup/extraction ranges, lobby UI, or shelter/vault wall stencils (`web/district.ts`).
- **Anti-Goals:** Bloating WebGL texture resolution (must keep `960 × 540` framebuffer and adaptive `768 × 432` fallback), per-frame DOM thrashing, or cluttering the screen with multi-line loot descriptions during combat.

## Constraints
- Follow `CODING_STANDARDS.md`: max 300 lines per file (split before 260), max 160 chars per line, max 60 lines per function, complexity <= 15, nesting <= 4.
- Keep `web/scene.ts` and `web/client.ts` within file length limits.
- Overlay must never intercept pointer events (`#view` owns aiming/grappling/touch).
- Keep `npm run check` green with zero ESLint warnings and passing Playwright tests.

## Approaches Considered
1. **Native-DPI 2D overlay canvas (`#overlay` + `web/markers.ts`) — Picked:** A transparent 2D `<canvas>` stacked over `#view` with identical CSS sizing, backed by `clientWidth * devicePixelRatio` pixels and aligned to the world camera + shake offset. Zero DOM churn, crisp vectors/text at any scale, WebGL cost unchanged.
2. **Positioned DOM badge pool:** HTML `<div>`s moved with CSS transforms per frame. Rejected due to per-frame DOM diffing/pooling overhead for moving entities.

## Visual Design (Option A — Icon-First, Proximity-Only Text)
- **Cores (`f.Cores`):** Remove `CORE +5` world text. Keep the glowing violet world orb (`web/chase.ts`) and draw a crisp violet diamond/hex halo on the overlay.
- **Loot caches (`f.Caches`):** Remove world-canvas `tag()` and second detail line. Within 14 tiles (when not buried), draw a crisp tier-colored category pip above the prop (weapon chevron, armor shield, amber diamond, or pack dot). Only within pickup range (`dist <= 4.2`), show a compact `[F]` keycap + short item name with a tier-color left accent bar.
- **Extraction gates (`f.Gates`):** Remove blurry `EXTRACT` and `▲` text from `web/gates.ts`. Draw a crisp upward beacon chevron above visible gates on the overlay; show a compact `[E]` keycap only when the local pilot is live, has cargo or bag items, and is within extraction range (`dist <= 8`).
- **Edge pointers:** Remove `CORE` / `EXIT` / `TARGET` text from `web/navigation.ts` and render crisp directional chevrons paired with tiny vector icons (diamond = core, gate bracket = exit, reticle = rival carrier) on the overlay.
- **Pilot callsigns:** Move from `web/actors.ts` onto the native-DPI overlay with crisp `IBM Plex Mono` and dark outline.

## Left to the Builder
- Exact icon dimensions, stroke weights, and pixel snapping details for crispness at 1x and 2x DPR.
- Unit tests verifying projection, proximity thresholds, and DPR sizing, plus Playwright verification of overlay alignment.
