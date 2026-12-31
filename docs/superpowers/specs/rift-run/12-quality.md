# 12 — Quality, performance and release

## Performance budgets

| Measurement | Target |
|---|---:|
| Simulation | 30 Hz |
| Tick budget | 33.3 ms |
| Server simulation p95 | Under 25 ms at supported population |
| Desktop rendering | 60 FPS target |
| Mobile rendering | 30 FPS minimum target |
| Visible terrain | 160 × 90 tiles |
| Active projectiles | Existing 360 limit |
| Active structural chunks | Existing 96 limit |
| Material updates | Existing 1,400 per tick |
| Ordinary Frontier hostiles | 96 maximum initially |

## Automated testing

### Simulation

- Terrain generation and deterministic seeds.
- Real traversal and climbing.
- Combat and skill interactions.
- Environmental destruction.
- Mission progression.
- Guardian contribution.
- Extraction during simultaneous death and timeout.

### Persistence

- Profile migration.
- Interrupted checkout.
- Interrupted settlement.
- Duplicate receipts.
- Inventory transfer.
- Concurrent deployment attempts.
- Invalid purchases.
- Fast and Real isolation.

### Browser

- Initial startup.
- Fast deployment.
- Real deployment and extraction.
- Equipment purchase and sale.
- Character progression.
- Skills.
- Mission completion.
- Death and spectating.
- Touch controls.
- Offline P2P.
- Performance and rendering fallback.

### Load testing

Measure:

- Twenty connected profiles.
- Multiple concurrent rooms.
- Simultaneous explosions and terrain collapse.
- Large inventories.
- Frequent purchases and settlements.
- Slow storage.
- Slow network consumers.
- Repeated room creation and disposal.

## Playtesting metrics

Collect anonymous local aggregate measurements.

- Expedition duration.
- Time to first encounter.
- Extraction success rate.
- Death causes.
- Weapon usage.
- Mission abandonment.
- Amber earned and spent.
- Skill selections.
- Progression timing.
- Recovery after losing equipment.
- Room population.
- Frame and simulation performance.

## Engineering completion requirements

Every implementation increment must:

- [ ] Follow `AGENTS.md` and `CODING_STANDARDS.md`.
- [ ] Characterize existing behavior before refactoring.
- [ ] Include direct automated coverage.
- [ ] Update `DESIGN.md` for implemented rules.
- [ ] Keep setup instructions in `README.md`.
- [ ] Run gofmt on Go changes.
- [ ] Run Prettier on browser changes.
- [ ] Run `npm run check` after the final edit.
- [ ] Report failures and warnings.
- [ ] Exclude generated artifacts, databases and player data from Git.
